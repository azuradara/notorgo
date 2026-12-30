package journeys_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/journeys"
	"github.com/azuradara/notorgo/internal/objects"
	"github.com/azuradara/notorgo/internal/templates"
)

func (f fixture) company(t *testing.T, id string, attributes map[string]any, people ...string) contacts.ObjectRef {
	t.Helper()
	members := []objects.Member{}
	for _, p := range people {
		members = append(members, objects.Member{ID: p, Attributes: map[string]any{"role": "owner"}})
	}

	ref := contacts.ObjectRef{Type: "company", ID: id}
	if err := f.objectsSvc.Save(t.Context(), objects.ObjectInput{ObjectRef: ref, Attributes: attributes, Contacts: &members}); err != nil {
		t.Fatal(err)
	}

	return ref
}

func objectEvent(contact, name string, ref *contacts.ObjectRef) contacts.EventInput {
	return contacts.EventInput{Contact: contacts.Ref{ID: contact}, Name: name, Object: ref}
}

func (f fixture) saveTypes(t *testing.T) {
	t.Helper()
	for _, name := range []string{"company", "project"} {
		if _, err := f.objectsSvc.SaveType(t.Context(), objects.Type{Name: name, Label: name}); err != nil {
			t.Fatal(err)
		}
	}
}

func (f fixture) entered(t *testing.T, contact string) string {
	t.Helper()
	page, err := f.ContactRuns(t.Context(), contact, "", 50)
	if err != nil {
		t.Fatal(err)
	}

	var out []string
	for _, r := range page.Data {
		text := r.Status
		if r.Object != nil {
			text = r.Object.ID + " " + text
		}

		if r.ExitReason != nil {
			text += " " + *r.ExitReason
		}

		out = append(out, text)
	}

	slices.Sort(out)
	return strings.Join(out, ", ")
}

func TestObjectEvent(t *testing.T) {
	f := setup(t)
	f.saveTypes(t)
	if _, err := templates.NewService(f.pool, "en").Save(t.Context(), templates.Template{
		Name: "plan",
		Locales: map[string]templates.Content{"en": {
			Subject: "{{ company.name }}",
			HTML:    "{{ company.id }} {{ company.plan }} {{ relationship.role }} {{ company.missing }}",
		}},
	}); err != nil {
		t.Fatal(err)
	}

	f.save(t, "ada", nil)
	acme := f.company(t, "acme", map[string]any{"name": "Acme", "plan": "free"}, "ada")
	globex := f.company(t, "globex", map[string]any{"name": "Globex", "plan": "pro"}, "ada")
	other := f.company(t, "other", nil, "bob")
	f.publish(t, `{"object":"company","trigger":{"event":{"name":"trial_started"}},"frequency":{"type":"once"},"steps":[
		{"id":"by_plan","wait_until":{"max":{"amount":3,"unit":"days"},"paths":[
			{"id":"pro","conditions":{"object":{"type":"company","current":true,"conditions":{"attribute":{"name":"plan","operator":"eq","value":"pro"}}}}}
		],"else":[{"id":"stop","exit":{}}]}},
		{"id":"tag","update":{"attributes":{"last":"{{ company.name }}","text":"{{ relationship.role }} of {{ company.id }}"}}},
		{"id":"mail","send":{"template":"plan"}}
	]}`)
	for _, ref := range []*contacts.ObjectRef{nil, &other, {Type: "project", ID: "p"}, &acme, &globex, &acme} {
		f.track(t, objectEvent("ada", "trial_started", ref))
	}

	if got := f.entered(t, "ada"); got != "acme active, globex completed" {
		t.Fatalf("got %s", got)
	}

	var subject, html, last, text string
	if err := f.pool.QueryRow(t.Context(), `SELECT m.subject, b.html, c.attributes ->> 'last', c.attributes ->> 'text'
		FROM messages m JOIN message_bodies b ON b.message_id = m.id JOIN contacts c ON c.id = m.contact_id`).Scan(&subject, &html, &last, &text); err != nil {
		t.Fatal(err)
	}

	if subject != "Globex" || html != "globex pro owner " || last != "Globex" || text != "owner of globex" {
		t.Fatalf("got %q %q %q %q", subject, html, last, text)
	}

	f.company(t, "acme", map[string]any{"plan": "pro"}, "ada")
	f.sweep(t)
	if got := f.entered(t, "ada"); got != "acme completed, globex completed" {
		t.Fatalf("got %s", got)
	}
}

func TestObjectLeaves(t *testing.T) {
	f := setup(t)
	f.saveTypes(t)
	acme := f.company(t, "acme", nil, "ada")
	globex := f.company(t, "globex", nil, "ada")
	initech := f.company(t, "initech", nil, "ada")
	f.publish(t, `{"object":"company","trigger":{"event":{"name":"trial_started"}},"exit":{"object":{"type":"company","current":true,"conditions":{"event":{"name":"paid"}}}},"steps":[{"id":"pause","wait":{"amount":1,"unit":"days"}}]}`)
	for _, ref := range []contacts.ObjectRef{acme, globex, initech} {
		f.track(t, objectEvent("ada", "trial_started", &ref))
	}

	f.company(t, "acme", nil, "bob")
	f.track(t, objectEvent("bob", "paid", &globex))
	f.sweep(t)
	if got := f.entered(t, "ada"); got != "acme exited relationship, globex exited conditions, initech active" {
		t.Fatalf("got %s", got)
	}

	if err := f.objectsSvc.Delete(t.Context(), initech); err != nil {
		t.Fatal(err)
	}

	f.sweep(t)
	if got := f.entered(t, "ada"); got != "acme exited relationship, exited relationship, globex exited conditions" {
		t.Fatalf("got %s", got)
	}

	page, err := f.ObjectRuns(t.Context(), acme, "", 50)
	if err != nil || len(page.Data) != 1 || page.Data[0].ContactID != "ada" {
		t.Fatalf("got %+v %v", page, err)
	}
}

