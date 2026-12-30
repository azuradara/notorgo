package messages_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
)

func TestCheck(t *testing.T) {
	f := setup(t)
	english := `
		<a href="">Shop <b>now</b></a>
		<a href="/sale">Sale</a>
		<a href="https://acme.test">Acme</a>
		<a href="http://127.0.0.1:1/?id={{ contact.id }}">Admin</a>
		<a href="{{ event.url }}">Order</a>
		<a href="#top">Top</a>
		<a href="mailto:help@acme.test">Help</a>
		<img src="logo.png">
		<img src="cid:logo" alt="">`
	found, err := f.Check(t.Context(), messages.CheckInput{Locales: map[string]templates.Content{
		"en": {Subject: " ", HTML: english},
		"fr": {Subject: "Bonjour {{ contact.name }}{% raw %}{{ code{% endraw %}", HTML: `<a href="">Shop now</a>` + strings.Repeat("a", 103<<10)},
		"ar": {Subject: "{{ contact.email", HTML: "a"},
	}})
	if err != nil {
		t.Fatal(err)
	}

	got := []string{}
	for _, issue := range found.Issues {
		got = append(got, issue.Level+" "+strings.Join(issue.Locales, ",")+" "+issue.Text)
	}

	want := []string{
		"error ar A {{ or a {% is not closed",
		"error en The subject is empty",
		`error en,fr The link "Shop now" has no address`,
		`error en The link "Sale" has an address that is not complete: /sale`,
		"error en An image has an address that cannot be opened in an email: logo.png",
		`warning en The link "Acme" opens a sample address: https://acme.test`,
		"warning en Images without alternative text: 1 of 2",
		"warning fr The email is 103 KB. Gmail cuts off emails above 102 KB",
		"warning fr No recent contact has the attribute name",
		`warning en The link "Admin" has a private address`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %s", strings.Join(got, "\n"))
	}

	if len(found.Links) != 1 || found.Links[0] != (messages.Link{URL: "http://127.0.0.1:1/", State: "broken"}) {
		t.Errorf("links = %+v", found.Links)
	}
}

func TestLinkTags(t *testing.T) {
	f := setup(t)
	f.exec(t, "UPDATE settings SET utm_enabled = true, domains = '{example.test}'")

	link := `<a href="https://acme.test">a</a>`
	marketing := link + "{{ unsubscribe_url }}"
	for name, c := range map[string]struct {
		html string
		tags settings.Tags
		want string
	}{
		"marketing": {
			html: marketing,
			want: `?utm_source=newsletter&amp;utm_medium=email&amp;utm_campaign=big-sale&amp;utm_content=preview"`,
		},
		"override": {
			html: marketing,
			tags: settings.Tags{Source: "Acme", Campaign: "Sale 1"},
			want: `?utm_source=Acme&amp;utm_medium=email&amp;utm_campaign=Sale+1&amp;utm_content=preview"`,
		},
		"off": {
			html: marketing,
			tags: settings.Tags{Enabled: new(false)},
			want: `"https://acme.test"`,
		},
		"transactional": {
			html: link,
			want: `"https://acme.test"`,
		},
	} {
		in := messages.PreviewInput{Subject: "a", HTML: c.html, Campaign: "Big sale!", UTM: c.tags}
		got, err := f.Preview(t.Context(), in)
		if err != nil || !strings.Contains(got.HTML, c.want) {
			t.Errorf("%s: got %s %v", name, got.HTML, err)
		}
	}

	m, err := f.SendTest(t.Context(), messages.TestInput{
		Subject: "a",
		HTML:    "<p>Hi</p><p>" + link + "</p>",
		To:      messages.Addresses{"ada@example.test"},
	})
	if err != nil {
		t.Fatal(err)
	}

	f.work(t, m.ID, func(e delivery.Message) error {
		if !strings.Contains(e.Text, "Hi") || !strings.Contains(e.Text, "a <https://acme.test>") {
			t.Errorf("text = %q", e.Text)
		}

		return nil
	}, hasStatus(delivery.Sent))
}
