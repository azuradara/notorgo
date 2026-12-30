package whatsapp

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
)

type templateMessage struct {
	Name     string `json:"name"`
	Language struct {
		Code string `json:"code"`
	} `json:"language"`
	Components []messageComponent `json:"components,omitempty"`
}

type messageComponent struct {
	Type       string      `json:"type"`
	SubType    string      `json:"sub_type,omitempty"`
	Index      string      `json:"index,omitempty"`
	Parameters []parameter `json:"parameters"`
}

type parameter map[string]any

func (s *Service) Render(ctx context.Context, marketing bool, name, locale string, values, data map[string]any, liquid bool) (delivery.Content, error) {
	number, rows, err := s.sendableTemplates(ctx, marketing, name)
	if err != nil {
		return delivery.Content{}, err
	}

	var links []delivery.Link
	track := func(url string) string {
		code := newCode()
		links = append(links, delivery.Link{Code: code, URL: url})
		return code
	}
	value := func(variable string) (string, error) {
		text, err := s.value(ctx, variable, values, data, liquid)
		if err != nil || variable == "header" || strings.HasPrefix(variable, "button_") {
			return text, err
		}

		return s.trackText(text, track), nil
	}

	row := pickLanguage(rows, s.templates.Locales(locale))
	message, text, err := fill(row, value, track)
	if err != nil {
		return delivery.Content{}, templateError(row, err)
	}

	payload, err := json.Marshal(message)
	return delivery.Content{
		From:    number.Phone,
		Subject: row.Name,
		Text:    text,
		Payload: payload,
		Links:   links,
	}, err
}

func (s *Service) Check(ctx context.Context, marketing bool, name string, data map[string]any) error {
	_, rows, err := s.sendableTemplates(ctx, marketing, name)
	if err != nil {
		return err
	}

	present := func(variable string) (string, error) {
		if value, ok := data[variable]; !ok || value == "" {
			return "", errors.New(variable + " is missing")
		}

		return variable, nil
	}
	for _, row := range rows {
		if _, _, err := fill(row, present, untracked); err != nil {
			return templateError(row, err)
		}
	}

	return nil
}

func (s *Service) value(ctx context.Context, name string, values, data map[string]any, liquid bool) (string, error) {
	value, ok := values[name]
	if !ok {
		return "", errors.New(name + " is missing in data")
	}

	source, isText := value.(string)
	if !liquid || !isText {
		source = "{{ value }}"
	}

	scope := maps.Clone(data)
	scope["value"] = value
	if err := s.templates.FillTexts(ctx, scope, true, &source); err != nil {
		return "", err
	}

	text := delivery.OneLine(source)
	if text == "" {
		return "", errors.New(name + " is empty")
	}

	return text, nil
}

func templateError(row db.WhatsappTemplate, err error) error {
	return huma.Error422UnprocessableEntity(row.Name + " (" + row.Language + "): " + err.Error())
}

func pickLanguage(rows []db.WhatsappTemplate, locales []string) db.WhatsappTemplate {
	for _, locale := range locales {
		i := slices.IndexFunc(rows, func(t db.WhatsappTemplate) bool {
			return strings.EqualFold(languageTag(t), locale)
		})
		if i < 0 {
			i = slices.IndexFunc(rows, func(t db.WhatsappTemplate) bool {
				language, _, _ := strings.Cut(strings.ToLower(languageTag(t)), "-")
				return language == strings.ToLower(locale)
			})
		}

		if i >= 0 {
			return rows[i]
		}
	}

	return rows[0]
}

func languageTag(t db.WhatsappTemplate) string { return strings.ReplaceAll(t.Language, "_", "-") }

type filler struct {
	value   func(name string) (string, error)
	track   func(url string) string
	message templateMessage
	lines   []string
}

func untracked(string) string { return "" }

func fill(row db.WhatsappTemplate, value func(name string) (string, error), track func(url string) string) (templateMessage, string, error) {
	var components []component
	if err := json.Unmarshal(row.Components, &components); err != nil {
		return templateMessage{}, "", err
	}

	f := filler{value: value, track: track, message: templateMessage{Name: row.Name}}
	f.message.Language.Code = row.Language
	for _, c := range components {
		if err := f.add(row, c); err != nil {
			return templateMessage{}, "", err
		}
	}

	return f.message, strings.Join(f.lines, "\n\n"), nil
}

func (f *filler) add(row db.WhatsappTemplate, c component) error {
	switch {
	case c.isMediaHeader():
		return f.addMedia(c)
	case c.isTextHeader():
		return f.addText(c, "header")
	case c.Type == "BODY", c.Type == "FOOTER":
		return f.addText(c, "")
	case c.Type == "BUTTONS":
		return f.addButtons(row, c.Buttons)
	default:
		return unsupported(cmp.Or(c.Format, c.Type))
	}
}

func (f *filler) addMedia(c component) error {
	link, err := f.value("header")
	if err != nil {
		return err
	}

	kind := strings.ToLower(c.Format)
	f.lines = append(f.lines, link)
	f.message.Components = append(f.message.Components, messageComponent{
		Type:       "header",
		Parameters: []parameter{{"type": kind, kind: map[string]string{"link": link}}},
	})
	return nil
}

func (f *filler) addText(c component, prefix string) error {
	text, parameters, err := f.replace(c.Text, prefix)
	if err != nil {
		return err
	}

	f.lines = append(f.lines, text)
	if parameters != nil {
		f.message.Components = append(f.message.Components, messageComponent{
			Type:       strings.ToLower(c.Type),
			Parameters: parameters,
		})
	}

	return nil
}

func (f *filler) addButtons(row db.WhatsappTemplate, buttons []button) error {
	targets, err := destinations(row, buttons)
	if err != nil {
		return err
	}

	for i, b := range buttons {
		if buttonTypes[b.Type] == "" {
			return unsupported(b.Type)
		}

		link, parameters, err := f.replace(cmp.Or(targets[i].URL, b.URL), buttonName(i))
		if err != nil {
			return err
		}

		f.lines = append(f.lines, strings.TrimSpace("["+b.Text+"] "+link))
		if targets[i].URL != "" {
			parameters = []parameter{{"type": "text", "text": f.track(link)}}
		}

		kind := "url"
		if b.Type == "FLOW" {
			kind = "flow"
			parameters = []parameter{{"type": "action", "action": map[string]string{"flow_token": "unused"}}}
		}

		if parameters != nil {
			f.message.Components = append(f.message.Components, messageComponent{
				Type:       "button",
				SubType:    kind,
				Index:      strconv.Itoa(i),
				Parameters: parameters,
			})
		}
	}

	return nil
}

func (f *filler) replace(source, prefix string) (string, []parameter, error) {
	values := map[string]string{}
	var parameters []parameter
	for _, variable := range variables(source) {
		value, err := f.value(dataName(variable, prefix))
		if err != nil {
			return "", nil, err
		}

		p := parameter{"type": "text", "text": value}
		if !isNumber(variable) {
			p["parameter_name"] = variable
		}

		values[variable] = value
		parameters = append(parameters, p)
	}

	text := placeholder.ReplaceAllStringFunc(source, func(match string) string {
		return values[placeholder.FindStringSubmatch(match)[1]]
	})
	return text, parameters, nil
}
