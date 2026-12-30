package whatsapp

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
)

const (
	LinkPath = "/l/"

	trackedSuffix = LinkPath + "{{1}}"
)

var (
	buttonURL    = regexp.MustCompile(`^https?://[^/?#{}\s]+([/?#][^{}\s]*(\{\{\s*1\s*\}\})?)?$`)
	textURL      = regexp.MustCompile(`https?://[^\s<>"]*[^\s<>".,!?;:)\]'؟،]`)
	previewAgent = regexp.MustCompile(`(?i)whatsapp/|facebookexternalhit|facebookcatalog|meta-external`)
)

type destination struct {
	URL     string `json:"url"`
	Example string `json:"example,omitempty"`
}

func destinations(row db.WhatsappTemplate, buttons []button) ([]destination, error) {
	var saved []destination
	if err := json.Unmarshal(row.Links, &saved); err != nil {
		return nil, err
	}

	targets := make([]destination, len(buttons))
	for i, b := range buttons {
		if i < len(saved) && strings.HasSuffix(b.URL, trackedSuffix) {
			targets[i] = saved[i]
		}
	}

	return targets, nil
}

func (s *Service) trackButtons(ctx context.Context, content WhatsAppContent) (WhatsAppContent, []destination, error) {
	targets := make([]destination, len(content.Buttons))
	tracked := content
	tracked.Buttons = slices.Clone(content.Buttons)
	tracked.Examples = map[string]string{}
	maps.Copy(tracked.Examples, content.Examples)
	for i, b := range content.Buttons {
		if b.Type != "url" {
			continue
		}

		name := buttonName(i)
		example := content.Examples[name]
		code := newCode()
		if err := s.q.CreateLink(ctx, db.CreateLinkParams{
			Code: code,
			Url:  placeholder.ReplaceAllLiteralString(b.URL, example),
		}); err != nil {
			return WhatsAppContent{}, nil, err
		}

		targets[i] = destination{URL: b.URL, Example: example}
		tracked.Buttons[i].URL = s.publicURL + trackedSuffix
		tracked.Examples[name] = code
	}

	return tracked, targets, nil
}

func (s *Service) trackText(text string, track func(url string) string) string {
	return textURL.ReplaceAllStringFunc(text, func(url string) string {
		if strings.HasPrefix(url, s.publicURL+"/") {
			return url
		}

		return s.publicURL + LinkPath + track(url)
	})
}

func newCode() string { return strings.ToLower(rand.Text()[:12]) }

type Redirect struct {
	Service *Service
	Queue   func(ctx context.Context, events []delivery.Event) error
}

func (h *Redirect) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	link, err := h.Service.q.Link(r.Context(), r.PathValue("code"))
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}

	if err != nil {
		slog.Error("a link was not read", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if link.MessageID != nil {
		if err := h.recordClick(r, *link.MessageID, link.Url); err != nil {
			slog.Error("a click was not recorded", "err", err)
		}
	}

	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, link.Url, http.StatusFound)
}

func (h *Redirect) recordClick(r *http.Request, messageID, url string) error {
	address, _, _ := strings.Cut(url, "#")
	address, _, _ = strings.Cut(address, "?")
	return h.Queue(r.Context(), []delivery.Event{{
		MessageID:  messageID,
		Type:       delivery.Clicked,
		Detail:     address,
		Bot:        r.Method != http.MethodGet || previewAgent.MatchString(r.UserAgent()),
		OccurredAt: time.Now(),
	}})
}
