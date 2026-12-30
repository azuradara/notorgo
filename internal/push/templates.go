package push

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/locale"
	"github.com/azuradara/notorgo/internal/templates"
)

var errNoTemplate = huma.Error404NotFound("push template not found")

type PushContent struct {
	Title string            `json:"title" minLength:"1" maxLength:"500" doc:"Liquid" example:"Order {{ order_id }} is on its way"`
	Body  string            `json:"body" required:"false" maxLength:"2000" doc:"Liquid" example:"Hi {{ name }}, it arrives tomorrow."`
	Image string            `json:"image,omitempty" maxLength:"2048" pattern:"^(https://.*|.*\\{.*)?$" patternDescription:"address that starts with https://" doc:"Liquid. Android shows images up to 1 MB, and on iOS your app needs a notification service extension"`
	Link  string            `json:"link,omitempty" maxLength:"2048" doc:"Liquid. Your app gets it as 'link' in the data of the notification" example:"https://acme.example.com/orders/{{ order_id }}"`
	Data  map[string]string `json:"data,omitempty" maxProperties:"50" doc:"More data for the code of your app. Liquid can be used in a value, and an empty one is left out" example:"{\"screen\":\"order\"}"`
}

func (c PushContent) Texts() []string {
	return append([]string{c.Title, c.Body, c.Image, c.Link}, slices.Collect(maps.Values(c.Data))...)
}

func (c PushContent) Pack() (delivery.Content, error) {
	payload, err := json.Marshal(c)
	return delivery.Content{
		Subject: c.Title,
		Text:    strings.TrimSpace(c.Body + "\n\n" + c.Link),
		Payload: payload,
	}, err
}

type PushTemplate struct {
	Name      string                 `json:"name" example:"order_shipped"`
	Locales   map[string]PushContent `json:"locales"`
	UpdatedAt time.Time              `json:"updated_at"`
}

type PushTemplateInput struct {
	Name    string                 `json:"name" minLength:"1" maxLength:"100" pattern:"^[a-z0-9_]+$" example:"order_shipped"`
	Locales map[string]PushContent `json:"locales" minProperties:"1"`
}

func (s *Service) Templates(ctx context.Context) ([]PushTemplate, error) {
	rows, err := s.q.PushTemplates(ctx)
	return db.Try(rows, err, templateView)
}

func (s *Service) Template(ctx context.Context, name string) (PushTemplate, error) {
	row, err := s.q.PushTemplate(ctx, name)
	if err != nil {
		return PushTemplate{}, db.NoRows(err, errNoTemplate)
	}

	return templateView(row)
}

func (s *Service) SaveTemplate(ctx context.Context, input PushTemplateInput) (PushTemplate, error) {
	if err := locale.CheckAll(input.Locales, s.templates.DefaultLocale()); err != nil {
		return PushTemplate{}, err
	}

	for tag, content := range input.Locales {
		if err := s.parseContent(tag, content); err != nil {
			return PushTemplate{}, err
		}
	}

	locales, err := json.Marshal(input.Locales)
	if err != nil {
		return PushTemplate{}, err
	}

	row, err := s.q.SavePushTemplate(ctx, db.SavePushTemplateParams{Name: input.Name, Locales: locales})
	if err != nil {
		return PushTemplate{}, err
	}

	return templateView(row)
}

func (s *Service) parseContent(tag string, content PushContent) error {
	if err := s.parseData(content.Data); err != nil {
		return err
	}

	for _, text := range content.Texts() {
		if err := s.templates.Parse(templates.Content{Text: text}); err != nil {
			return huma.Error422UnprocessableEntity(tag + " " + err.Error())
		}
	}

	return nil
}

func (s *Service) DeleteTemplate(ctx context.Context, name string) error {
	used, err := s.q.TemplateInUse(ctx, db.TemplateInUseParams{Channel: delivery.Push, Name: name})
	if err != nil {
		return err
	}

	if used {
		return huma.Error409Conflict("the template is used in a journey")
	}

	n, err := s.q.DeletePushTemplate(ctx, name)
	return db.Found(n, err, errNoTemplate)
}

func (s *Service) Pick(t PushTemplate, locale string) PushContent {
	return templates.Pick(t.Locales, locale, s.templates.DefaultLocale())
}

func (s *Service) Fill(ctx context.Context, c PushContent, data map[string]any, contact bool) (PushContent, error) {
	c.Data = maps.Clone(c.Data)
	if err := s.templates.FillTexts(ctx, data, contact, &c.Title, &c.Body, &c.Image, &c.Link); err != nil {
		return c, err
	}

	for key, value := range c.Data {
		if err := s.templates.FillTexts(ctx, data, contact, &value); err != nil {
			return c, err
		}

		c.Data[key] = value
	}

	return c, nil
}

func (s *Service) CheckTemplate(ctx context.Context, marketing bool, name string) (PushTemplate, error) {
	if _, err := s.app(ctx, marketing); err != nil {
		return PushTemplate{}, err
	}

	row, err := s.q.PushTemplate(ctx, name)
	if err != nil {
		return PushTemplate{}, db.NoRows(err, huma.Error422UnprocessableEntity("unknown push template "+name))
	}

	return templateView(row)
}

func templateView(row db.PushTemplate) (PushTemplate, error) {
	t := PushTemplate{Name: row.Name, UpdatedAt: row.UpdatedAt}
	err := json.Unmarshal(row.Locales, &t.Locales)
	return t, err
}
