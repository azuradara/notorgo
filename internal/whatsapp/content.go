package whatsapp

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/azuradara/notorgo/internal/db"
)

var (
	metaButtonTypes = map[string]string{"url": "URL", "phone": "PHONE_NUMBER", "reply": "QUICK_REPLY", "form": "FLOW"}
	buttonTypes     = map[string]string{"URL": "url", "PHONE_NUMBER": "phone", "QUICK_REPLY": "reply", "FLOW": "form"}
)

type WhatsAppHeader struct {
	Type   string `json:"type" enum:"text,image,video,document"`
	Text   string `json:"text,omitempty" maxLength:"60" doc:"It can have one variable"`
	Handle string `json:"handle,omitempty" maxLength:"4096" doc:"The example file that Meta reviews, from 'POST /v1/whatsapp/media'. The saved one is kept without it"`
	URL    string `json:"url,omitempty" readOnly:"true" doc:"The saved example file"`
}

type WhatsAppButton struct {
	Type  string        `json:"type" enum:"url,phone,reply,form"`
	Text  string        `json:"text" minLength:"1" maxLength:"40"`
	URL   string        `json:"url,omitempty" maxLength:"2000" doc:"It can end with the variable {{1}}. The button has a link of this server, which counts the click and opens this address" example:"https://acme.test/orders/{{1}}"`
	Phone string        `json:"phone,omitempty" maxLength:"20" example:"+212500000000"`
	Form  *WhatsAppForm `json:"form,omitempty" doc:"The form that a button of the type 'form' opens in WhatsApp"`
}

type WhatsAppForm struct {
	ID       string `json:"id" pattern:"^[0-9]+$" maxLength:"32" doc:"The ID of the flow in Meta" example:"1234567890"`
	Screen   string `json:"screen,omitempty" maxLength:"200" doc:"The first screen. It is the entry screen of the flow by default" example:"QUESTION_ONE"`
	Endpoint bool   `json:"endpoint,omitempty" doc:"The first screen comes from the endpoint of the flow"`
}

type WhatsAppContent struct {
	Header   *WhatsAppHeader   `json:"header,omitempty"`
	Body     string            `json:"body" minLength:"1" maxLength:"1024" doc:"A variable is a name such as {{first_name}} or a number such as {{1}}" example:"Hi {{name}}, your order is on its way."`
	Footer   string            `json:"footer,omitempty" maxLength:"60"`
	Buttons  []WhatsAppButton  `json:"buttons,omitempty" maxItems:"10"`
	Examples map[string]string `json:"examples,omitempty" doc:"An example of each variable, which Meta reviews. The names are the same as in 'variables', without the file in the header" example:"{\"name\":\"Ada\"}"`
}

type examples struct {
	Header      []string       `json:"header_text,omitempty"`
	HeaderNamed []namedExample `json:"header_text_named_params,omitempty"`
	Handle      []string       `json:"header_handle,omitempty"`
	Body        [][]string     `json:"body_text,omitempty"`
	BodyNamed   []namedExample `json:"body_text_named_params,omitempty"`
}

type namedExample struct {
	Name    string `json:"param_name"`
	Example string `json:"example"`
}

func (e examples) raw() json.RawMessage {
	b, _ := json.Marshal(e)
	if string(b) == "{}" {
		return nil
	}

	return b
}

func (c WhatsAppContent) parameterFormat() (string, error) {
	names := variables(c.Body)
	if c.Header != nil {
		names = append(names, variables(c.Header.Text)...)
	}

	numbers := 0
	for _, name := range names {
		if isNumber(name) {
			numbers++
		}
	}

	switch numbers {
	case len(names):
		return "POSITIONAL", nil
	case 0:
		return "NAMED", nil
	default:
		return "", errors.New("the variables are either names or numbers, but not both")
	}
}

func (c WhatsAppContent) components() ([]component, error) {
	var out []component
	if c.Header != nil {
		header, err := c.headerComponent()
		if err != nil {
			return nil, err
		}

		out = append(out, header)
	}

	body, err := c.bodyComponent()
	if err != nil {
		return nil, err
	}

	out = append(out, body)
	if c.Footer != "" {
		out = append(out, component{Type: "FOOTER", Text: c.Footer})
	}

	if len(c.Buttons) == 0 {
		return out, nil
	}

	buttons := make([]button, len(c.Buttons))
	for i, b := range c.Buttons {
		buttons[i], err = c.metaButton(i, b)
		if err != nil {
			return nil, err
		}
	}

	return append(out, component{Type: "BUTTONS", Buttons: buttons}), nil
}

func (c WhatsAppContent) headerComponent() (component, error) {
	header := component{Type: "HEADER", Format: strings.ToUpper(c.Header.Type)}
	if c.Header.Type != "text" {
		return header, nil
	}

	if c.Header.Text == "" {
		return component{}, errors.New("the text of the header is empty")
	}

	numbered, named, err := c.examplesOf(c.Header.Text, "header")
	if err != nil {
		return component{}, err
	}

	header.Text = c.Header.Text
	header.Example = examples{Header: numbered, HeaderNamed: named}.raw()
	return header, nil
}

