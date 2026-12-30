package journeys_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/segments"
)

func TestSteps(t *testing.T) {
	f := setup(t)
	id := f.publish(t, `{"trigger":{"event":{"name":"order"}},"steps":[
		{"id":"tag","update":{"attributes":{"store":"{{ event.store_id }}","label":"{{ event.store_id }}/{{ contact.id }}","total":"{{ event.total }}","seen":true}}},
		{"id":"broken","update":{"attributes":{"x":"{{ event.missing | upcase }} y"}}},
		{"id":"only_b","only_if":{"attribute":{"name":"store","operator":"eq","value":"b"}},"send":{"template":"reminder"}},
		{"id":"kind","branch":{"paths":[
			{"id":"small","conditions":{"attribute":{"name":"total","operator":"lt","value":10}},"steps":[{"id":"stop","exit":{}}]},
			{"id":"big","conditions":{"attribute":{"name":"total","operator":"gte","value":100}},"steps":[
				{"id":"chance","split":{"paths":[{"id":"x","percent":0,"steps":[{"id":"never","send":{"template":"reminder"}}]},{"id":"y","percent":100}]}}
			]}
		]}},
		{"id":"always","window":{}},
		{"id":"end","wait":{"amount":1,"up_to":3,"unit":"days"}}
	]}`)
	order := func(contact, store string, total int) contacts.EventInput {
		e := event(contact, "order", store)
		e.Data["total"] = total
		return e
	}
	f.track(t, order("ada", "a", 5), order("bob", "b", 100), order("cleo", "b", 50))
	want := strings.Join([]string{
		"ada completed: tag broken only_b kind stop",
		"bob active: tag broken only_b kind chance always end",
		"cleo active: tag broken only_b kind always end",
	}, ", ")
	if got := f.trails(t, id); got != want {
		t.Errorf("got %s", got)
	}

	c, err := f.contactsSvc.Get(t.Context(), "bob")
	if err != nil {
		t.Fatal(err)
	}

	for name, want := range map[string]any{"store": "b", "label": "b/bob", "total": 100.0, "seen": true} {
		if got := c.Attributes[name]; got != want {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
	}

	j, err := f.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	onlyB := j.Steps["only_b"]
	if onlyB.Skipped != 1 || onlyB.Messages.Queued != 2 {
		t.Errorf("got %+v", onlyB)
	}

	if j.Steps["broken"].Errors != 3 || j.Steps["kind"].Paths["else"] != 1 || j.Steps["chance"].Paths["y"] != 1 {
		t.Errorf("got %+v", j.Steps)
	}
}

func TestMembership(t *testing.T) {
	f := setup(t)
	f.saveSegment(t, "testers", nil)
	f.saveSegment(t, "leads", nil)
	f.saveSegment(t, "pro", planIs("pro"))
	f.save(t, "ada", nil)
	if err := f.segmentsSvc.Add(t.Context(), "leads", "ada"); err != nil {
		t.Fatal(err)
	}

	f.publish(t, `{"trigger":{"match":{"existing":true},"conditions":{"segment":"leads"}},"steps":[
		{"id":"in","membership":{"segment":"testers","action":"add"}},
		{"id":"out","membership":{"segment":"leads","action":"remove"}}]}`)
	f.sweep(t)
	f.settle(t)
	for name, want := range map[string]int{"testers": 1, "leads": 0} {
		members := segments.Query{Conditions: &segments.Condition{Segment: name}}
		if page, err := f.segmentsSvc.Search(t.Context(), members, "", 10); err != nil || len(page.Data) != want {
			t.Errorf("%s: got %+v %v", name, page.Data, err)
		}
	}

	if err := f.segmentsSvc.Delete(t.Context(), "testers"); err == nil {
		t.Error("a segment that a journey fills was deleted")
	}

	for name, want := range map[string]string{
		"pro":  "step a: the segment has conditions and is not a manual segment",
		"none": "step a: segment not found",
	} {
		id := f.create(t, fmt.Sprintf(`{"trigger":{"event":{"name":"store_created"}},"steps":[{"id":"a","membership":{"segment":%q,"action":"add"}}]}`, name))
		if _, err := f.Publish(t.Context(), id); err == nil || err.Error() != want {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestEventBeforeTheWait(t *testing.T) {
	f := setup(t)
	id := f.publish(t, example)
	events := []contacts.EventInput{event("ada", "store_created", "a"), event("ada", "store_activated", "a")}
	if err := f.contactsSvc.Track(t.Context(), events...); err != nil {
		t.Fatal(err)
	}

	f.settle(t)
	if runs := f.runs(t, id, "ada"); len(runs) != 1 || trail(runs[0]) != "completed: welcome activated done" {
		t.Errorf("got %+v", runs)
	}

	if runs := f.runs(t, id, "ada@example.test"); len(runs) != 1 || *runs[0].Email != "ada@example.test" {
		t.Fatalf("got %+v", runs)
	}
}

func TestTimerBeforeItsTime(t *testing.T) {
	f := setup(t)
	id := f.publish(t, `{"trigger":{"event":{"name":"order"}},"steps":[{"id":"a","wait":{"amount":1,"unit":"days"}}]}`)
	f.track(t, event("ada", "order", "a"))
	f.exec(t, "UPDATE journey_runs SET wake_at = now() + interval '1 second'")
	f.exec(t, "UPDATE river_job SET scheduled_at = (SELECT wake_at FROM journey_runs), state = 'available' WHERE state = 'scheduled'")
	for range 100 {
		if runs := f.runs(t, id, "ada"); runs[0].Status == "completed" {
			return
		}

		time.Sleep(100 * time.Millisecond)
	}

	t.Error("the contact is stuck in the wait")
}

func TestSweepWakes(t *testing.T) {
	f := setup(t)
	id := f.publish(t, `{"trigger":{"event":{"name":"order"}},
		"exit":{"attribute":{"name":"plan","operator":"eq","value":"closed"}},
		"goal":{"conditions":{"attribute":{"name":"plan","operator":"eq","value":"pro"}}},
		"steps":[
			{"id":"mail","send":{"template":"reminder"}},
			{"id":"a","wait_until":{"max":{"amount":1,"unit":"days"},"paths":[
				{"id":"opened","conditions":{"message":{"did":"opened","step":"mail"}},"steps":[{"id":"thanks","send":{"template":"reminder"}}]},
				{"id":"pro","conditions":{"attribute":{"name":"plan","operator":"eq","value":"pro"}}}
			]}},
			{"id":"b","only_if":{"attribute":{"name":"plan","operator":"eq","value":"late"}},"wait_until":{"max":{"amount":1,"unit":"days"},"paths":[
				{"id":"paid","conditions":{"event":{"name":"paid"}}}
			]}}
		]}`)
	f.save(t, "early", map[string]any{"plan": "pro"})
	f.track(t, events("order", "ada", "bob", "cleo", "dan", "early")...)
	f.exec(t, "UPDATE messages SET opened_at = now() WHERE 'ada@example.test' = ANY(recipients)")
	f.save(t, "bob", map[string]any{"plan": "pro"})
	f.save(t, "cleo", map[string]any{"plan": "closed"})
	f.sweep(t)
	want := "ada completed: mail a thanks b, bob completed: mail a b, cleo exited: mail a, dan active: mail a, early completed: mail a b"
	if got := f.trails(t, id); got != want {
		t.Errorf("got %s", got)
	}

	if j, err := f.Get(t.Context(), id); err != nil || j.Runs.Converted != 1 {
		t.Errorf("got %+v %v", j.Runs, err)
	}
}

func TestGoalAfterOpen(t *testing.T) {
	f := setup(t)
	id := f.publish(t, `{"trigger":{"event":{"name":"order"}},
		"goal":{"conditions":{"event":{"name":"paid"}},"after":"opened","days":2},
		"steps":[{"id":"mail","send":{"template":"reminder"}},{"id":"a","wait":{"amount":1,"unit":"weeks"}}]}`)
	open := func(contact string, ago time.Duration) {
		t.Helper()
		f.exec(t, "UPDATE messages SET opened_at = $2 WHERE $1 = ANY(recipients)", contact+"@example.test", time.Now().Add(-ago))
	}
	converted := func() string {
		var out []string
		for _, r := range f.runs(t, id, "") {
			if r.ConvertedAt != nil {
				out = append(out, r.ContactID)
			}
		}

		slices.Sort(out)
		return strings.Join(out, " ")
	}

	f.track(t, events("order", "ada", "bob", "cleo", "dan", "eve")...)
	open("ada", 0)
	open("eve", 72*time.Hour)
	f.track(t, events("paid", "ada", "bob", "cleo", "dan", "eve")...)
	if got := converted(); got != "ada" {
		t.Errorf("got %q after the events", got)
	}

	open("cleo", 0)
	open("dan", time.Minute)
	f.sweep(t)
	if got := converted(); got != "ada dan" {
		t.Errorf("got %q after the sweep", got)
	}
}
