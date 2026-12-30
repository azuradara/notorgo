package segments_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/objects"
	"github.com/azuradara/notorgo/internal/segments"
)

func attribute(name, operator string, value any) segments.Condition {
	return segments.Condition{Attribute: &segments.Filter{Name: name, Operator: operator, Value: value}}
}

func parse(t *testing.T, definition string) segments.Condition {
	t.Helper()
	var c segments.Condition
	if err := json.Unmarshal([]byte(definition), &c); err != nil {
		t.Fatal(err)
	}

	return c
}

func contactID(t *testing.T, contactsSvc *contacts.Service, id string) int64 {
	t.Helper()
	row, err := contactsSvc.Find(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return row.ID
}

func TestConditions(t *testing.T) {
	pool := dbtest.New(t)
	contactsSvc := contacts.NewService(pool, dbtest.Jobs(t, pool))
	segmentsSvc := segments.NewService(pool)
	contact := func(id, locale string, attributes map[string]any) contacts.Ref {
		return contacts.Ref{ID: id, Email: new(id + "@example.test"), Locale: &locale, Attributes: attributes}
	}
	order := func(c contacts.Ref, days, total int) contacts.EventInput {
		return contacts.EventInput{
			Contact:    c,
			Name:       "order",
			Data:       map[string]any{"total": total},
			OccurredAt: new(time.Now().AddDate(0, 0, -days)),
		}
	}
	ada := contact("ada", "fr", map[string]any{
		"plan":       "pro",
		"stores":     3,
		"trial_ends": time.Now().AddDate(0, 0, -2).Format(time.RFC3339),
	})
	bob := contact("bob", "fr", map[string]any{"plan": "free", "stores": "3", "trial_ends": "soon"})
	cleo := contact("cleo", "ar", map[string]any{"created_at": "2025-01-31T08:59:59Z"})
	if _, err := contactsSvc.Save(t.Context(), cleo); err != nil {
		t.Fatal(err)
	}

	if err := contactsSvc.Track(t.Context(), order(ada, 1, 50), order(ada, 2, 200), order(ada, 60, 10), order(bob, 90, 200)); err != nil {
		t.Fatal(err)
	}

	if _, err := pool.Exec(t.Context(), `INSERT INTO messages (request, contact_id, channel, type, sender, recipients, reply_to, subject, sent_at, opened_at)
		SELECT '', id, 'email', 'welcome', 'a', ARRAY[email], '{}', 'a', now(), CASE WHEN external_id = 'ada' THEN now() - interval '40 days' END FROM contacts WHERE external_id <> 'cleo'`); err != nil {
		t.Fatal(err)
	}

	french := segments.Segment{Name: "french", Conditions: new(attribute("locale", "eq", "fr"))}
	if _, err := segmentsSvc.Save(t.Context(), french); err != nil {
		t.Fatal(err)
	}

	if _, err := pool.Exec(t.Context(), `WITH app AS (INSERT INTO push_apps (project_id, credentials, data) VALUES ('acme', '', '{}') RETURNING id)
		INSERT INTO devices (token, contact_id, app_id, platform, app_version, seen_at)
		SELECT c.external_id || p, c.id, app.id, p, '', now() - make_interval(days => CASE WHEN c.external_id = 'ada' THEN 40 ELSE 0 END)
		FROM contacts c, app, unnest(ARRAY['android', 'ios']) p WHERE c.external_id = 'ada' OR c.external_id = 'bob' AND p = 'ios'`); err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		conditions string
		want       []string
	}{
		{`{"device":{}}`, []string{"ada", "bob"}},
		{`{"device":{"platform":"android"}}`, []string{"ada"}},
		{`{"device":{"in_last_days":30}}`, []string{"bob"}},
		{`{"not":{"device":{}}}`, []string{"cleo"}},
		{`{"attribute":{"name":"locale","operator":"eq","value":"fr"}}`, []string{"ada", "bob"}},
		{`{"not":{"attribute":{"name":"plan","operator":"eq","value":"pro"}}}`, []string{"bob", "cleo"}},
		{`{"attribute":{"name":"plan","operator":"in","value":["pro","team"]}}`, []string{"ada"}},
		{`{"attribute":{"name":"stores","operator":"gte","value":3}}`, []string{"ada"}},
		{`{"attribute":{"name":"plan","operator":"exists"}}`, []string{"ada", "bob"}},
		{`{"attribute":{"name":"email","operator":"contains","value":"CLEO@"}}`, []string{"cleo"}},
		{`{"attribute":{"name":"trial_ends","operator":"in_last_days","value":7}}`, []string{"ada"}},
		{`{"attribute":{"name":"created_at","operator":"in_last_days","value":1}}`, []string{"ada", "bob"}},
		{`{"attribute":{"name":"trial_ends","operator":"more_than_days_ago","value":1}}`, []string{"ada"}},
		{`{"attribute":{"name":"trial_ends","operator":"in_next_days","value":7}}`, nil},
		{`{"attribute":{"name":"trial_ends","operator":"after","value":"2020-01-31"}}`, []string{"ada"}},
		{`{"attribute":{"name":"trial_ends","operator":"before","value":"2020-01-31"}}`, nil},
		{`{"attribute":{"name":"created_at","operator":"before","value":"2025-01-31T10:00:00+01:00"}}`, []string{"cleo"}},
		{`{"message":{"did":"sent"}}`, []string{"ada", "bob"}},
		{`{"message":{"did":"opened","type":"welcome"}}`, []string{"ada"}},
		{`{"message":{"did":"opened","in_last_days":30}}`, nil},
		{`{"message":{"did":"sent","type":"other"}}`, nil},
		{`{"segment":"french"}`, []string{"ada", "bob"}},
		{`{"not":{"segment":"french"}}`, []string{"cleo"}},
		{`{"and":[{"segment":"french"},{"attribute":{"name":"plan","operator":"eq","value":"pro"}}]}`, []string{"ada"}},
		{`{"event":{"name":"order"}}`, []string{"ada", "bob"}},
		{`{"event":{"name":"order","at_least":2,"in_last_days":30}}`, []string{"ada"}},
		{`{"event":{"name":"order","at_least":1,"at_most":1}}`, []string{"bob"}},
		{`{"event":{"name":"order","in_last_days":30,"where":[{"name":"total","operator":"gt","value":300}]}}`, nil},
		{`{"event":{"name":"order","where":[{"name":"total","operator":"gte","value":200}]}}`, []string{"ada", "bob"}},
		{`{"not":{"event":{"name":"order","in_last_days":30}}}`, []string{"bob", "cleo"}},
		{`{"or":[{"attribute":{"name":"locale","operator":"eq","value":"ar"}},{"and":[{"attribute":{"name":"plan","operator":"eq","value":"free"}},{"event":{"name":"order"}}]}]}`, []string{"bob", "cleo"}},
		{`{"attribute":{"name":"x' OR true --","operator":"eq","value":"' OR true --"}}`, nil},
	} {
		condition := parse(t, c.conditions)
		got, err := segmentsSvc.Preview(t.Context(), segments.Query{Conditions: &condition})
		if err != nil {
			t.Fatalf("%s: %v", c.conditions, err)
		}

		var ids []string
		for _, p := range got.Contacts {
			ids = append(ids, p.ID)
		}

		slices.Sort(ids)
		if !slices.Equal(ids, c.want) || int(got.Count) != len(c.want) {
			t.Errorf("%s: got %+v, want %v", c.conditions, got, c.want)
		}

		for _, id := range []string{"ada", "bob", "cleo"} {
			ok, err := segmentsSvc.Matches(t.Context(), contactID(t, contactsSvc, id), nil, condition)
			if err != nil || ok != slices.Contains(c.want, id) {
				t.Errorf("%s: %s matches %v, %v", c.conditions, id, ok, err)
			}
		}
	}
}

