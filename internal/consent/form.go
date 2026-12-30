package consent

import (
	"net/http"
	"slices"

	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/settings"
)

const (
	pageSource     = "preferences_page"
	oneClickSource = "one_click"

	maxFormBytes = 1 << 16
)

func (s *Service) serve(w http.ResponseWriter, r *http.Request, current settings.Settings) (view, error) {
	ctx := r.Context()
	c, err := s.q.ContactByToken(ctx, r.PathValue("token"))
	if err != nil {
		return view{}, err
	}

	v, err := s.view(ctx, current, c, r.URL.Query().Get("topic"))
	if err != nil || r.Method != http.MethodPost {
		return v, err
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	changes := submitted(r, v)
	if changes == nil {
		return v, nil
	}

	if err := s.save(ctx, c, changes...); err != nil {
		return view{}, err
	}

	c, err = s.q.ContactByToken(ctx, c.Token)
	if err != nil {
		return view{}, err
	}

	v, err = s.view(ctx, current, c, "")
	v.Saved = true
	return v, err
}

func submitted(r *http.Request, v view) []Change {
	if r.PostFormValue("List-Unsubscribe") == "One-Click" {
		return unsubscribeFrom(v.Topic, oneClickSource)
	}

	switch r.PostFormValue("action") {
	case "topic":
		return unsubscribeFrom(v.Topic, pageSource)
	case "all":
		return unsubscribeFrom(nil, pageSource)
	case "save":
		return saved(r, v)
	}

	return nil
}

func unsubscribeFrom(topic *choice, source string) []Change {
	change := Change{Channel: delivery.Email, Source: source}
	if topic == nil {
		change.Unsubscribed = new(true)
	} else {
		change.Topics = map[string]bool{topic.Name: false}
	}

	return []Change{change}
}

func saved(r *http.Request, v view) []Change {
	email := chosen(r, "topic_", delivery.Email, v.Topics, v.Stopped)
	whatsapp := chosen(r, "whatsapp_", delivery.WhatsApp, v.WhatsApp, v.Stopped)
	push := chosen(r, "push_", delivery.Push, v.Push, v.Stopped)
	if whatsapp.Unsubscribed != nil || push.Unsubscribed != nil {
		email.Unsubscribed = new(false)
	}

	return []Change{email, whatsapp, push}
}

func chosen(r *http.Request, prefix, channel string, choices []choice, stopped bool) Change {
	change := Change{Channel: channel, Source: pageSource, Topics: map[string]bool{}}
	checked := func(c choice) bool { return r.PostFormValue(prefix+c.Name) != "" }
	if !stopped && !slices.ContainsFunc(choices, func(c choice) bool { return checked(c) != c.On }) {
		return change
	}

	for _, c := range choices {
		on := checked(c)
		if on {
			change.Unsubscribed = new(false)
		}

		if on != c.stored {
			change.Topics[c.Name] = on
		}
	}

	return change
}
