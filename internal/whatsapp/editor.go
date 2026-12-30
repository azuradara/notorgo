package whatsapp

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
)

type WhatsAppTemplateInput struct {
	Name      string `json:"name" minLength:"1" maxLength:"512" pattern:"^[a-z0-9_]+$" example:"order_shipped"`
	Language  string `json:"language" pattern:"^[a-z]{2,3}(_[A-Z]{2})?$" doc:"A language code of Meta" example:"en_US"`
	Marketing bool   `json:"marketing" doc:"Creates a marketing template in the account of the marketing number. The others are utility templates in the account of the transactional number"`
	WhatsAppContent
}

func (s *Service) SaveTemplate(ctx context.Context, input WhatsAppTemplateInput) (WhatsAppTemplate, error) {
	number, g, err := s.connect(ctx, input.Marketing)
	if err != nil {
		return WhatsAppTemplate{}, err
	}

	translations, err := s.q.WhatsAppTemplate(ctx, db.WhatsAppTemplateParams{AccountID: number.AccountID, Name: input.Name})
	if err != nil {
		return WhatsAppTemplate{}, err
	}

	replaced, err := s.templatesToReplace(ctx, number.AccountID, input)
	if err != nil {
		return WhatsAppTemplate{}, err
	}

	current, currentFormat, err := currentTemplate(translations, input.Language)
	if err != nil {
		return WhatsAppTemplate{}, unprocessable(err)
	}

	fields, err := changedFields(current, currentFormat, input)
	if err != nil {
		return WhatsAppTemplate{}, unprocessable(err)
	}

	saved := slices.Concat([]db.WhatsappTemplate{current}, replaced, translations)
	components, targets, err := s.prepareComponents(ctx, g, number, input.WhatsAppContent, saved)
	if err != nil {
		return WhatsAppTemplate{}, err
	}

	fields["components"] = components
	id := current.ID
	if id == "" {
		id, err = g.createTemplate(ctx, number.AccountID, fields)
	} else {
		err = g.editTemplate(ctx, id, fields)
	}

	if err != nil {
		return WhatsAppTemplate{}, unprocessable(err)
	}

	row, err := s.copyTemplate(ctx, g, number.AccountID, id, targets)
	if err != nil {
		return WhatsAppTemplate{}, err
	}

	for _, t := range replaced {
		if err := s.removeTemplate(ctx, t); err != nil {
			return WhatsAppTemplate{}, err
		}
	}

	return templateView(row), nil
}

func (s *Service) templatesToReplace(ctx context.Context, account string, input WhatsAppTemplateInput) ([]db.WhatsappTemplate, error) {
	rows, err := s.q.UsableWhatsAppTemplates(ctx)
	if err != nil {
		return nil, err
	}

	rows = slices.DeleteFunc(rows, func(t db.WhatsappTemplate) bool {
		return t.AccountID == account || t.Name != input.Name || t.Language != input.Language
	})
	if len(rows) > 0 && rows[0].Status != statusRejected {
		return nil, huma.Error409Conflict("the template already exists in the category " + strings.ToLower(rows[0].Category))
	}

	return rows, nil
}

func currentTemplate(translations []db.WhatsappTemplate, language string) (row db.WhatsappTemplate, format string, err error) {
	i := slices.IndexFunc(translations, func(t db.WhatsappTemplate) bool { return t.Language == language })
	if i < 0 {
		return db.WhatsappTemplate{}, "", nil
	}

	content, err := parseContent(translations[i])
	if err != nil {
		return db.WhatsappTemplate{}, "", err
	}

	format, _ = content.parameterFormat()
	return translations[i], format, nil
}

func changedFields(current db.WhatsappTemplate, currentFormat string, input WhatsAppTemplateInput) (map[string]any, error) {
	format, err := input.parameterFormat()
	if err != nil {
		return nil, err
	}

	fields := map[string]any{}
	if current.ID == "" {
		fields["name"] = input.Name
		fields["language"] = input.Language
	}

	category := categoryFor(input.Marketing)
	if current.ID == "" || current.Category != category {
		fields["category"] = category
	}

	if current.ID == "" || currentFormat != format {
		fields["parameter_format"] = format
	}

	return fields, nil
}

func (s *Service) prepareComponents(
	ctx context.Context,
	g graph,
	number db.WhatsappNumber,
	content WhatsAppContent,
	saved []db.WhatsappTemplate,
) ([]component, []destination, error) {
	if _, err := content.components(); err != nil {
		return nil, nil, unprocessable(err)
	}

	tracked, targets, err := s.trackButtons(ctx, content)
	if err != nil {
		return nil, nil, err
	}

	components, err := tracked.components()
	if err != nil {
		return nil, nil, unprocessable(err)
	}

	if content.Header != nil && content.Header.Type != "text" {
		handle, err := headerHandle(ctx, g, number, *content.Header, saved)
		if err != nil {
			return nil, nil, err
		}

		components[0].Example = examples{Handle: []string{handle}}.raw()
	}

	return components, targets, nil
}

func (s *Service) copyTemplate(ctx context.Context, g graph, account, id string, targets []destination) (db.WhatsappTemplate, error) {
	remote, err := g.template(ctx, id)
	if err != nil {
		return db.WhatsappTemplate{}, unprocessable(err)
	}

	if err := s.q.CreateWhatsAppTemplate(ctx, remote.params(account)); err != nil {
		return db.WhatsappTemplate{}, err
	}

	links, err := json.Marshal(targets)
	if err != nil {
		return db.WhatsappTemplate{}, err
	}

	return s.q.SaveWhatsAppLinks(ctx, db.SaveWhatsAppLinksParams{
		AccountID: account,
		Name:      remote.Name,
		Language:  remote.Language,
		Links:     links,
	})
}

func (s *Service) DeleteTemplate(ctx context.Context, name, language string) error {
	rows, err := s.q.UsableWhatsAppTemplates(ctx)
	if err != nil {
		return err
	}

	translations := slices.DeleteFunc(rows, func(t db.WhatsappTemplate) bool { return t.Name != name })
	i := slices.IndexFunc(translations, func(t db.WhatsappTemplate) bool { return t.Language == language })
	if i < 0 {
		return huma.Error404NotFound("WhatsApp template not found")
	}

	if len(translations) == 1 {
		used, err := s.q.TemplateInUse(ctx, db.TemplateInUseParams{Channel: delivery.WhatsApp, Name: name})
		if err != nil {
			return err
		}

		if used {
			return huma.Error409Conflict("the template is used in a journey or a broadcast")
		}
	}

	return s.removeTemplate(ctx, translations[i])
}

func (s *Service) removeTemplate(ctx context.Context, t db.WhatsappTemplate) error {
	_, g, err := s.connect(ctx, t.Category == categoryMarketing)
	if err != nil {
		return err
	}

	if err := g.deleteTemplate(ctx, t.AccountID, t.Name, t.ID); err != nil {
		return unprocessable(err)
	}

	return s.q.DeleteWhatsAppTemplate(ctx, db.DeleteWhatsAppTemplateParams{
		AccountID: t.AccountID,
		Name:      t.Name,
		Language:  t.Language,
	})
}
