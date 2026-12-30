package imports

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/danielgtaylor/huma/v2"
)

const (
	typeText    = "text"
	typeNumber  = "number"
	typeBoolean = "boolean"

	idAttribute = "id"

	maxSamples      = 3
	maxSampleLength = 80
)

var (
	numeric       = regexp.MustCompile(`^-?(0|[1-9][0-9]{0,14})(\.[0-9]{1,6})?$`)
	contactFields = []string{idAttribute, "email", "phone", "locale", "created_at"}
)

type Column struct {
	Name      string   `json:"name" doc:"The name in the first row of the file"`
	Attribute string   `json:"attribute" doc:"The attribute that the values are saved in. The column is skipped when it is empty"`
	Type      string   `json:"type" enum:"text,number,boolean"`
	Detected  string   `json:"detected" enum:"text,number,boolean"`
	Samples   []string `json:"samples"`
}

func newColumns(header []string) []Column {
	columns := make([]Column, len(header))
	used := map[string]bool{}
	for i, name := range header {
		columns[i] = Column{Name: name, Samples: []string{}}
		if attribute := attributeName(name); !used[attribute] {
			columns[i].Attribute = attribute
			used[attribute] = true
		}
	}

	return columns
}

func attributeName(name string) string {
	if strings.HasPrefix(name, "_") {
		return ""
	}

	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r)
	})
	return strings.Join(words, "_")
}

func (c *Column) observe(cell string) {
	if cell == "" {
		return
	}

	detected := detectType(cell)
	if c.Detected == "" {
		c.Detected = detected
	} else if c.Detected != detected {
		c.Detected = typeText
	}

	sample := shorten(cell)
	if len(c.Samples) < maxSamples && !slices.Contains(c.Samples, sample) {
		c.Samples = append(c.Samples, sample)
	}
}

func detectType(cell string) string {
	switch {
	case numeric.MatchString(cell):
		return typeNumber
	case strings.EqualFold(cell, "true"), strings.EqualFold(cell, "false"):
		return typeBoolean
	}

	return typeText
}

func shorten(s string) string {
	runes := []rune(s)
	if len(runes) <= maxSampleLength {
		return s
	}

	return string(runes[:maxSampleLength]) + "…"
}

func (c Column) value(cell string) any {
	if slices.Contains(contactFields, c.Attribute) {
		return cell
	}

	switch c.Type {
	case typeText:
		return cell
	case typeNumber:
		return json.Number(cell)
	}

	return strings.EqualFold(cell, "true")
}

type Target struct {
	Attribute string `json:"attribute" maxLength:"255"`
	Type      string `json:"type" enum:"text,number,boolean"`
}

type Options struct {
	Columns []Target `json:"columns"`
	Segment string   `json:"segment,omitempty" maxLength:"100" pattern:"^[a-z0-9_]*$" patternDescription:"name such as beta_testers"`
	Create  bool     `json:"create,omitempty"`
}

func (o Options) apply(columns []Column) error {
	if len(o.Columns) != len(columns) {
		return huma.Error422UnprocessableEntity("the file has " + strconv.Itoa(len(columns)) + " columns")
	}

	used := map[string]bool{}
	for i, target := range o.Columns {
		if target.Type != typeText && target.Type != columns[i].Detected {
			return huma.Error422UnprocessableEntity(columns[i].Name + " has values that are not of the type " + target.Type)
		}

		attribute := strings.TrimSpace(target.Attribute)
		if attribute != "" && used[attribute] {
			return huma.Error422UnprocessableEntity("two columns are saved as " + attribute)
		}

		used[attribute] = true
		columns[i].Attribute = attribute
		columns[i].Type = target.Type
	}

	if !used[idAttribute] {
		return huma.Error422UnprocessableEntity("no column has the ID of the contacts")
	}

	return nil
}
