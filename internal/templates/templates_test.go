package templates_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/templates"
)

func save(t *testing.T, s *templates.Service, name string, locales map[string]templates.Content) {
	t.Helper()
	if _, err := s.Save(t.Context(), templates.Template{Name: name, Locales: locales}); err != nil {
		t.Fatal(err)
	}
}

func TestRender(t *testing.T) {
	s := templates.NewService(dbtest.New(t), "en")
	save(t, s, "welcome", map[string]templates.Content{
		"en": {Subject: "Hi {{ name }}", HTML: "<p>{{ name }}</p>", Text: "Hi {{ name }}"},
		"fr": {Subject: "Bonjour {{ name }}", HTML: "<p>{{ name }}</p>"},
	})

	for locale, subject := range map[string]string{
		"fr-MA": "Bonjour A&B",
		"fr":    "Bonjour A&B",
		"ar":    "Hi A&B",
		"":      "Hi A&B",
	} {
		c, err := s.Render(t.Context(), "welcome", locale, map[string]any{"name": "A&B"})
		if err != nil {
			t.Fatal(err)
		}

		if c.Subject != subject || c.HTML != "<p>A&amp;B</p>" {
			t.Errorf("%q: got %+v", locale, c)
		}
	}

	if _, err := s.Render(t.Context(), "welcome", "en", nil); err == nil {
		t.Error("a missing variable should be an error")
	}
}

func TestValuesAreNotHTML(t *testing.T) {
	s := templates.NewService(dbtest.New(t), "en")
	name := `<img src=x onerror="alert('1')">{{ organization.name }}{% raw %}`
	data := map[string]any{"contact": map[string]any{
		"name": name,
		"tags": []any{name},
		"more": map[string]any{name: name},
	}}
	for _, field := range []string{
		"contact.name",
		"contact.tags",
		"contact.more",
		"contact.name | default: 'you'",
		"contact.name | newline_to_br",
		"contact.name | append: '<b>'",
		"contact.name | url_encode | url_decode",
		"contact.tags | join: ', '",
		"contact.tags | first",
		"contact.tags | json",
		"contact.name | inspect",
	} {
		c, err := s.Fill(t.Context(), templates.Content{HTML: "{{ " + field + " }}"}, data)
		if err != nil || strings.ContainsAny(c.HTML, `<>"'`) || !strings.Contains(c.HTML, "{{ organization.name }}") {
			t.Errorf("%s: got %s %v", field, c.HTML, err)
		}
	}

	for _, html := range []string{"{{ contact.name | safe }}", "{% assign a = contact.name | safe %}{{ a }}"} {
		if c, err := s.Fill(t.Context(), templates.Content{HTML: html}, data); err == nil {
			t.Errorf("%s: got %s", html, c.HTML)
		}
	}
}

func TestFillContact(t *testing.T) {
	pool := dbtest.New(t)
	s := templates.NewService(pool, "en")
	if _, err := pool.Exec(t.Context(), "UPDATE settings SET organization_name = 'Acme'"); err != nil {
		t.Fatal(err)
	}

	in := templates.Content{
		Subject: `Hi {{ contact.name | default: "you" }}`,
		HTML:    "{{ contact.plan }} {{ organization.name }}",
	}
	c, err := s.FillContact(t.Context(), in, map[string]any{"contact": map[string]any{"plan": "pro"}})
	if err != nil || c.Subject != "Hi you" || c.HTML != "pro Acme" {
		t.Fatalf("got %+v %v", c, err)
	}

	c, err = s.FillContact(t.Context(), in, map[string]any{
		"contact":      map[string]any{},
		"organization": map[string]any{"name": "Umbrella"},
	})
	if err != nil || c.HTML != " Umbrella" {
		t.Fatalf("got %+v %v", c, err)
	}

	if _, err := s.FillContact(t.Context(), in, nil); err == nil {
		t.Fatal("a missing contact should be an error")
	}
}

func TestDesign(t *testing.T) {
	s := templates.NewService(dbtest.New(t), "en")
	built := templates.Template{Name: "news", Locales: map[string]templates.Content{
		"en": {Subject: "a", HTML: "b", Design: map[string]any{"blocks": []any{}}},
	}}
	save(t, s, built.Name, built.Locales)

	got, err := s.Get(t.Context(), "news")
	if err != nil || !reflect.DeepEqual(got, built) {
		t.Fatalf("got %+v %v", got, err)
	}

	written := templates.Template{Name: "news", Locales: map[string]templates.Content{"en": {Subject: "a", HTML: "c"}}}
	if _, err := s.Save(t.Context(), written); err == nil {
		t.Fatal("the design was replaced by HTML")
	}

	if got, err := s.Get(t.Context(), "news"); err != nil || !reflect.DeepEqual(got, built) {
		t.Fatalf("got %+v %v", got, err)
	}
}

func TestDelete(t *testing.T) {
	s := templates.NewService(dbtest.New(t), "en")
	save(t, s, "welcome", map[string]templates.Content{"en": {Subject: "a", HTML: "b"}})
	if err := s.Delete(t.Context(), "welcome"); err != nil {
		t.Fatal(err)
	}

	if err := s.Delete(t.Context(), "welcome"); !errors.Is(err, templates.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestSaveRefuses(t *testing.T) {
	s := templates.NewService(nil, "en")
	for name, locales := range map[string]map[string]templates.Content{
		"locale with an underscore": {"en": {Subject: "a", HTML: "b"}, "fr_MA": {Subject: "a", HTML: "b"}},
		"no default locale":         {"fr": {Subject: "a", HTML: "b"}},
		"broken liquid":             {"en": {Subject: "a", HTML: "{% if x %}"}},
		"file include":              {"en": {Subject: "a", HTML: `{% include "go.mod" %}`}},
		"file render":               {"en": {Subject: "a", HTML: `{% render "go.mod" %}`}},
	} {
		if _, err := s.Save(t.Context(), templates.Template{Name: "x", Locales: locales}); err == nil {
			t.Errorf("%s was saved", name)
		}
	}
}
