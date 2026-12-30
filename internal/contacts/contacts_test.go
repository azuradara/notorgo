package contacts_test

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db/dbtest"
)

func setup(t *testing.T) *contacts.Service {
	t.Helper()
	pool := dbtest.New(t)
	return contacts.NewService(pool, dbtest.Jobs(t, pool))
}

func TestTrack(t *testing.T) {
	s := setup(t)
	ada := contacts.Ref{
		ID:         "usr_1",
		Email:      new("Ada@Example.test"),
		Attributes: map[string]any{"plan": "free", "country": "MA"},
	}
	upgraded := contacts.Ref{ID: "usr_1", Attributes: map[string]any{"plan": "pro"}}
	past := time.Now().AddDate(0, -2, 0)
	err := s.Track(t.Context(),
		contacts.EventInput{ID: new("a"), Contact: ada, Name: "order_placed", Data: map[string]any{"store_id": "store_1"}},
		contacts.EventInput{ID: new("a"), Contact: ada, Name: "order_placed"},
		contacts.EventInput{Contact: contacts.Ref{ID: "usr_1"}, Name: "order_placed", OccurredAt: &past},
		contacts.EventInput{Contact: upgraded, Name: "login"},
	)
	if err != nil {
		t.Fatal(err)
	}

	events, err := s.Events(t.Context(), "usr_1", "order_placed", 50)
	if err != nil {
		t.Fatal(err)
	}

	if len(events) != 2 || events[0].Data["store_id"] != "store_1" {
		t.Fatalf("got %+v", events)
	}

	if events[1].OccurredAt.Sub(past).Abs() > time.Millisecond {
		t.Fatalf("got %+v", events)
	}

	c, err := s.Get(t.Context(), "usr_1")
	if err != nil {
		t.Fatal(err)
	}

	if *c.Email != "ada@example.test" || c.Attributes["plan"] != "pro" || c.Attributes["country"] != "MA" {
		t.Fatalf("got %+v", c)
	}
}

func TestLog(t *testing.T) {
	s := setup(t)
	now := time.Now().UTC().Truncate(time.Hour)
	yesterday := now.AddDate(0, 0, -1)
	old := now.AddDate(0, 0, -40)
	ada := contacts.Ref{ID: "usr_1", Email: new("ada@example.test")}
	err := s.Track(t.Context(),
		contacts.EventInput{Contact: ada, Name: "login", OccurredAt: &now},
		contacts.EventInput{Contact: ada, Name: "order_placed", OccurredAt: &now, Data: map[string]any{"total": "10"}},
		contacts.EventInput{Contact: ada, Name: "login", OccurredAt: &yesterday},
		contacts.EventInput{Contact: contacts.Ref{ID: "usr_2"}, Name: "login", OccurredAt: &yesterday},
		contacts.EventInput{Contact: ada, Name: "sign_up", OccurredAt: &old},
	)
	if err != nil {
		t.Fatal(err)
	}

	for name, c := range map[string]struct {
		contact, event string
		want           []string
	}{
		"all events": {
			want: []string{"usr_1 order_placed", "usr_1 login", "usr_2 login", "usr_1 login", "usr_1 sign_up"},
		},
		"one name": {
			event: "login",
			want:  []string{"usr_1 login", "usr_2 login", "usr_1 login"},
		},
		"one contact": {
			contact: "usr_1",
			want:    []string{"usr_1 order_placed", "usr_1 login", "usr_1 login", "usr_1 sign_up"},
		},
		"one contact and one name": {
			contact: "usr_2",
			event:   "login",
			want:    []string{"usr_2 login"},
		},
	} {
		if got := readLog(t, s, c.contact, c.event); !slices.Equal(got, c.want) {
			t.Fatalf("%s: got %v", name, got)
		}
	}

	if _, err := s.ListEvents(t.Context(), contacts.EventFilter{Contact: "usr_3", Limit: 2}); !errors.Is(err, contacts.ErrNotFound) {
		t.Fatalf("got %v", err)
	}

	page, err := s.ListEvents(t.Context(), contacts.EventFilter{Name: "login", Limit: 3})
	if err != nil {
		t.Fatal(err)
	}

	from := page.Data[2].OccurredAt
	to := page.Data[0].OccurredAt
	outside := func(e contacts.LoggedEvent) bool {
		return e.OccurredAt.Before(from) || !e.OccurredAt.Before(to)
	}
	for _, contact := range []string{"", "usr_1"} {
		page, err := s.ListEvents(t.Context(), contacts.EventFilter{Contact: contact, Name: "login", From: from, To: to, Limit: 3})
		if err != nil || len(page.Data) == 0 || slices.ContainsFunc(page.Data, outside) {
			t.Fatalf("got %+v, %v", page, err)
		}
	}

	if page, err := s.ListEvents(t.Context(), contacts.EventFilter{After: 999, Limit: 2}); err != nil || len(page.Data) != 0 {
		t.Fatalf("got %+v, %v", page, err)
	}

	names, err := s.EventNames(t.Context())
	if err != nil || len(names) != 3 || !names[0].LastOccurredAt.Equal(now) || !names[2].LastOccurredAt.Equal(old) {
		t.Fatalf("got %+v, %v", names, err)
	}
}

func readLog(t *testing.T, s *contacts.Service, contact, event string) []string {
	t.Helper()
	filter := contacts.EventFilter{Contact: contact, Name: event, Limit: 2}
	var events []string
	for {
		page, err := s.ListEvents(t.Context(), filter)
		if err != nil {
			t.Fatal(err)
		}

		for _, e := range page.Data {
			events = append(events, e.Contact.ID+" "+e.Name)
			filter.After = e.ID
		}

		if !page.HasMore {
			return events
		}
	}
}

