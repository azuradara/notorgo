package consent

import (
	"cmp"
	"net/url"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/templates"
)

func (s *Service) Preferences(c db.Contact) string { return s.url + "/preferences/" + c.Token }

func (s *Service) Link(c db.Contact, topic string) string {
	return s.Preferences(c) + "?topic=" + url.QueryEscape(topic)
}

func Headers(link string) map[string]string {
	return map[string]string{
		"List-Unsubscribe":      "<" + link + ">",
		"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
	}
}

func CheckLink(c templates.Content, link string) error {
	if !strings.Contains(cmp.Or(c.HTML, c.Text), link) {
		return huma.Error422UnprocessableEntity("the email has no unsubscribe_url")
	}

	return nil
}
