package templates

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/osteele/liquid"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/locale"
)

var (
	ErrNotFound = huma.Error404NotFound("template not found")
	errBuilt    = huma.Error409Conflict("the template is made in the drag and drop builder, so save this one under another name")
)

type Content struct {
	Subject string `json:"subject" minLength:"1" maxLength:"998" doc:"Liquid" example:"Order {{ order_id }} is on its way"`
	HTML    string `json:"html" doc:"Liquid. HTML in a value is shown as text" example:"<p>Hi {{ name }}, your order is on its way.</p>"`
	Text    string `json:"text,omitempty" doc:"Liquid"`
	Design  any    `json:"design,omitempty" doc:"The design from the drag and drop builder of the dashboard. 'html' is made from it"`
}

type Template struct {
	Name    string             `json:"name" maxLength:"100" pattern:"^[a-z0-9_]+$" example:"order_shipped"`
	Locales map[string]Content `json:"locales" minProperties:"1"`
}

type Summary struct {
	Name      string    `json:"name" example:"order_shipped"`
	Locales   []string  `json:"locales" example:"[\"en\",\"fr\"]"`
	Built     bool      `json:"built" doc:"Made in the drag and drop builder"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Service struct {
	pool          *pgxpool.Pool
	q             *db.Queries
	defaultLocale string
	html          *liquid.Engine
	text          *liquid.Engine
}

func NewService(pool *pgxpool.Pool, defaultLocale string) *Service {
	return &Service{
		pool:          pool,
		q:             db.New(pool),
		defaultLocale: defaultLocale,
		html:          newHTMLEngine(),
		text:          newEngine(),
	}
}

func (s *Service) Save(ctx context.Context, t Template) (Template, error) {
	if err := locale.CheckAll(t.Locales, s.defaultLocale); err != nil {
		return t, err
	}

	for tag, c := range t.Locales {
		if err := s.Parse(c); err != nil {
			return t, huma.Error422UnprocessableEntity(tag + " " + err.Error())
		}
	}

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return replaceLocales(ctx, s.q.WithTx(tx), t)
	})
	return t, err
}

func replaceLocales(ctx context.Context, q *db.Queries, t Template) error {
	saved, err := q.SaveTemplate(ctx, t.Name)
	if err != nil {
		return err
	}

	hadDesign, err := q.DeleteTemplateLocales(ctx, saved.ID)
	if err != nil {
		return err
	}

	if slices.Contains(hadDesign, true) && !t.hasDesign() {
		return errBuilt
	}

	for tag, c := range t.Locales {
		params := db.CreateTemplateLocaleParams{
			TemplateID: saved.ID,
			Locale:     tag,
			Subject:    c.Subject,
			Html:       c.HTML,
			Text:       c.Text,
		}
		if c.Design != nil {
			if params.Design, err = json.Marshal(c.Design); err != nil {
				return err
			}
		}

		if err := q.CreateTemplateLocale(ctx, params); err != nil {
			return err
		}
	}

	return nil
}

func (t Template) hasDesign() bool {
	for _, c := range t.Locales {
		if c.Design != nil {
			return true
		}
	}

	return false
}

func (s *Service) Get(ctx context.Context, name string) (Template, error) {
	rows, err := s.q.TemplateLocales(ctx, name)
	if err != nil {
		return Template{}, err
	}

	if len(rows) == 0 {
		return Template{}, ErrNotFound
	}

	out := Template{Name: name, Locales: map[string]Content{}}
	for _, r := range rows {
		c := Content{Subject: r.Subject, HTML: r.Html, Text: r.Text}
		if r.Design != nil {
			if err := json.Unmarshal(r.Design, &c.Design); err != nil {
				return Template{}, err
			}
		}

		out.Locales[r.Locale] = c
	}

	return out, nil
}

func (s *Service) Delete(ctx context.Context, name string) error {
	used, err := s.q.TemplateInUse(ctx, db.TemplateInUseParams{Channel: delivery.Email, Name: name})
	if err != nil {
		return err
	}

	if used {
		return huma.Error409Conflict("the template is used in a journey")
	}

	n, err := s.q.DeleteTemplate(ctx, name)
	return db.Found(n, err, ErrNotFound)
}

func (s *Service) List(ctx context.Context) ([]Summary, error) {
	rows, err := s.q.ListTemplates(ctx)
	return db.Map(rows, err, func(r db.ListTemplatesRow) Summary {
		return Summary{Name: r.Name, Locales: r.Locales, Built: r.Built, UpdatedAt: r.UpdatedAt}
	})
}
