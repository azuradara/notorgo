package consent

import (
	"cmp"
	"embed"
	"encoding/json"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"net/mail"
	"net/url"

	"github.com/jackc/pgx/v5"

	"github.com/azuradara/notorgo/internal/settings"
	"github.com/azuradara/notorgo/internal/templates"
)

//go:embed page.html texts.json
var files embed.FS

type text struct {
	Lang    string
	Dir     string
	Title   string
	Topic   string
	All     string
	Save    string
	Saved   string
	Missing string
	Push    string
}

type page struct {
	service *Service
	html    *template.Template
	texts   map[string]text
}

func (s *Service) Page() (http.Handler, error) {
	html, err := template.ParseFS(files, "page.html")
	if err != nil {
		return nil, err
	}

	raw, err := files.ReadFile("texts.json")
	if err != nil {
		return nil, err
	}

	var texts map[string]text
	if err := json.Unmarshal(raw, &texts); err != nil {
		return nil, err
	}

	return &page{service: s, html: html, texts: texts}, nil
}

func (p *page) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	current, err := p.service.settings.Get(r.Context())
	if err != nil {
		fail(w, err)
		return
	}

	status := http.StatusOK
	v, err := p.service.serve(w, r, current)
	if errors.Is(err, pgx.ErrNoRows) {
		v = view{Missing: true}
		status = http.StatusNotFound
	} else if err != nil {
		fail(w, err)
		return
	}

	v.Sender = senderName(current)
	v.Brand = current.Brand
	v.Ink = current.Brand.Ink()
	v.Text = templates.Pick(p.texts, v.Text.Lang, "en")

	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", contentPolicy(current.Brand))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("X-Robots-Tag", "noindex")
	h.Set("Cache-Control", "no-store, no-transform")
	w.WriteHeader(status)
	if err := p.html.Execute(w, v); err != nil {
		slog.Error("preferences page failed", "err", err)
	}
}

func fail(w http.ResponseWriter, err error) {
	slog.Error("preferences page failed", "err", err)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

func senderName(current settings.Settings) string {
	sender := cmp.Or(current.Organization.Name, current.Marketing.From)
	address, err := mail.ParseAddress(sender)
	if err == nil && address.Name != "" {
		return address.Name
	}

	return sender
}

func contentPolicy(brand settings.Brand) string {
	return "default-src 'none'; img-src " + origin(brand.LogoURL) + " " + origin(brand.DarkLogoURL) +
		"; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"
}

func origin(address string) string {
	u, err := url.Parse(address)
	if err != nil || u.Host == "" {
		return ""
	}

	return u.Scheme + "://" + u.Host
}
