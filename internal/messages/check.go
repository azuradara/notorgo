package messages

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/templates"
)

const (
	failure = "error"
	warning = "warning"
)

type Issue struct {
	Level   string   `json:"level" enum:"error,warning" doc:"A message with an error cannot be sent by a broadcast or a journey"`
	Text    string   `json:"text" example:"This link is broken"`
	Link    string   `json:"link,omitempty" doc:"The address of the link or the image" example:"https://example.com/old"`
	Locales []string `json:"locales,omitempty" doc:"The languages of the template with this problem" example:"[\"fr\"]"`
	Step    string   `json:"step,omitempty" doc:"The step of the journey"`
}

type Link struct {
	URL    string `json:"url" example:"https://example.com/orders"`
	State  string `json:"state" enum:"working,broken,unknown" doc:"'unknown' when the check was refused by the site or there was no time for it"`
	Status int    `json:"status,omitempty" doc:"The HTTP status after redirects" example:"200"`
}

type Findings struct {
	Issues []Issue `json:"issues"`
	Links  []Link  `json:"links" doc:"The links that were opened. A link with Liquid in the query is opened without the query. A link with Liquid before the query is left out"`
}

type CheckInput struct {
	Template string                       `json:"template,omitempty" doc:"Name of a saved template. Leave it empty to use 'locales'" example:"order_shipped"`
	Locales  map[string]templates.Content `json:"locales,omitempty"`
}

type Use struct {
	Channel  string
	Template string
	Text     string
	Topic    string
	Step     string
	Data     map[string]any
	Event    string
	Object   string
}

func (s *Service) Check(ctx context.Context, in CheckInput) (Findings, error) {
	t := templates.Template{Name: in.Template, Locales: in.Locales}
	if in.Template != "" {
		var err error
		if t, err = s.templates.Get(ctx, in.Template); err != nil {
			return Findings{}, err
		}
	}

	found, err := s.newInspection(ctx)
	if err != nil {
		return Findings{}, err
	}

	s.inspectTemplate(t, Use{}, found)
	return found.findings(ctx), nil
}

func (s *Service) Review(ctx context.Context, uses []Use) (Findings, error) {
	found, err := s.newInspection(ctx)
	if err != nil {
		return Findings{}, err
	}

	var untested []string
	for _, use := range uses {
		err := s.reviewUse(ctx, use, found)
		if refused, ok := errors.AsType[huma.StatusError](err); ok {
			found.add(Issue{Level: failure, Text: refused.Error(), Step: use.Step})
			continue
		}

		if err != nil {
			return Findings{}, err
		}

		if !s.channels[use.Channel].hasTests {
			continue
		}

		tested, err := s.q.TemplateTested(ctx, db.TemplateTestedParams{Channel: use.Channel, Name: use.Template})
		if err != nil {
			return Findings{}, err
		}

		if !tested && !slices.Contains(untested, use.Template) {
			untested = append(untested, use.Template)
		}
	}

	findings := found.findings(ctx)
	if len(untested) > 0 {
		findings.Issues = append(findings.Issues, Issue{
			Level: warning,
			Text:  "No test was sent since the last change of " + strings.Join(untested, ", "),
		})
	}

	return findings, nil
}

func (s *Service) CheckUse(ctx context.Context, use Use) error {
	found := &inspection{}
	if err := s.reviewUse(ctx, use, found); err != nil {
		return err
	}

	for _, issue := range found.issues {
		if issue.Level == failure {
			return invalid(use.Template + " (" + strings.Join(issue.Locales, ", ") + "): " + issue.Text)
		}
	}

	return nil
}

func (s *Service) CheckTemplate(ctx context.Context, name, topic string) error {
	t, err := s.emailTemplate(ctx, name)
	if err != nil {
		return err
	}

	for locale, c := range t.Locales {
		if problem := unsubscribeProblem(c, topic); problem != "" {
			return invalid(name + " (" + locale + "): " + problem)
		}
	}

	return nil
}

func (s *Service) reviewUse(ctx context.Context, use Use, found *inspection) error {
	if err := s.channels[use.Channel].review(ctx, use, found); err != nil {
		return err
	}

	if use.Topic == "" {
		return nil
	}

	return s.consent.CheckTopic(ctx, use.Topic)
}
