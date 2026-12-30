package journeys_test

import (
	"strings"
	"testing"
	"time"
)

func TestEntry(t *testing.T) {
	for _, c := range []struct {
		name, trigger, frequency string
		want                     int
	}{
		{"always", `"event":{"name":"order"}`, `{}`, 3},
		{"once", `"event":{"name":"order"}`, `{"type":"once"}`, 1},
		{"interval", `"event":{"name":"order"}`, `{"type":"interval","days":2}`, 1},
		{"where", `"event":{"name":"order","where":[{"name":"store_id","operator":"in","value":["a","b"]}]}`, `{}`, 2},
		{"conditions", `"event":{"name":"order"},"conditions":{"attribute":{"name":"plan","operator":"eq","value":"pro"}}`, `{}`, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f := setup(t)
			id := f.publish(t, `{"trigger":{`+c.trigger+`},"frequency":`+c.frequency+`,"steps":[{"id":"a","wait":{"amount":1,"unit":"days"}}]}`)
			imported := event("ada", "order", "a")
			imported.Backfill = true
			f.track(t, imported, event("ada", "order", "a"), event("ada", "order", "b"), event("ada", "order", "c"))
			if runs := f.runs(t, id, "ada"); len(runs) != c.want {
				t.Errorf("got %d runs, want %d", len(runs), c.want)
			}
		})
	}
}

func TestMatchTrigger(t *testing.T) {
	f := setup(t)
	f.saveSegment(t, "pro", planIs("pro"))

	journey := func(match, frequency string) string {
		return `{"trigger":{"match":` + match + `,"conditions":{"segment":"pro"}},"frequency":` + frequency + `,"steps":[{"id":"a","wait":{"amount":1,"unit":"days"}}]}`
	}
	f.save(t, "ada", map[string]any{"plan": "pro"})
	f.save(t, "bob", map[string]any{"plan": "free"})
	first := f.publish(t, journey(`{}`, `{}`))
	again := f.publish(t, journey(`{}`, `{"type":"always"}`))
	existing := f.publish(t, journey(`{"existing":true}`, `{}`))
	check := func(step string, want ...string) {
		t.Helper()
		f.sweep(t)
		for i, id := range []string{first, again, existing} {
			if got := f.trails(t, id); got != want[i] {
				t.Errorf("%s, journey %d: got %q", step, i, got)
			}
		}
	}
	check("start", "", "", "ada active: a")
	f.save(t, "bob", map[string]any{"plan": "pro"})
	check("bob upgrades", "bob active: a", "bob active: a", "ada active: a, bob active: a")
	f.skip(t)
	check("nothing changes", "bob completed: a", "bob completed: a", "ada completed: a, bob completed: a")
	f.save(t, "bob", map[string]any{"plan": "free"})
	f.sweep(t)
	f.save(t, "bob", map[string]any{"plan": "pro"})
	check("bob upgrades again", "bob completed: a", "bob active: a, bob completed: a", "ada completed: a, bob completed: a")

	f.republish(t, first, strings.Replace(journey(`{}`, `{}`), `"unit":"days"`, `"unit":"weeks"`, 1))
	f.save(t, "cleo", map[string]any{"plan": "pro"})
	check("new version", "bob completed: a, cleo active: a", "bob active: a, bob completed: a, cleo active: a", "ada completed: a, bob completed: a, cleo active: a")
	if err := f.segmentsSvc.Delete(t.Context(), "pro"); err == nil {
		t.Error("a segment that is used in a journey was deleted")
	}
}

func TestManualSegment(t *testing.T) {
	f := setup(t)
	f.saveSegment(t, "testers", nil)
	f.save(t, "ada", nil)
	f.save(t, "bob", nil)
	id := f.publish(t, `{"trigger":{"match":{},"conditions":{"segment":"testers"}},"exit":{"not":{"segment":"testers"}},"steps":[{"id":"a","wait":{"amount":1,"unit":"days"}}]}`)
	if err := f.segmentsSvc.Add(t.Context(), "testers", "ada"); err != nil {
		t.Fatal(err)
	}

	f.sweep(t)
	if got := f.trails(t, id); got != "ada active: a" {
		t.Errorf("after ada is added: got %q", got)
	}

	if err := f.segmentsSvc.Remove(t.Context(), "testers", "ada"); err != nil {
		t.Fatal(err)
	}

	f.sweep(t)
	if got := f.trails(t, id); !strings.HasPrefix(got, "ada exited") {
		t.Errorf("after ada is removed: got %q", got)
	}
}

func TestDateTrigger(t *testing.T) {
	f := setup(t)
	now := time.Now().UTC()
	for id, date := range map[string]any{
		"today":    now.Format(time.DateOnly),
		"tomorrow": now.AddDate(0, 0, 1).Format(time.DateOnly),
		"past":     now.AddDate(-3, 0, 0).Format(time.DateOnly),
		"time":     now.Format(time.RFC3339),
		"text":     "soon",
		"infinite": "infinity",
		"number":   12,
	} {
		f.save(t, id, map[string]any{"birthday": date})
	}

	journey := func(date string) string {
		return `{"trigger":{"date":{"attribute":"birthday",` + date + `}},"steps":[{"id":"a","wait":{"amount":1,"unit":"days"}}]}`
	}
	ids := map[string]string{}
	for date, want := range map[string]string{
		`"time":"00:00"`:                   "time active: a, today active: a",
		`"time":"00:00","repeat":"yearly"`: "past active: a, time active: a, today active: a",
		`"time":"00:00","days":-1`:         "tomorrow active: a",
	} {
		ids[f.publish(t, journey(date))] = want
	}

	f.exec(t, "UPDATE journeys SET activated_at = now() - interval '2 days'")

	late := f.publish(t, journey(`"time":"00:00"`))
	f.sweep(t)
	f.sweep(t)
	for id, want := range ids {
		if got := f.trails(t, id); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}

	if got := f.trails(t, late); got != "" {
		t.Errorf("a time before the publish started the journey: %s", got)
	}
}