func TestObjectMatch(t *testing.T) {
	f := setup(t)
	f.saveTypes(t)
	pro := map[string]any{"plan": "pro"}
	free := map[string]any{"plan": "free"}
	f.company(t, "acme", pro, "ada", "bob")
	f.company(t, "globex", free, "ada")
	const flow = `{"object":"company","trigger":{"match":{%s},"conditions":{"object":{"type":"company","current":true,"conditions":{"and":[
		{"attribute":{"name":"plan","operator":"eq","value":"pro"}},
		{"relationship":{"name":"role","operator":"eq","value":"owner"}}
	]}}}},"steps":[{"id":"done","exit":{}}]}`
	id := f.publish(t, fmt.Sprintf(flow, ""))
	f.sweep(t)
	if got := f.entered(t, "ada"); got != "" {
		t.Fatalf("got %s", got)
	}

	f.company(t, "globex", pro, "ada")
	f.sweep(t)
	f.sweep(t)
	if got := f.entered(t, "ada"); got != "globex completed" {
		t.Fatalf("got %s", got)
	}

	f.company(t, "globex", free, "ada")
	f.sweep(t)
	f.company(t, "globex", pro, "ada")
	f.sweep(t)
	if got := f.entered(t, "ada"); got != "globex completed" {
		t.Fatalf("got %s", got)
	}

	if _, err := f.Stop(t.Context(), id, false); err != nil {
		t.Fatal(err)
	}

	f.company(t, "later", pro, "ada")
	f.republish(t, id, fmt.Sprintf(flow, `"existing":true`))
	findings, err := f.Check(t.Context(), id)
	if err != nil || len(findings.Issues) != 1 {
		t.Fatalf("got %+v %v", findings, err)
	}

	if got := findings.Issues[0].Text; got != "Up to 4 runs start after the publish. One contact can get 3 of them" {
		t.Fatalf("got %s", got)
	}

	f.sweep(t)
	if got := f.entered(t, "ada") + "; " + f.entered(t, "bob"); got != "acme completed, globex completed, later completed; acme completed" {
		t.Fatalf("got %s", got)
	}
}

func TestObjectDate(t *testing.T) {
	f := setup(t)
	f.saveTypes(t)
	f.save(t, "ada", map[string]any{"ends_at": time.Now().UTC().Format(time.DateOnly)})
	for id, days := range map[string]int{"acme": 7, "globex": 7, "later": 8} {
		endsAt := time.Now().UTC().AddDate(0, 0, days).Format(time.DateOnly)
		f.company(t, id, map[string]any{"ends_at": endsAt}, "ada")
	}

	id := f.publish(t, `{"object":"company","trigger":{"date":{"attribute":"ends_at","days":-7,"time":"00:00"}},"steps":[{"id":"done","exit":{}}]}`)
	f.exec(t, "UPDATE journeys SET activated_at = now() - interval '2 days' WHERE id = $1", id)
	f.sweep(t)
	f.sweep(t)
	runs, err := f.Runs(t.Context(), id, journeys.RunFilter{Limit: 50})
	if err != nil || len(runs.Data) != 2 {
		t.Fatalf("got %+v %v", runs, err)
	}

	for _, run := range runs.Data {
		if run.Object.ID == "later" {
			t.Fatalf("got %+v", run)
		}
	}
}

func TestObjectRefuses(t *testing.T) {
	f := setup(t)
	f.saveTypes(t)
	current := `{"object":{"type":"company","current":true%s}}`
	for name, definition := range map[string]string{
		"unknown type":           `{"object":"planet","trigger":{"event":{"name":"a"}},"steps":[{"id":"done","exit":{}}]}`,
		"current without object": `{"trigger":{"event":{"name":"a"}},"exit":` + fmt.Sprintf(current, "") + `,"steps":[{"id":"done","exit":{}}]}`,
		"current of another":     `{"object":"project","trigger":{"event":{"name":"a"}},"exit":` + fmt.Sprintf(current, "") + `,"steps":[{"id":"done","exit":{}}]}`,
		"current with a count":   `{"object":"company","trigger":{"event":{"name":"a"}},"exit":` + fmt.Sprintf(current, `,"at_least":2`) + `,"steps":[{"id":"done","exit":{}}]}`,
	} {
		id := f.create(t, definition)
		if _, err := f.Publish(t.Context(), id); err == nil {
			t.Errorf("%s: the journey was published", name)
		}
	}
}

func TestObjectAndContactEvent(t *testing.T) {
	f := setup(t)
	f.saveTypes(t)
	acme := f.company(t, "acme", nil, "ada")
	for _, object := range []string{"", `"object":"company",`, ""} {
		f.publish(t, `{`+object+`"trigger":{"event":{"name":"trial_started"}},"steps":[{"id":"done","exit":{}}]}`)
	}

	f.track(t, objectEvent("ada", "trial_started", &acme))
	if got := f.entered(t, "ada"); got != "acme completed, completed, completed" {
		t.Fatalf("got %s", got)
	}
}
