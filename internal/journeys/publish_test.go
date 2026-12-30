package journeys_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/azuradara/notorgo/internal/segments"
)

func TestPublishRefuses(t *testing.T) {
	f := setup(t)
	send := `"send":{"template":"reminder"}`
	wait := `"wait":{"amount":1,"unit":"days"}`
	steps := func(steps string) string {
		return `{"trigger":{"event":{"name":"order"}},"steps":[` + steps + `]}`
	}
	for want, definition := range map[string]string{
		"the trigger needs exactly one":                                   `{"trigger":{},"steps":[{"id":"a",` + send + `}]}`,
		"the trigger has no conditions":                                   `{"trigger":{"match":{}},"steps":[{"id":"a",` + send + `}]}`,
		"trigger: the event is missing":                                   `{"trigger":{"event":{"name":""}},"steps":[{"id":"a",` + send + `}]}`,
		"trigger: order: since_start and same are only":                   `{"trigger":{"match":{},"conditions":{"event":{"name":"order","since_start":true}}},"steps":[{"id":"a",` + send + `}]}`,
		"the journey has no steps":                                        steps(""),
		"the step ID a is used twice":                                     steps(`{"id":"b","branch":{"paths":[{"id":"c"}],"else":[{"id":"a",` + send + `}]}},{"id":"a",` + send + `}`),
		"step a: no step can follow an exit":                              steps(`{"id":"a","exit":{}},{"id":"b",` + send + `}`),
		"step a: a step needs exactly one":                                steps(`{"id":"a"}`),
		"step a: the wait is shorter":                                     steps(`{"id":"a","wait":{"amount":53,"unit":"weeks"}}`),
		"step a: up_to is not higher":                                     steps(`{"id":"a","wait":{"amount":2,"up_to":1,"unit":"weeks"}}`),
		"step a: the window does not end":                                 steps(`{"id":"a","window":{"from":"17:00","to":"09:00"}}`),
		"step a: unknown template missing":                                steps(`{"id":"a","send":{"template":"missing"}}`),
		"step a: unknown topic missing":                                   steps(`{"id":"a","send":{"template":"welcome","topic":"missing"}}`),
		"step a: reminder (en): There is no unsubscribe link":             steps(`{"id":"a","send":{"template":"reminder","topic":"tips"}}`),
		"step a: welcome (en): There is an unsubscribe link and no topic": steps(`{"id":"a","send":{"template":"welcome"}}`),
		"step a: plan: unknown operator":                                  steps(`{"id":"a","only_if":{"attribute":{"name":"plan","operator":"is"}},` + wait + `}`),
		"step a: unknown segment missing":                                 steps(`{"id":"a","only_if":{"segment":"missing"},` + wait + `}`),
		"step a: there is no message step b":                              steps(`{"id":"a","only_if":{"message":{"did":"opened","step":"b"}},` + wait + `},{"id":"b",` + wait + `}`),
		"step a: broken (en): The link \"Shop\" has no address":           steps(`{"id":"a","send":{"template":"broken"}}`),
		"step a: a branch needs a path":                                   steps(`{"id":"a","branch":{"paths":[]}}`),
		"step a: the path b has no conditions":                            steps(`{"id":"a","branch":{"paths":[{"id":"b"}]}}`),
		"step a: the path ID else is used twice":                          steps(`{"id":"a","branch":{"paths":[{"id":"else"}]}}`),
		"step a: the paths add up to 50%":                                 steps(`{"id":"a","split":{"paths":[{"id":"b","percent":50}]}}`),
		"step a: the attribute \"email\" cannot be changed":               steps(`{"id":"a","update":{"attributes":{"email":"x"}}}`),
		"step a: invalid email address nowhere":                           steps(`{"id":"a","send":{"template":"reminder","from":"nowhere"}}`),
		"frequency needs days for interval":                               `{"trigger":{"event":{"name":"order"}},"frequency":{"type":"interval"},"steps":[{"id":"a",` + send + `}]}`,
		"exit: same needs a journey that starts":                          `{"trigger":{"date":{"attribute":"birthday"}},"exit":{"event":{"name":"order","same":["id"]}},"steps":[{"id":"a",` + send + `}]}`,
		"step b: the window does not end":                                 steps(`{"id":"b","window":{"to":"00:00"}}`),
		"trigger: conditions are nested more than 10 levels":              `{"trigger":{"event":{"name":"order"},"conditions":` + nested(10) + `},"steps":[{"id":"a",` + send + `}]}`,
		"unknown timezone Local":                                          `{"trigger":{"event":{"name":"order"}},"timezone":"Local","steps":[{"id":"a",` + send + `}]}`,
		"unknown timezone Mars":                                           `{"trigger":{"event":{"name":"order"}},"timezone":"Mars","steps":[{"id":"a",` + send + `}]}`,
	} {
		id := f.create(t, definition)
		if _, err := f.Publish(t.Context(), id); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}

func nested(levels int) string {
	return strings.Repeat(`{"and":[`, levels-1) + `{"attribute":{"name":"plan","operator":"eq","value":"pro"}}` + strings.Repeat("]}", levels-1)
}

func TestDeepSegment(t *testing.T) {
	f := setup(t)
	var deep segments.Condition
	if err := json.Unmarshal([]byte(nested(10)), &deep); err != nil {
		t.Fatal(err)
	}

	f.saveSegment(t, "deep", &deep)
	f.save(t, "ada", map[string]any{"plan": "pro"})
	id := f.publish(t, `{"trigger":{"event":{"name":"order"},"conditions":{"segment":"deep"}},"steps":[{"id":"a","wait":{"amount":1,"unit":"days"}}]}`)
	f.track(t, event("ada", "order", "a"))
	if got := f.trails(t, id); got != "ada active: a" {
		t.Errorf("got %q", got)
	}
}

func TestTriggerChange(t *testing.T) {
	f := setup(t)
	journey := func(trigger string) string {
		return `{"trigger":` + trigger + `,"steps":[{"id":"a","wait":{"amount":1,"unit":"days"}}]}`
	}
	match := func(options string) string {
		return journey(`{"match":{` + options + `},"conditions":{"attribute":{"name":"plan","operator":"eq","value":"pro"}}}`)
	}
	f.save(t, "ada", map[string]any{"plan": "pro", "renews": time.Now().UTC().Format(time.DateOnly)})
	id := f.publish(t, match(""))
	other := f.publish(t, match(""))
	f.sweep(t)
	if got := f.trails(t, id); got != "" {
		t.Fatalf("got %q", got)
	}

	if _, err := f.Stop(t.Context(), id, false); err != nil {
		t.Fatal(err)
	}

	f.republish(t, id, match(`"existing":true`))
	f.republish(t, other, journey(`{"date":{"attribute":"renews","time":"00:00"}}`))
	f.exec(t, "UPDATE journeys SET activated_at = now() - interval '2 days'")
	f.sweep(t)
	for _, id := range []string{id, other} {
		if got := f.trails(t, id); got != "ada active: a" {
			t.Errorf("got %q", got)
		}
	}
}