func (c WhatsAppContent) bodyComponent() (component, error) {
	numbered, named, err := c.examplesOf(c.Body, "")
	if err != nil {
		return component{}, err
	}

	body := examples{BodyNamed: named}
	if numbered != nil {
		body.Body = [][]string{numbered}
	}

	return component{Type: "BODY", Text: c.Body, Example: body.raw()}, nil
}

func (c WhatsAppContent) metaButton(index int, b WhatsAppButton) (button, error) {
	out := button{Type: metaButtonTypes[b.Type], Text: b.Text}
	switch b.Type {
	case "phone":
		out.Phone = b.Phone
	case "form":
		if b.Form == nil {
			return button{}, errors.New("the form of the button " + b.Text + " is missing")
		}

		out.Flow = flowID(b.Form.ID)
		if b.Form.Endpoint {
			out.Action = "data_exchange"
		} else {
			out.Action = "navigate"
			out.Screen = b.Form.Screen
		}
	case "url":
		if !buttonURL.MatchString(b.URL) {
			return button{}, errors.New("the link of the button " + b.Text + " is not an address with https or http that can end with {{1}}")
		}

		numbered, _, err := c.examplesOf(b.URL, buttonName(index))
		if err != nil {
			return button{}, err
		}

		out.URL = b.URL
		if numbered != nil {
			out.Example, _ = json.Marshal(numbered)
		}
	}

	return out, nil
}

func (c WhatsAppContent) examplesOf(text, prefix string) (numbered []string, named []namedExample, err error) {
	for _, variable := range variables(text) {
		name := dataName(variable, prefix)
		value := c.Examples[name]
		if value == "" {
			return nil, nil, errors.New("the example of " + name + " is missing")
		}

		if isNumber(variable) {
			numbered = append(numbered, value)
		} else {
			named = append(named, namedExample{Name: variable, Example: value})
		}
	}

	return numbered, named, nil
}

func parseContent(row db.WhatsappTemplate) (WhatsAppContent, error) {
	var components []component
	if err := json.Unmarshal(row.Components, &components); err != nil {
		return WhatsAppContent{}, err
	}

	content := WhatsAppContent{Examples: map[string]string{}}
	for _, c := range components {
		if err := content.read(row, c); err != nil {
			return WhatsAppContent{}, err
		}
	}

	return content, nil
}

func (c *WhatsAppContent) read(row db.WhatsappTemplate, from component) error {
	var saved examples
	_ = json.Unmarshal(from.Example, &saved)
	switch {
	case from.isTextHeader(), from.isMediaHeader():
		c.Header = &WhatsAppHeader{Type: strings.ToLower(from.Format), Text: from.Text}
		if len(saved.Handle) > 0 {
			c.Header.URL = saved.Handle[0]
		}

		c.readExamples(from.Text, "header", saved.Header, saved.HeaderNamed)
	case from.Type == "BODY":
		c.Body = from.Text
		c.readExamples(from.Text, "", slices.Concat(saved.Body...), saved.BodyNamed)
	case from.Type == "FOOTER":
		c.Footer = from.Text
	case from.Type == "BUTTONS":
		return c.readButtons(row, from.Buttons)
	default:
		return unsupported(cmp.Or(from.Format, from.Type))
	}

	return nil
}

func (c *WhatsAppContent) readButtons(row db.WhatsappTemplate, buttons []button) error {
	targets, err := destinations(row, buttons)
	if err != nil {
		return err
	}

	for i, from := range buttons {
		if buttonTypes[from.Type] == "" {
			return unsupported(from.Type)
		}

		b := WhatsAppButton{
			Type:  buttonTypes[from.Type],
			Text:  from.Text,
			URL:   targets[i].URL,
			Phone: from.Phone,
		}
		numbered := []string{targets[i].Example}
		if b.URL == "" {
			b.URL = from.URL
			numbered = nil
			_ = json.Unmarshal(from.Example, &numbered)
		}

		if from.Type == "FLOW" {
			b.Form = &WhatsAppForm{
				ID:       string(from.Flow),
				Screen:   from.Screen,
				Endpoint: strings.EqualFold(from.Action, "data_exchange"),
			}
		}

		c.Buttons = append(c.Buttons, b)
		c.readExamples(b.URL, buttonName(i), numbered, nil)
	}

	return nil
}

func (c *WhatsAppContent) readExamples(text, prefix string, numbered []string, named []namedExample) {
	for i, variable := range variables(text) {
		if isNumber(variable) && i < len(numbered) {
			c.Examples[dataName(variable, prefix)] = numbered[i]
		}
	}

	for _, n := range named {
		c.Examples[n.Name] = n.Example
	}
}
