package images_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/images"
)

const png = "\x89PNG\x0D\x0A\x1A\x0A"

func service(t *testing.T) (*images.Service, *pgxpool.Pool) {
	t.Helper()
	pool := dbtest.New(t)
	s, err := images.NewService(pool, strings.Repeat("x", 32))
	if err != nil {
		t.Fatal(err)
	}

	return s, pool
}

func store(t *testing.T) (string, map[string]string) {
	t.Helper()
	stored := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			body, ok := stored["/acme"+strings.TrimPrefix(r.URL.Path, "/cdn")]
			if !ok {
				w.WriteHeader(http.StatusForbidden)
			}

			_, _ = io.WriteString(w, body)
			return
		}

		if !strings.Contains(r.Header.Get("Authorization"), "Credential=key/") {
			w.WriteHeader(http.StatusForbidden)
			return
		}

		body, _ := io.ReadAll(r.Body)
		stored[r.URL.Path] = string(body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, stored
}

func bucket(url string) images.Bucket {
	return images.Bucket{
		Name:        "acme",
		Region:      "us-east-1",
		Endpoint:    url,
		PathStyle:   true,
		AccessKeyID: "key",
		PublicURL:   url + "/cdn",
	}
}

func TestUpload(t *testing.T) {
	s, pool := service(t)
	if _, err := s.List(t.Context(), "", "", 10); err == nil {
		t.Fatal("images were listed without a bucket")
	}

	url, stored := store(t)
	withSlash := bucket(url)
	withSlash.PublicURL += "/"
	if _, err := s.SetBucket(t.Context(), images.BucketInput{Bucket: withSlash, Secret: "secret"}); err != nil {
		t.Fatal(err)
	}

	img, err := s.Upload(t.Context(), "Logo.html", strings.NewReader(png))
	if err != nil {
		t.Fatal(err)
	}

	key, ok := strings.CutPrefix(img.URL, url+"/cdn/images/")
	if !ok || !strings.HasSuffix(key, ".png") || stored["/acme/images/"+key] != png {
		t.Fatalf("got %+v %v", img, stored)
	}

	for name, content := range map[string]string{
		"html":      "<script>",
		"svg":       "<svg xmlns='http://www.w3.org/2000/svg'/>",
		"too large": png + strings.Repeat("a", images.MaxBytes),
	} {
		if _, err := s.Upload(t.Context(), "logo.png", strings.NewReader(content)); err == nil {
			t.Errorf("%s was uploaded", name)
		}
	}

	page, err := s.List(t.Context(), "logo", "", 10)
	if err != nil || len(page.Data) != 1 || page.Data[0] != img {
		t.Fatalf("got %+v %v", page, err)
	}

	for config, want := range map[string]string{
		`{"endpoint":"https://s3.acme.test","path_style":true}`:  "https://s3.acme.test/acme/images/",
		`{"endpoint":"https://s3.acme.test","path_style":false}`: "https://acme.s3.acme.test/images/",
		`{"endpoint":"","path_style":false}`:                     "https://acme.s3.eu-central-1.amazonaws.com/images/",
	} {
		if _, err := pool.Exec(t.Context(), `UPDATE settings SET bucket = $1::jsonb || '{"name":"acme","region":"eu-central-1"}'`, config); err != nil {
			t.Fatal(err)
		}

		page, err := s.List(t.Context(), "", "", 10)
		if err != nil || !strings.HasPrefix(page.Data[0].URL, want) {
			t.Errorf("%s: got %+v %v", config, page, err)
		}
	}
}

func TestSetBucket(t *testing.T) {
	s, pool := service(t)
	url, _ := store(t)
	set := func(secret string, change func(*images.Bucket)) error {
		b := bucket(url)
		change(&b)
		_, err := s.SetBucket(t.Context(), images.BucketInput{Bucket: b, Secret: secret})
		return err
	}
	unchanged := func(*images.Bucket) {}
	if err := set("", unchanged); err == nil {
		t.Error("a bucket was saved without its secret")
	}

	if err := set("lantern", unchanged); err != nil {
		t.Fatal(err)
	}

	var plain bool
	err := pool.QueryRow(t.Context(), "SELECT s::text LIKE '%lantern%' OR bucket_secret = 'lantern' FROM settings s").Scan(&plain)
	if err != nil || plain {
		t.Fatalf("the secret is readable: %v", err)
	}

	if err := set("", func(b *images.Bucket) { b.Region = "eu-central-1" }); err != nil {
		t.Errorf("the saved secret was not kept: %v", err)
	}

	other, _ := store(t)
	for name, change := range map[string]func(*images.Bucket){
		"another endpoint":  func(b *images.Bucket) { b.Endpoint = other },
		"another key":       func(b *images.Bucket) { b.AccessKeyID = "other" },
		"a private address": func(b *images.Bucket) { b.PublicURL = url + "/private" },
	} {
		if err := set("", change); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}

	if err := set("lantern", func(b *images.Bucket) { b.AccessKeyID = "other" }); err == nil {
		t.Error("a refused upload was accepted")
	}

	if b, err := s.Bucket(t.Context()); err != nil || b.Region != "eu-central-1" || b.AccessKeyID != "key" {
		t.Errorf("got %+v %v", b, err)
	}
}
