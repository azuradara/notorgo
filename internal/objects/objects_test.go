package objects_test

import (
	"errors"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/objects"
)

func setup(t *testing.T) (*objects.Service, *contacts.Service) {
	t.Helper()
	pool := dbtest.New(t)
	contactsSvc := contacts.NewService(pool, dbtest.Jobs(t, pool))
	s := objects.NewService(pool, contactsSvc)
	if _, err := s.SaveType(t.Context(), objects.Type{Name: "company", Label: "Companies"}); err != nil {
		t.Fatal(err)
	}

	return s, contactsSvc
}

func company(id string, attributes map[string]any, members ...objects.Member) objects.ObjectInput {
	return objects.ObjectInput{Type: "company", ID: id, Attributes: attributes, Contacts: &members}
}

func status(err error) int {
	if e, ok := errors.AsType[huma.StatusError](err); ok {
		return e.GetStatus()
	}

	return 0
}

func TestSave(t *testing.T) {
	s, contactsSvc := setup(t)
	acme := contacts.ObjectRef{Type: "company", ID: "acme"}
	err := s.Save(t.Context(),
		company("globex", nil, objects.Member{ID: "ada"}),
		company("acme", map[string]any{"name": "Acme", "plan": "free"},
			objects.Member{ID: "ada", Attributes: map[string]any{"role": "admin"}},
			objects.Member{ID: "bob"},
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	err = s.Save(t.Context(), objects.ObjectInput{ObjectRef: acme, Attributes: map[string]any{"plan": "pro"}})
	if err != nil {
		t.Fatal(err)
	}

	o, err := s.Get(t.Context(), acme)
	if err != nil || o.Attributes["plan"] != "pro" || o.Attributes["name"] != "Acme" {
		t.Fatalf("got %+v, %v", o, err)
	}

	if ids := contactIDs(t, s, acme); !slices.Equal(ids, []string{"ada", "bob"}) {
		t.Fatalf("got %v", ids)
	}

	page, err := s.ListForContact(t.Context(), "ada", "company", "", 1)
	if err != nil || !page.HasMore || page.Data[0].ID != "globex" {
		t.Fatalf("got %+v, %v", page, err)
	}

	page, err = s.ListForContact(t.Context(), "ada", "company", "globex", 1)
	if err != nil || page.HasMore || page.Data[0].ID != "acme" || page.Data[0].Relationship["role"] != "admin" {
		t.Fatalf("got %+v, %v", page, err)
	}

	err = s.Save(t.Context(), company("acme", nil, objects.Member{ID: "bob"}, objects.Member{ID: "cleo"}))
	if err != nil {
		t.Fatal(err)
	}

	if err := s.Relate(t.Context(), acme, objects.Member{ID: "dan"}); err != nil {
		t.Fatal(err)
	}

	if err := s.Unrelate(t.Context(), acme, "bob"); err != nil {
		t.Fatal(err)
	}

	if ids := contactIDs(t, s, acme); !slices.Equal(ids, []string{"cleo", "dan"}) {
		t.Fatalf("got %v", ids)
	}

	for _, search := range []string{"acm", "ACME"} {
		found, err := s.List(t.Context(), "company", search, "", 50)
		if err != nil || len(found.Data) != 1 {
			t.Errorf("%s: got %+v, %v", search, found, err)
		}
	}

	types, err := s.Types(t.Context())
	if err != nil || !slices.Equal(types[0].Attributes, []string{"name", "plan"}) {
		t.Fatalf("got %+v, %v", types, err)
	}

	if status(s.DeleteType(t.Context(), "company")) != http.StatusConflict {
		t.Error("a type with objects was deleted")
	}

	if _, err := contactsSvc.Get(t.Context(), "bob"); err != nil {
		t.Error("the contact was deleted with the relationship")
	}
}

func contactIDs(t *testing.T, s *objects.Service, ref contacts.ObjectRef) []string {
	t.Helper()
	page, err := s.Contacts(t.Context(), ref, "", 50)
	if err != nil {
		t.Fatal(err)
	}

	var ids []string
	for _, c := range page.Data {
		ids = append(ids, c.ID)
	}

	return ids
}

func TestSaveDuringEvent(t *testing.T) {
	s, contactsSvc := setup(t)
	for i := range 20 {
		id := strconv.Itoa(i)
		in := company(id, nil, objects.Member{ID: id})
		var saved, tracked error
		var wg sync.WaitGroup
		wg.Go(func() { saved = s.Save(t.Context(), in) })
		wg.Go(func() {
			event := contacts.EventInput{Contact: contacts.Ref{ID: id}, Name: "created", Object: &in.ObjectRef}
			tracked = contactsSvc.Track(t.Context(), event)
		})
		wg.Wait()
		if err := errors.Join(saved, tracked); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSaveRefuses(t *testing.T) {
	s, _ := setup(t)
	for name, in := range map[string]objects.ObjectInput{
		"unknown type":  {ObjectRef: contacts.ObjectRef{Type: "planet", ID: "mars"}},
		"contact twice": company("acme", nil, objects.Member{ID: "ada"}, objects.Member{ID: "ada"}),
	} {
		if err := s.Save(t.Context(), in); status(err) != http.StatusUnprocessableEntity {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestEvents(t *testing.T) {
	s, contactsSvc := setup(t)
	acme := contacts.ObjectRef{Type: "company", ID: "acme"}
	ada := contacts.Ref{ID: "ada"}
	globex := contacts.ObjectRef{Type: "company", ID: "globex"}
	mars := contacts.ObjectRef{Type: "planet", ID: "mars"}
	err := contactsSvc.Track(t.Context(),
		contacts.EventInput{Contact: ada, Name: "invoice_paid", Object: &acme},
		contacts.EventInput{Contact: ada, Name: "login"},
		contacts.EventInput{Contact: contacts.Ref{ID: "bob"}, Name: "invoice_paid", Object: &globex},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = contactsSvc.Track(t.Context(), contacts.EventInput{Contact: ada, Name: "login", Object: &mars})
	if status(err) != http.StatusUnprocessableEntity {
		t.Errorf("got %v for an unknown type", err)
	}

	for _, contact := range []string{"", "ada"} {
		filter := contacts.EventFilter{Contact: contact, Type: "company", Object: "acme", Limit: 10}
		page, err := contactsSvc.ListEvents(t.Context(), filter)
		if err != nil || len(page.Data) != 1 || *page.Data[0].Object != acme || page.Data[0].Contact.ID != "ada" {
			t.Fatalf("got %+v, %v", page, err)
		}
	}

	if err := s.Delete(t.Context(), acme); err != nil {
		t.Fatal(err)
	}

	events, err := contactsSvc.Events(t.Context(), "ada", "invoice_paid", 10)
	if err != nil || len(events) != 1 || events[0].Object != nil {
		t.Fatalf("got %+v, %v", events, err)
	}
}
