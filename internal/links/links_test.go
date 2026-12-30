package links

import (
	"net/http"
	"net/http/httptest"
	"syscall"
	"testing"
)

func TestTag(t *testing.T) {
	params := []Param{{"utm_source", "news"}, {"utm_campaign", "black-friday"}}
	for _, c := range []struct{ name, source, want string }{
		{
			"without a query",
			`<a href="https://acme.test">x</a>`,
			`<a href="https://acme.test?utm_source=news&amp;utm_campaign=black-friday">x</a>`,
		},
		{
			"with a query and a fragment",
			`<A class=b HREF='https://acme.test/?a=1&amp;b=é#top'>x</A>`,
			`<A class=b HREF="https://acme.test/?a=1&amp;b=é&amp;utm_source=news&amp;utm_campaign=black-friday#top">x</A>`,
		},
		{
			"with its own tag",
			`<a href="https://acme.test/?utm_source=own">x</a>`,
			`<a href="https://acme.test/?utm_source=own&amp;utm_campaign=black-friday">x</a>`,
		},
		{
			"data-no-utm",
			`<a data-no-utm href="https://acme.test">x</a>`,
			`<a data-no-utm href="https://acme.test">x</a>`,
		},
		{
			"skipped address",
			`<a href="https://go.acme.test/preferences/t?topic=news">x</a>`,
			`<a href="https://go.acme.test/preferences/t?topic=news">x</a>`,
		},
		{
			"href in another attribute",
			`<a title="use href=x" data-href="y" href = https://acme.test>x</a>`,
			`<a title="use href=x" data-href="y" href = "https://acme.test?utm_source=news&amp;utm_campaign=black-friday">x</a>`,
		},
		{
			"without a web address",
			`<a href="mailto:hi@acme.test">x</a><a href="#top">y</a><a name="z"></a>`,
			`<a href="mailto:hi@acme.test">x</a><a href="#top">y</a><a name="z"></a>`,
		},
		{
			"inside a comment",
			`<!--[if mso]><a href="https://acme.test"><![endif]--><p>1 < 2 &amp; 3</p>`,
			`<!--[if mso]><a href="https://acme.test"><![endif]--><p>1 < 2 &amp; 3</p>`,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := Tag(c.source, params, "https://go.acme.test/preferences/t"); got != c.want {
				t.Errorf("Tag(%s) = %s", c.source, got)
			}
		})
	}
}

func TestUntag(t *testing.T) {
	for link, want := range map[string]string{
		"https://acme.test/?utm_source=a&utm_medium=b":    "https://acme.test/",
		"https://acme.test/?a=1&utm_source=a&b=é#utm_top": "https://acme.test/?a=1&b=é#utm_top",
	} {
		if got := Untag(link); got != want {
			t.Errorf("Untag(%s) = %s", link, got)
		}
	}
}

func TestVisit(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path == "/moved" {
			http.Redirect(w, r, "/gone", http.StatusFound)
			return
		}

		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	if got := Visit(t.Context(), []string{server.URL})[server.URL]; !got.Private || calls != 0 {
		t.Fatalf("a private address was opened: %+v", got)
	}

	before := client
	client = server.Client()
	defer func() { client = before }()

	moved := server.URL + "/moved"
	if got := Visit(t.Context(), []string{moved})[moved]; got.Status != http.StatusNotFound {
		t.Fatalf("status = %+v", got)
	}
}

func TestRefusePrivate(t *testing.T) {
	for address, refused := range map[string]bool{
		"127.0.0.1:80":         true,
		"10.0.0.1:80":          true,
		"100.96.0.1:80":        true,
		"169.254.169.254:80":   true,
		"[::1]:80":             true,
		"[::ffff:10.0.0.1]:80": true,
		"1.1.1.1:443":          false,
	} {
		if err := refusePrivate("tcp", address, syscall.RawConn(nil)); (err != nil) != refused {
			t.Errorf("refusePrivate(%s) = %v", address, err)
		}
	}
}
