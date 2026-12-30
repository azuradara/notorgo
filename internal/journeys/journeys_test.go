package journeys_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/journeys"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/segments"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
)

const example = `{
	"trigger": {"event": {"name": "store_created"}},
	"exit": {"event": {"name": "store_deleted", "same": ["store_id"]}},
	"goal": {"conditions": {"event": {"name": "store_activated", "same": ["store_id"]}}},
	"steps": [
		{"id": "welcome", "name": "Say hello", "send": {"template": "welcome", "topic": "tips"}},
		{"id": "activated", "wait_until": {"max": {"amount": 3, "unit": "days"}, "paths": [
			{"id": "yes", "conditions": {"event": {"name": "store_activated", "since_start": true, "same": ["store_id"]}}, "steps": [{"id": "done", "exit": {}}]}
		]}},
		{"id": "is_pro", "branch": {"paths": [{"id": "pro", "conditions": {"attribute": {"name": "plan", "operator": "eq", "value": "pro"}}}], "else": [
			{"id": "pause", "wait": {"amount": 1, "unit": "hours"}}
		]}},
		{"id": "reminder", "send": {"template": "reminder"}}
	]
}`

func TestExample(t *testing.T) {
	f := setup(t)
	id := f.publish(t, example)
	f.track(t, event("ada", "store_created", "a"))
	f.track(t, event("ada", "store_created", "b"), event("ada", "store_created", "c"), event("bob", "store_activated", "b"))
	f.track(t, event("ada", "store_activated", "a"), event("ada", "store_deleted", "c"))

	want := map[string]string{
		"a": "completed: welcome activated done",
		"b": "active: welcome activated",
		"c": "exited: welcome activated",
	}
	check := func() {
		t.Helper()
		runs := f.runs(t, id, "ada")
		if len(runs) != 3 {
			t.Fatalf("got %d runs", len(runs))
		}

		for _, r := range runs {
			store := r.Event["store_id"].(string)
			converted := r.ConvertedAt != nil
			if trail(r) != want[store] || converted != (store == "a") {
				t.Errorf("%s: got %s, converted %v", store, trail(r), r.ConvertedAt)
			}
		}
	}
	check()
	f.skip(t)
	want["b"] = "active: welcome activated is_pro pause"
	check()
	f.skip(t)
	want["b"] = "completed: welcome activated is_pro pause reminder"
	check()

	page, err := f.messagesSvc.List(t.Context(), messages.Filter{Journey: id})
	if err != nil || len(page.Data) != 4 || page.Data[0].Type != "reminder" || page.Data[1].Type != "welcome" {
		t.Fatalf("got %+v %v", page, err)
	}

	welcome, err := f.messagesSvc.Get(t.Context(), page.Data[3].ID)
	if err != nil || !strings.HasPrefix(*welcome.HTML, "You a http://acme.test/preferences/") || welcome.Headers["List-Unsubscribe"] == "" {
		t.Errorf("got %+v %v", welcome, err)
	}

	j, err := f.Get(t.Context(), id)
	if err != nil || j.Runs != (journeys.RunCounts{Entered: 3, Completed: 2, Exited: 1, Converted: 1}) {
		t.Errorf("got %+v %v", j, err)
	}

	if got := j.Steps["welcome"].Messages.Queued; got != 3 {
		t.Errorf("got %d queued messages", got)
	}

	activated := j.Steps["activated"]
	if activated.Entered != 3 || activated.Waiting != 0 || activated.Paths["yes"] != 1 || activated.Paths["else"] != 1 {
		t.Errorf("got %+v", activated)
	}

	activity, err := f.Activity(t.Context(), 30, "UTC")
	if err != nil || len(activity) != 1 {
		t.Fatalf("got %+v %v", activity, err)
	}

	trend := activity[0]
	if trend.ID != id || len(trend.Entries) != 31 || trend.Converted != 1 || trend.Active != 0 {
		t.Fatalf("got %+v", trend)
	}

	var entered int64
	for _, n := range trend.Entries {
		entered += n
	}

	if entered != 3 {
		t.Errorf("got %d entries", entered)
	}
}

