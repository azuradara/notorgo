package settings

import (
	"cmp"
	"context"
	"regexp"
	"strings"

	"github.com/azuradara/notorgo/internal/links"
)

var separators = regexp.MustCompile(`[^\p{L}\p{N}_]+`)

type UTM struct {
	Enabled bool   `json:"enabled" doc:"'utm_source', 'utm_medium', 'utm_campaign' and 'utm_content' are added to the links of marketing emails. Tags that a link already has are kept, and none are added to a link with 'data-no-utm'"`
	Source  string `json:"source" minLength:"1" maxLength:"100" doc:"Value of 'utm_source'" example:"newsletter"`
	Medium  string `json:"medium" minLength:"1" maxLength:"100" doc:"Value of 'utm_medium'" example:"email"`
}

type Tags struct {
	Enabled  *bool  `json:"enabled,omitempty" doc:"Defaults to the settings"`
	Source   string `json:"source,omitempty" maxLength:"100" doc:"Defaults to the settings"`
	Medium   string `json:"medium,omitempty" maxLength:"100" doc:"Defaults to the settings"`
	Campaign string `json:"campaign,omitempty" maxLength:"100" doc:"Defaults to the name of the broadcast or the journey, or to the template"`
	Content  string `json:"content,omitempty" maxLength:"100" doc:"Defaults to the template"`
}

func (s *Service) Tag(
	ctx context.Context,
	html string,
	own Tags,
	campaign, content, unsubscribeURL string,
) (string, error) {
	current, err := s.Get(ctx)
	if err != nil {
		return html, err
	}

	enabled := current.UTM.Enabled
	if own.Enabled != nil {
		enabled = *own.Enabled
	}

	if !enabled {
		return html, nil
	}

	preferencesURL, _, _ := strings.Cut(unsubscribeURL, "?")
	return links.Tag(html, []links.Param{
		{Name: "utm_source", Value: cmp.Or(own.Source, current.UTM.Source)},
		{Name: "utm_medium", Value: cmp.Or(own.Medium, current.UTM.Medium)},
		{Name: "utm_campaign", Value: cmp.Or(own.Campaign, slug(campaign))},
		{Name: "utm_content", Value: cmp.Or(own.Content, slug(content))},
	}, preferencesURL), nil
}

func slug(name string) string {
	return strings.Trim(separators.ReplaceAllString(strings.ToLower(name), "-"), "-")
}