func TestObjects(t *testing.T) {
	pool := dbtest.New(t)
	contactsSvc := contacts.NewService(pool, dbtest.Jobs(t, pool))
	objectsSvc := objects.NewService(pool, contactsSvc)
	segmentsSvc := segments.NewService(pool)
	if _, err := objectsSvc.SaveType(t.Context(), objects.Type{Name: "company", Label: "Companies"}); err != nil {
		t.Fatal(err)
	}

	company := func(id, plan string, roles map[string]string) objects.ObjectInput {
		members := []objects.Member{}
		for contact, role := range roles {
			members = append(members, objects.Member{ID: contact, Attributes: map[string]any{"role": role}})
		}

		return objects.ObjectInput{
			Type:       "company",
			ID:         id,
			Attributes: map[string]any{"plan": plan},
			Contacts:   &members,
		}
	}
	if err := objectsSvc.Save(
		t.Context(),
		company("acme", "pro", map[string]string{"ada": "owner", "bob": "staff"}),
		company("globex", "free", map[string]string{"ada": "staff", "bob": "owner"}),
		company("initech", "pro", map[string]string{"cleo": "owner"}),
	); err != nil {
		t.Fatal(err)
	}

	if _, err := contactsSvc.Save(t.Context(), contacts.Ref{ID: "dan"}); err != nil {
		t.Fatal(err)
	}

	paid := contacts.EventInput{
		Contact: contacts.Ref{ID: "bob"},
		Name:    "invoice_paid",
		Object:  &contacts.ObjectRef{Type: "company", ID: "acme"},
	}
	if err := contactsSvc.Track(t.Context(), paid, paid); err != nil {
		t.Fatal(err)
	}

	for conditions, want := range map[string][]string{
		`{"object":{"type":"company"}}`:              {"ada", "bob", "cleo"},
		`{"not":{"object":{"type":"company"}}}`:      {"dan"},
		`{"object":{"type":"planet"}}`:               nil,
		`{"object":{"type":"company","at_least":2}}`: {"ada", "bob"},
		`{"object":{"type":"company","at_most":1}}`:  {"cleo"},
		`{"object":{"type":"company","conditions":{"attribute":{"name":"plan","operator":"eq","value":"free"}}}}`:                                                                                                                      {"ada", "bob"},
		`{"object":{"type":"company","conditions":{"and":[{"attribute":{"name":"plan","operator":"eq","value":"pro"}},{"relationship":{"name":"role","operator":"eq","value":"owner"}}]}}}`:                                            {"ada", "cleo"},
		`{"and":[{"object":{"type":"company","conditions":{"attribute":{"name":"plan","operator":"eq","value":"pro"}}}},{"object":{"type":"company","conditions":{"relationship":{"name":"role","operator":"eq","value":"owner"}}}}]}`: {"ada", "bob", "cleo"},
		`{"not":{"object":{"type":"company","conditions":{"not":{"attribute":{"name":"plan","operator":"eq","value":"pro"}}}}}}`:                                                                                                       {"cleo", "dan"},
		`{"object":{"type":"company","conditions":{"event":{"name":"invoice_paid","at_least":2}}}}`:                                                                                                                                    {"ada", "bob"},
		`{"object":{"type":"company","conditions":{"event":{"name":"invoice_paid","at_least":3}}}}`:                                                                                                                                    nil,
		`{"object":{"type":"company","conditions":{"and":[{"attribute":{"name":"plan","operator":"eq","value":"pro"}},{"not":{"event":{"name":"invoice_paid","in_last_days":30}}}]}}}`:                                                 {"cleo"},
		`{"object":{"type":"company","conditions":{"attribute":{"name":"created_at","operator":"in_last_days","value":1}}}}`:                                                                                                           {"ada", "bob", "cleo"},
	} {
		condition := parse(t, conditions)
		got, err := segmentsSvc.Preview(t.Context(), segments.Query{Conditions: &condition})
		if err != nil {
			t.Fatalf("%s: %v", conditions, err)
		}

		var ids []string
		for _, id := range []string{"ada", "bob", "cleo", "dan"} {
			ok, err := segmentsSvc.Matches(t.Context(), contactID(t, contactsSvc, id), nil, condition)
			if err != nil {
				t.Fatalf("%s: %v", conditions, err)
			}

			previewed := slices.ContainsFunc(got.Contacts, func(c contacts.Contact) bool { return c.ID == id })
			if ok != previewed {
				t.Errorf("%s: the preview and the match of %s differ", conditions, id)
			}

			if ok {
				ids = append(ids, id)
			}
		}

		if !slices.Equal(ids, want) {
			t.Errorf("%s: got %v, want %v", conditions, ids, want)
		}
	}
}

