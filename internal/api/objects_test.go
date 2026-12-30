package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/objects"
)

func TestObjects(t *testing.T) {
	pool := dbtest.New(t)
	contactsSvc := contacts.NewService(pool, dbtest.Jobs(t, pool))
	svc := api.Services{
		Auth:     auth.NewService(pool),
		Contacts: contactsSvc,
		Objects:  objects.NewService(pool, contactsSvc),
	}
	key, err := svc.Auth.Create(t.Context(), "app", []string{auth.Read, auth.Write})
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	api.Register(mux, "test", svc, false)
	acme := `{"attributes":{"plan":"pro"},"contacts":[{"id":"ada","attributes":{"role":"admin"}}]}`
	for _, c := range []struct {
		method, path, body string
		status             int
		want               string
	}{
		{"PUT", "/v1/object-types/company", `{"label":"Companies"}`, 200, `"Companies"`},
		{"PUT", "/v1/object-types/company", `{"label":"Companies","icon":"building-2"}`, 200, `"building-2"`},
		{"PUT", "/v1/object-types/company", `{"label":"Firms"}`, 200, `"building-2"`},
		{"PUT", "/v1/object-types/company", `{"label":"Firms","icon":"skull"}`, 422, "icon"},
		{"PUT", "/v1/object-types/contact", `{"label":"People"}`, 422, "reserved"},
		{"PUT", "/v1/objects/company/acme", acme, 200, `"plan":"pro"`},
		{"PUT", "/v1/objects/company/acme/contacts/bob", `{}`, 204, ""},
		{"GET", "/v1/objects/company/acme/contacts", "", 200, `"id":"bob"`},
		{"DELETE", "/v1/objects/company/acme/contacts/bob", "", 204, ""},
		{"GET", "/v1/contacts/ada/objects/company", "", 200, `"role":"admin"`},
		{"DELETE", "/v1/object-types/company", "", 409, "still has objects"},
		{"DELETE", "/v1/objects/company/acme", "", 204, ""},
		{"DELETE", "/v1/object-types/company", "", 204, ""},
	} {
		r := httptest.NewRequestWithContext(t.Context(), c.method, c.path, strings.NewReader(c.body))
		r.Header.Set("Authorization", "Bearer "+key)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != c.status || !strings.Contains(w.Body.String(), c.want) {
			t.Errorf("%s %s: got %d %s", c.method, c.path, w.Code, w.Body)
		}
	}
}