func TestContactRuns(t *testing.T) {
	f := setup(t)
	first := f.publish(t, `{"trigger":{"event":{"name":"order"}},"steps":[{"id":"a","name":"Pause","wait":{"amount":1,"unit":"days"}}]}`)
	second := f.publish(t, `{"trigger":{"event":{"name":"refund"}},"steps":[{"id":"b","exit":{}}]}`)
	f.track(t, event("ada", "order", "a"), event("bob", "order", "b"))
	f.track(t, event("ada", "refund", "a"))

	page, err := f.ContactRuns(t.Context(), "ada", "", 1)
	if err != nil || len(page.Data) != 1 || !page.HasMore {
		t.Fatalf("got %+v %v", page, err)
	}

	if run := page.Data[0]; run.JourneyID != second || run.StepName != "" {
		t.Fatalf("got %+v", run)
	}

	page, err = f.ContactRuns(t.Context(), "ada", page.Data[0].ID, 50)
	if err != nil || len(page.Data) != 1 || page.HasMore {
		t.Fatalf("got %+v %v", page, err)
	}

	run := page.Data[0]
	if run.JourneyID != first || run.StepName != "Pause" || run.JourneyName != "Activation" || run.ContactID != "ada" {
		t.Fatalf("got %+v", run)
	}

	if _, err := f.ContactRuns(t.Context(), "cleo", "", 50); !errors.Is(err, contacts.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestDiscard(t *testing.T) {
	f := setup(t)
	j, err := f.Create(t.Context(), journeys.Plan{Name: "a"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.Discard(t.Context(), j.ID); err == nil {
		t.Error("a journey that was never published was set back")
	}

	wait := func(days int) string {
		return fmt.Sprintf(`{"trigger":{"event":{"name":"order"}},"steps":[{"id":"a","wait":{"amount":%d,"unit":"days"}}]}`, days)
	}
	save := func(days int) journeys.Journey {
		t.Helper()
		out, err := f.Update(t.Context(), j.ID, journeys.Plan{Name: "b", Definition: parse(t, wait(days))})
		if err != nil {
			t.Fatal(err)
		}

		return out
	}

	f.republish(t, j.ID, wait(1))
	if save(1).Changed {
		t.Error("a new name is shown as a change of the published version")
	}

	changed := save(2)
	if !changed.Changed {
		t.Error("a changed step is not shown as a change")
	}

	out, err := f.Discard(t.Context(), j.ID)
	if err != nil {
		t.Fatal(err)
	}

	if out.Changed || out.Name != "b" || out.Definition.Steps[0].Wait.Amount != 1 {
		t.Errorf("got %+v", out)
	}

	if !out.UpdatedAt.After(changed.UpdatedAt) {
		t.Errorf("got %s, which is not after %s", out.UpdatedAt, changed.UpdatedAt)
	}
}

func TestConflict(t *testing.T) {
	f := setup(t)
	j, err := f.Create(t.Context(), journeys.Plan{Name: "a"})
	if err != nil {
		t.Fatal(err)
	}

	in := journeys.Plan{Name: "b", Seen: &j.UpdatedAt}
	if _, err := f.Update(t.Context(), j.ID, in); err != nil {
		t.Fatal(err)
	}

	if _, err := f.Update(t.Context(), j.ID, in); err == nil {
		t.Error("a change of somebody else was overwritten")
	}
}

func TestVersions(t *testing.T) {
	f := setup(t)
	wait := func(next string) string {
		return `{"trigger":{"event":{"name":"order"}},"steps":[{"id":"a","wait":{"amount":1,"unit":"weeks"}},{"id":"` + next + `","send":{"template":"reminder"}}]}`
	}
	id := f.publish(t, wait("first"))
	f.track(t, event("ada", "order", "a"))
	if j := f.republish(t, id, wait("second")); *j.Version != 2 || j.Changed {
		t.Fatalf("got %+v", j)
	}

	f.track(t, event("bob", "order", "b"))
	if _, err := f.Stop(t.Context(), id, false); err != nil {
		t.Fatal(err)
	}

	f.track(t, event("cleo", "order", "c"))
	f.skip(t)
	for contact, want := range map[string]string{"ada": "completed: a first", "bob": "completed: a second"} {
		if runs := f.runs(t, id, contact); len(runs) != 1 || trail(runs[0]) != want {
			t.Errorf("%s: got %+v", contact, runs)
		}
	}

	if runs := f.runs(t, id, "cleo"); len(runs) != 0 {
		t.Errorf("a stopped journey was started: %+v", runs)
	}

	f.republish(t, id, wait("third"))
	f.track(t, event("cleo", "order", "c"))
	if _, err := f.Stop(t.Context(), id, true); err != nil {
		t.Fatal(err)
	}

	f.skip(t)
	if runs := f.runs(t, id, "cleo"); len(runs) != 1 || trail(runs[0]) != "cancelled: a" {
		t.Errorf("got %+v", runs)
	}

	if err := f.Delete(t.Context(), id); err == nil {
		t.Error("a published journey was deleted")
	}
}

func TestInUse(t *testing.T) {
	f := setup(t)
	f.saveSegment(t, "pro", planIs("pro"))

	config := f.pool.Config()
	config.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(pool.Close)
	templatesSvc := templates.NewService(pool, "en")
	messagesSvc := messages.NewService(pool, nil, nil, templatesSvc, nil, settings.NewService(pool), nil, nil)
	f.Service = journeys.NewService(pool, messagesSvc, segments.NewService(pool))
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	j, err := f.Create(ctx, journeys.Plan{Name: "Pro", Definition: journeys.Definition{
		Trigger: journeys.Trigger{Match: &journeys.MatchTrigger{}, Conditions: &segments.Condition{Segment: "pro"}},
		Steps:   []journeys.Step{{ID: "a", Send: &journeys.Send{Template: "reminder"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.Publish(ctx, j.ID); err != nil {
		t.Fatal(err)
	}

	if err := f.segmentsSvc.Delete(t.Context(), "pro"); err == nil {
		t.Fatal("a segment of a journey was deleted")
	}

	if err := templatesSvc.Delete(t.Context(), "reminder"); err == nil {
		t.Fatal("a template of a journey was deleted")
	}

	if err := templatesSvc.Delete(t.Context(), "welcome"); err != nil {
		t.Fatal(err)
	}
}