func TestSaveRefuses(t *testing.T) {
	segmentsSvc := segments.NewService(nil)
	deep := segments.Condition{Event: &segments.EventFilter{Name: "order"}}
	for range 10 {
		deep = segments.Condition{Not: new(deep)}
	}

	inObject := func(c segments.Condition) segments.Condition {
		return segments.Condition{Object: &segments.ObjectFilter{Type: "company", Conditions: &c}}
	}

	for name, conditions := range map[string]segments.Condition{
		"empty": {},
		"two kinds": {
			Not:   &segments.Condition{Event: &segments.EventFilter{Name: "a"}},
			Event: &segments.EventFilter{Name: "a"},
		},
		"empty child":                    {And: []segments.Condition{{}}},
		"list for eq":                    attribute("a", "eq", []any{"b"}),
		"no date":                        attribute("a", "before", "soon"),
		"no value":                       attribute("a", "gt", nil),
		"low at_most":                    {Event: &segments.EventFilter{Name: "a", AtLeast: 3, AtMost: 2}},
		"too many levels":                deep,
		"relationship outside an object": {Related: &segments.Filter{Name: "role", Operator: "exists"}},
		"segment in an object":           inObject(segments.Condition{Segment: "a"}),
		"object in an object":            inObject(segments.Condition{Object: &segments.ObjectFilter{Type: "company"}}),
	} {
		if _, err := segmentsSvc.Save(t.Context(), segments.Segment{Name: "x", Conditions: &conditions}); err == nil {
			t.Errorf("%s was saved", name)
		}
	}
}

