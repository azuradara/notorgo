package api_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/auth"
)

func TestReference(t *testing.T) {
	spec := api.Register(http.NewServeMux(), "test", api.Services{}, false).OpenAPI()
	for path, item := range spec.Paths {
		for _, o := range []*huma.Operation{item.Get, item.Post, item.Put, item.Patch, item.Delete} {
			if o == nil {
				continue
			}

			inSection := func(tag *huma.Tag) bool { return tag.Name == o.Tags[0] }
			if len(o.Tags) != 1 || !slices.ContainsFunc(spec.Tags, inSection) {
				t.Errorf("%s %s has no section", o.Method, path)
			}

			if len(o.Security) == 0 || slices.Contains(o.Security[0]["key"], auth.Admin) {
				t.Errorf("%s %s cannot be used with an API key", o.Method, path)
			}
		}
	}
}