func TestActivity(t *testing.T) {
	s := setup(t)
	now := time.Now().UTC().Truncate(time.Hour)
	yesterday := now.AddDate(0, 0, -1)
	old := now.AddDate(0, 0, -40)
	err := s.Track(t.Context(),
		contacts.EventInput{Contact: contacts.Ref{ID: "usr_1"}, Name: "login", OccurredAt: &now},
		contacts.EventInput{Contact: contacts.Ref{ID: "usr_1"}, Name: "order_placed", OccurredAt: &now},
		contacts.EventInput{Contact: contacts.Ref{ID: "usr_1"}, Name: "login", OccurredAt: &yesterday},
		contacts.EventInput{Contact: contacts.Ref{ID: "usr_2"}, Name: "login", OccurredAt: &yesterday},
		contacts.EventInput{Contact: contacts.Ref{ID: "usr_1"}, Name: "sign_up", OccurredAt: &old},
	)
	if err != nil {
		t.Fatal(err)
	}

	days, err := s.Activity(t.Context(), "", 30, "UTC")
	if err != nil {
		t.Fatal(err)
	}

	if len(days) != 31 || len(days[0].Events) != 0 {
		t.Fatalf("got %+v", days)
	}

	if !maps.Equal(days[29].Events, map[string]int64{"login": 2}) {
		t.Fatalf("got %+v", days[29])
	}

	if !maps.Equal(days[30].Events, map[string]int64{"login": 1, "order_placed": 1}) {
		t.Fatalf("got %+v", days[30])
	}

	days, err = s.Activity(t.Context(), "usr_2", 30, "UTC")
	if err != nil || !maps.Equal(days[len(days)-2].Events, map[string]int64{"login": 1}) {
		t.Fatalf("got %+v, %v", days, err)
	}

	if _, err := s.Activity(t.Context(), "", 30, "Mars/Base"); err == nil {
		t.Fatal("unknown timezone accepted")
	}

	created, err := s.Created(t.Context(), 30, "UTC")
	if err != nil || len(created) != 31 || created[0].Created != 0 || created[29].Created+created[30].Created != 2 {
		t.Fatalf("got %+v, %v", created, err)
	}

	if _, err := s.Created(t.Context(), 30, "Mars/Base"); err == nil {
		t.Fatal("unknown timezone accepted")
	}
}

func TestTrackRefusesFutureEvents(t *testing.T) {
	s := contacts.NewService(nil, nil)
	tomorrow := time.Now().Add(24 * time.Hour)
	err := s.Track(t.Context(), contacts.EventInput{Contact: contacts.Ref{ID: "usr_1"}, Name: "login", OccurredAt: &tomorrow})
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestFields(t *testing.T) {
	s := setup(t)
	for _, f := range []contacts.Fields{
		{Email: new("ada")},
		{Email: new("ada@example")},
		{Email: new("ada@example..test")},
		{Email: new("ada@-example.test")},
		{Email: new("ada@[127.0.0.1]")},
		{Email: new("Ada <ada@example.test>")},
		{Email: new("")},
		{Phone: new("0600000000")},
		{Phone: new("+212 600 000 000")},
		{Phone: new("+0600000000")},
		{Phone: new("+1234567890123456")},
		{Attributes: map[string]any{"email": "ada"}},
		{Attributes: map[string]any{"phone": "0600000000"}},
		{Attributes: map[string]any{"phone": 212600000000}},
		{Attributes: map[string]any{"locale": "fr_MA"}},
		{Attributes: map[string]any{"created_at": "yesterday"}},
		{Attributes: map[string]any{"created_at": 1767225600}},
	} {
		contact := contacts.Ref{ID: "usr_1", Fields: f}
		if err := s.Track(t.Context(), contacts.EventInput{Contact: contact, Name: "login"}); err == nil {
			t.Errorf("%+v was accepted", f)
		}
	}

	attributes := map[string]any{"email": "Ada@example.test", "phone": "+212600000000", "locale": nil, "plan": "pro"}
	c, err := s.Save(t.Context(), contacts.Ref{ID: "usr_1", Attributes: attributes})
	if err != nil {
		t.Fatal(err)
	}

	if *c.Email != "ada@example.test" || *c.Phone != "+212600000000" || c.Locale != nil || len(c.Attributes) != 1 {
		t.Fatalf("got %+v", c)
	}

	if len(attributes) != 4 {
		t.Fatalf("the attributes of the caller were changed: %+v", attributes)
	}

	joined := time.Date(2024, 2, 3, 4, 5, 6, 0, time.UTC)
	c, err = s.Save(t.Context(), contacts.Ref{ID: "usr_1", CreatedAt: &joined})
	if err != nil || !c.CreatedAt.Equal(joined) {
		t.Fatalf("got %+v %v", c, err)
	}

	c, err = s.Save(t.Context(), contacts.Ref{ID: "usr_1", Locale: new("fr")})
	if err != nil || !c.CreatedAt.Equal(joined) {
		t.Fatalf("got %+v %v", c, err)
	}
}

func TestNullCharacters(t *testing.T) {
	s := setup(t)
	attributes := map[string]any{"first_name": "A\x00da", "path": `C:\u0000`, "tags": []any{"\x00a"}}
	c, err := s.Save(t.Context(), contacts.Ref{ID: "usr_1", Attributes: attributes})
	want := map[string]any{"first_name": "Ada", "path": `C:\u0000`, "tags": []any{"a"}}
	if err != nil || !reflect.DeepEqual(c.Attributes, want) {
		t.Fatalf("got %+v %v", c.Attributes, err)
	}
}