func TestSegmentInSegment(t *testing.T) {
	pool := dbtest.New(t)
	segmentsSvc := segments.NewService(pool)
	save := func(name string, c segments.Condition) error {
		_, err := segmentsSvc.Save(t.Context(), segments.Segment{Name: name, Conditions: &c})
		return err
	}
	if err := save("a", attribute("plan", "exists", nil)); err != nil {
		t.Fatal(err)
	}

	if err := save("b", segments.Condition{Not: &segments.Condition{Segment: "a"}}); err != nil {
		t.Fatal(err)
	}

	for name, c := range map[string]segments.Condition{
		"a": {And: []segments.Condition{{Segment: "b"}}},
		"c": {Segment: "missing"},
		"d": {Segment: "d"},
		"e": {Event: &segments.EventFilter{Name: "order", SinceStart: true}},
		"f": {Segment: "a", Event: &segments.EventFilter{Name: "order"}},
	} {
		if err := save(name, c); err == nil {
			t.Errorf("%s was saved", name)
		}
	}

	if err := segmentsSvc.Delete(t.Context(), "a"); err == nil {
		t.Error("a segment that is used in another one was deleted")
	}

	if err := segmentsSvc.Delete(t.Context(), "b"); err != nil {
		t.Error(err)
	}
}

func TestSearch(t *testing.T) {
	pool := dbtest.New(t)
	contactsSvc := contacts.NewService(pool, nil)
	segmentsSvc := segments.NewService(pool)
	for _, c := range []contacts.Ref{
		{
			ID:         "usr_1",
			Email:      new("ada@acme.test"),
			Phone:      new("+212612345678"),
			Attributes: map[string]any{"first_name": "Ada", "last_name": "Lovelace", "plan": "pro"},
		},
		{ID: "usr_2", Email: new("bob@acme.test"), Attributes: map[string]any{"name": "بوب", "plan": "free"}},
		{ID: "usrx3", Attributes: map[string]any{"plan": "pro"}},
	} {
		if _, err := contactsSvc.Save(t.Context(), c); err != nil {
			t.Fatal(err)
		}
	}

	paying := &segments.Condition{Or: []segments.Condition{
		attribute("plan", "eq", "pro"),
		attribute("plan", "eq", "team"),
	}}
	for _, c := range []struct {
		query segments.Query
		after string
		want  string
		more  bool
	}{
		{segments.Query{}, "", "usrx3 usr_2", true},
		{segments.Query{}, "usr_2", "usr_1", false},
		{segments.Query{Search: "CME.te"}, "", "usr_2 usr_1", false},
		{segments.Query{Search: "usr_"}, "", "usr_2 usr_1", false},
		{segments.Query{Search: " lovelace  ada "}, "", "usr_1", false},
		{segments.Query{Search: "بوب"}, "", "usr_2", false},
		{segments.Query{Search: "0612345678"}, "", "usr_1", false},
		{segments.Query{Search: "0000000"}, "", "", false},
		{segments.Query{Search: "%"}, "", "", false},
		{segments.Query{Search: `\`}, "", "", false},
		{segments.Query{Search: "plan"}, "", "", false},
		{segments.Query{Conditions: paying}, "", "usrx3 usr_1", false},
		{segments.Query{Search: "ada", Conditions: paying}, "", "usr_1", false},
		{segments.Query{Search: "bob", Conditions: paying}, "", "", false},
	} {
		page, err := segmentsSvc.Search(t.Context(), c.query, c.after, 2)
		if err != nil {
			t.Fatal(err)
		}

		var got []string
		for _, p := range page.Data {
			got = append(got, p.ID)
		}

		if strings.Join(got, " ") != c.want || page.HasMore != c.more {
			t.Errorf("%+v after %q: got %v %v", c.query, c.after, got, page.HasMore)
		}
	}

	if got, err := segmentsSvc.Preview(t.Context(), segments.Query{Search: "ada", Conditions: paying}); err != nil || got.Count != 1 {
		t.Errorf("got %+v %v", got, err)
	}
}

func TestManualSegment(t *testing.T) {
	pool := dbtest.New(t)
	contactsSvc := contacts.NewService(pool, dbtest.Jobs(t, pool))
	segmentsSvc := segments.NewService(pool)
	for _, id := range []string{"ada", "bob", "cleo"} {
		if _, err := contactsSvc.Save(t.Context(), contacts.Ref{ID: id}); err != nil {
			t.Fatal(err)
		}
	}

	planned := new(attribute("plan", "exists", nil))
	for _, segment := range []segments.Segment{{Name: "testers"}, {Name: "testers"}, {Name: "planned", Conditions: planned}} {
		if _, err := segmentsSvc.Save(t.Context(), segment); err != nil {
			t.Fatal(err)
		}
	}

	for _, segment := range []segments.Segment{{Name: "testers", Conditions: planned}, {Name: "planned"}} {
		if _, err := segmentsSvc.Save(t.Context(), segment); err == nil {
			t.Errorf("%s was changed into the other kind", segment.Name)
		}
	}

	for _, id := range []string{"ada", "ada", "bob", "cleo"} {
		if err := segmentsSvc.Add(t.Context(), "testers", id); err != nil {
			t.Fatal(err)
		}
	}

	if err := segmentsSvc.Remove(t.Context(), "testers", "bob"); err != nil {
		t.Fatal(err)
	}

	for _, refused := range []struct{ segment, contact string }{
		{"planned", "ada"},
		{"missing", "ada"},
		{"testers", "missing"},
	} {
		if err := segmentsSvc.Add(t.Context(), refused.segment, refused.contact); err == nil {
			t.Errorf("%s was added to %s", refused.contact, refused.segment)
		}
	}

	testers := segments.Condition{Segment: "testers"}
	var ids []string
	for after := ""; ; after = ids[len(ids)-1] {
		page, err := segmentsSvc.Search(t.Context(), segments.Query{Conditions: &testers}, after, 1)
		if err != nil {
			t.Fatal(err)
		}

		ids = append(ids, page.Data[0].ID)
		if !page.HasMore {
			break
		}
	}

	if !slices.Equal(ids, []string{"cleo", "ada"}) {
		t.Errorf("got %v", ids)
	}

	for _, c := range []struct {
		conditions segments.Condition
		want       []string
	}{
		{testers, []string{"ada", "cleo"}},
		{segments.Condition{Not: &testers}, []string{"bob"}},
	} {
		got, err := segmentsSvc.Preview(t.Context(), segments.Query{Conditions: &c.conditions})
		if err != nil {
			t.Fatal(err)
		}

		var ids []string
		for _, contact := range got.Contacts {
			ids = append(ids, contact.ID)
		}

		if !slices.Equal(ids, c.want) || int(got.Count) != len(c.want) {
			t.Errorf("got %+v, want %v", got, c.want)
		}
	}

	where, args, err := segmentsSvc.Where(t.Context(), "testers")
	if err != nil {
		t.Fatal(err)
	}

	var n int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM contacts c WHERE "+where, args...).Scan(&n); err != nil || n != 2 {
		t.Errorf("a broadcast gets %d contacts, %v", n, err)
	}
}
