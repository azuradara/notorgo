package templates

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/osteele/liquid"
	"github.com/osteele/liquid/render"
)

var fieldAccess = regexp.MustCompile(`\b(\w+)\.([\w-]+)`)

type Record map[string]any

type field struct {
	source *string
	engine *liquid.Engine
}

func newEngine() *liquid.Engine {
	engine := liquid.NewEngine()
	engine.StrictVariables()
	engine.UnregisterTag("include")
	engine.UnregisterTag("render")
	return engine
}

func newHTMLEngine() *liquid.Engine {
	engine := newEngine()
	engine.SetAutoEscapeReplacer(render.HtmlEscaper)
	engine.RegisterFilter("safe", func(any) (any, error) {
		return nil, errors.New(`undefined filter "safe"`)
	})
	return engine
}

func (s *Service) Parse(c Content) error {
	for _, part := range []struct {
		name   string
		source string
		engine *liquid.Engine
	}{
		{"subject", c.Subject, s.text},
		{"html", c.HTML, s.html},
		{"text", c.Text, s.text},
	} {
		if _, err := part.engine.ParseString(part.source); err != nil {
			return fmt.Errorf("%s: %w", part.name, err)
		}
	}

	return nil
}

func (s *Service) Render(ctx context.Context, name, locale string, data map[string]any) (Content, error) {
	t, err := s.Get(ctx, name)
	if err != nil {
		return Content{}, err
	}

	return s.Fill(ctx, s.Pick(t, locale), data)
}

func (s *Service) RenderContact(ctx context.Context, name, locale string, data map[string]any) (Content, error) {
	t, err := s.Get(ctx, name)
	if err != nil {
		return Content{}, err
	}

	return s.FillContact(ctx, s.Pick(t, locale), data)
}

func (s *Service) FillContact(ctx context.Context, c Content, data map[string]any) (Content, error) {
	addMissingFields(c.Subject+c.HTML+c.Text, data)
	return s.Fill(ctx, c, data)
}

func (s *Service) Fill(ctx context.Context, c Content, data map[string]any) (Content, error) {
	c.Design = nil
	err := s.fill(ctx, data, []field{
		{&c.Subject, s.text},
		{&c.HTML, s.html},
		{&c.Text, s.text},
	})
	return c, err
}

func (s *Service) FillTexts(ctx context.Context, data map[string]any, contact bool, texts ...*string) error {
	fields := make([]field, len(texts))
	for i, text := range texts {
		fields[i] = field{text, s.text}
		if contact {
			addMissingFields(*text, data)
		}
	}

	return s.fill(ctx, data, fields)
}

func addMissingFields(source string, data map[string]any) {
	for _, match := range fieldAccess.FindAllStringSubmatch(source, -1) {
		owner, name := match[1], match[2]
		var fields map[string]any
		if owner == "contact" {
			fields, _ = data[owner].(map[string]any)
		} else if record, ok := data[owner].(Record); ok {
			fields = record
		}

		if fields == nil {
			continue
		}

		if _, known := fields[name]; !known {
			fields[name] = nil
		}
	}
}

func (s *Service) fill(ctx context.Context, data map[string]any, fields []field) error {
	settings, err := s.q.Settings(ctx)
	if err != nil {
		return err
	}

	variables := map[string]any{
		"organization": map[string]any{
			"name":    settings.OrganizationName,
			"address": settings.OrganizationAddress,
		},
	}
	maps.Copy(variables, data)
	for _, f := range fields {
		filled, err := f.engine.ParseAndRenderString(*f.source, variables)
		if err != nil {
			return huma.Error422UnprocessableEntity(err.Error())
		}

		*f.source = filled
	}

	return nil
}

func (s *Service) DefaultLocale() string { return s.defaultLocale }

func (s *Service) Pick(t Template, locale string) Content {
	return Pick(t.Locales, locale, s.defaultLocale)
}

func (s *Service) Locales(locale string) []string {
	return append(withBase(locale), s.defaultLocale)
}

func Pick[T any](locales map[string]T, locale, fallback string) T {
	for _, tag := range withBase(locale) {
		if picked, ok := locales[tag]; ok {
			return picked
		}
	}

	return locales[fallback]
}

func withBase(locale string) []string {
	base, _, _ := strings.Cut(locale, "-")
	return []string{locale, base}
}
