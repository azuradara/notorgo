package whatsapp

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/delivery"
)

const (
	categoryUtility   = "UTILITY"
	categoryMarketing = "MARKETING"

	statusApproved = "APPROVED"
	statusPending  = "PENDING"
	statusPaused   = "PAUSED"
	statusRejected = "REJECTED"
)

var (
	placeholder  = regexp.MustCompile(`\{\{\s*(\w+)\s*\}\}`)
	mediaFormats = []string{"IMAGE", "VIDEO", "DOCUMENT"}
)

type WhatsAppTemplate struct {
	Name      string   `json:"name" example:"order_shipped"`
	Language  string   `json:"language" example:"en_US"`
	Marketing bool     `json:"marketing" doc:"A marketing template needs a topic. The others are for messages without a topic"`
	Status    string   `json:"status" doc:"Only an 'APPROVED' template is sent" example:"APPROVED"`
	Text      string   `json:"text" example:"Hi {{name}}, your order is on its way."`
	Variables []string `json:"variables" doc:"The values that 'data' needs. 'header' is the variable, the image, the video or the document in the header and 'button_1' is the end of the link of the first button" example:"[\"name\"]"`
	Problem   string   `json:"problem,omitempty" doc:"Why the template cannot be sent or edited"`
	Reason    string   `json:"reason,omitempty" doc:"Why Meta rejected the template" example:"INVALID_FORMAT"`

	Content *WhatsAppContent `json:"content,omitempty"`
}

type component struct {
	Type    string          `json:"type"`
	Format  string          `json:"format,omitempty"`
	Text    string          `json:"text,omitempty"`
	Example json.RawMessage `json:"example,omitempty"`
	Buttons []button        `json:"buttons,omitempty"`
}

func (c component) isTextHeader() bool { return c.Type == "HEADER" && c.Format == "TEXT" }

func (c component) isMediaHeader() bool {
	return c.Type == "HEADER" && slices.Contains(mediaFormats, c.Format)
}

type button struct {
	Type    string          `json:"type"`
	Text    string          `json:"text"`
	URL     string          `json:"url,omitempty"`
	Phone   string          `json:"phone_number,omitempty"`
	Flow    flowID          `json:"flow_id,omitempty"`
	Action  string          `json:"flow_action,omitempty"`
	Screen  string          `json:"navigate_screen,omitempty"`
	Example json.RawMessage `json:"example,omitempty"`
}

type flowID string

func (f *flowID) UnmarshalJSON(b []byte) error {
	*f = flowID(strings.Trim(string(b), `"`))
	return nil
}

func (s *Service) Templates(ctx context.Context) ([]WhatsAppTemplate, error) {
	rows, err := s.q.UsableWhatsAppTemplates(ctx)
	return db.Map(rows, err, templateView)
}

func templateView(row db.WhatsappTemplate) WhatsAppTemplate {
	view := WhatsAppTemplate{
		Name:      row.Name,
		Language:  row.Language,
		Marketing: row.Category == categoryMarketing,
		Status:    row.Status,
		Reason:    row.Reason,
	}

	names := []string{}
	collect := func(name string) (string, error) {
		names = append(names, name)
		return "{{" + name + "}}", nil
	}

	_, text, err := fill(row, collect, untracked)
	if err != nil {
		view.Problem = err.Error()
	} else if content, err := parseContent(row); err == nil {
		view.Content = &content
	}

	slices.Sort(names)
	view.Variables = slices.Compact(names)
	view.Text = text
	return view
}

func (s *Service) sendableTemplates(ctx context.Context, marketing bool, name string) (db.WhatsappNumber, []db.WhatsappTemplate, error) {
	number, err := s.number(ctx, marketing)
	if err != nil {
		return number, nil, err
	}

	rows, err := s.q.WhatsAppTemplate(ctx, db.WhatsAppTemplateParams{AccountID: number.AccountID, Name: name})
	if err != nil {
		return number, nil, err
	}

	if len(rows) == 0 {
		return number, nil, huma.Error422UnprocessableEntity("unknown WhatsApp template " + name)
	}

	inReview := slices.ContainsFunc(rows, func(t db.WhatsappTemplate) bool {
		return t.Status == statusPending || t.Status == statusPaused
	})
	rows = slices.DeleteFunc(rows, func(t db.WhatsappTemplate) bool { return t.Status != statusApproved })
	if len(rows) == 0 {
		notApproved := huma.Error422UnprocessableEntity("the WhatsApp template " + name + " is not approved")
		if inReview {
			return number, nil, delivery.ThrottledError{Err: notApproved, Wait: retryAfter}
		}

		return number, nil, notApproved
	}

	category := rows[0].Category
	rows = slices.DeleteFunc(rows, func(t db.WhatsappTemplate) bool { return t.Category != categoryFor(marketing) })
	if len(rows) == 0 {
		return number, nil, huma.Error422UnprocessableEntity("the WhatsApp template " + name + " is in the category " + strings.ToLower(category) + " and cannot be used for a " + streamName(marketing) + " message")
	}

	return number, rows, nil
}

func categoryFor(marketing bool) string {
	if marketing {
		return categoryMarketing
	}

	return categoryUtility
}

func variables(text string) []string {
	var names []string
	for _, match := range placeholder.FindAllStringSubmatch(text, -1) {
		if !slices.Contains(names, match[1]) {
			names = append(names, match[1])
		}
	}

	slices.SortStableFunc(names, func(a, b string) int {
		x, _ := strconv.Atoi(a)
		y, _ := strconv.Atoi(b)
		return cmp.Compare(x, y)
	})
	return names
}

func isNumber(variable string) bool {
	_, err := strconv.Atoi(variable)
	return err == nil
}

func dataName(variable, prefix string) string {
	if prefix != "" && isNumber(variable) {
		return prefix
	}

	return variable
}

func buttonName(index int) string { return "button_" + strconv.Itoa(index+1) }

func unsupported(kind string) error {
	return errors.New("templates with " + strings.ToLower(strings.ReplaceAll(kind, "_", " ")) + " are not supported")
}
