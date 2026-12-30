package messages

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/links"
	"github.com/azuradara/notorgo/internal/templates"
)

const (
	gmailLimit  = 102 << 10
	largeImage  = 1 << 20
	maxLinkName = 60
)

var (
	quotedText    = regexp.MustCompile(`"[^"]*"|'[^']*'`)
	liquidTag     = regexp.MustCompile(`(?s)\{\{.*?\}\}|\{%.*?%\}`)
	inertLiquid   = regexp.MustCompile(`(?s)\{%-?\s*(raw|comment)\s*-?%\}.*?\{%-?\s*end(raw|comment)\s*-?%\}`)
	usedVariable  = regexp.MustCompile(`^(?:\{\{-?|\{%-?\s*(?:if|elsif|unless|case|for\s+[\w-]+\s+in)\s)\s*([A-Za-z_][\w-]*)`)
	localVariable = regexp.MustCompile(`^\{%-?\s*(?:assign|capture|for|tablerow|increment|decrement)\s+([\w-]+)`)
	fieldAccess   = regexp.MustCompile(`\b([a-z]\w*)\.([\w-]+)`)
	sampleHost    = regexp.MustCompile(`(^|\.)(localhost|example|test|invalid|example\.(com|org|net))$`)

	contactFields    = []string{"id", "email", "phone", "locale"}
	builtInVariables = []string{
		"contact", "organization", "unsubscribe_url", "preferences_url", "forloop", "tablerowloop",
		"true", "false", "nil", "null", "empty", "blank",
	}
)

type inspection struct {
	contactAttributes []string
	objectTypes       []db.ListObjectTypesRow
	events            []contacts.EventName
	issues            []Issue
	targets           []target
}

type target struct {
	Issue
	isImage bool
}

type reportFunc func(level, format string, args ...any)

func (s *Service) newInspection(ctx context.Context) (*inspection, error) {
	attributes, err := s.contacts.Attributes(ctx)
	if err != nil {
		return nil, err
	}

	objectTypes, err := s.q.ListObjectTypes(ctx)
	if err != nil {
		return nil, err
	}

	events, err := s.contacts.EventNames(ctx)
	if err != nil {
		return nil, err
	}

	return &inspection{contactAttributes: attributes, objectTypes: objectTypes, events: events}, nil
}

func (s *Service) inspectTemplate(t templates.Template, use Use, found *inspection) {
	for _, locale := range slices.Sorted(maps.Keys(t.Locales)) {
		s.inspectContent(t.Locales[locale], use, locale, found)
	}
}

func (s *Service) inspectContent(c templates.Content, use Use, locale string, found *inspection) {
	report := found.reporter(use.Step, locale)
	if err := s.templates.Parse(c); err != nil {
		report(failure, "The Liquid is not valid: %s", err)
		return
	}

	c.HTML = inertLiquid.ReplaceAllString(c.HTML, "")
	c.Text = inertLiquid.ReplaceAllString(c.Text, "")
	if strings.TrimSpace(c.Subject) == "" {
		report(failure, "The subject is empty")
	}

	if c.HTML == "" && c.Text == "" {
		report(failure, "The email is empty")
	}

	if use.Template != "" {
		if problem := unsubscribeProblem(c, use.Topic); problem != "" {
			report(failure, "%s", problem)
		}
	}

	if size := len(c.HTML); size > gmailLimit {
		report(warning, "The email is %d KB. Gmail cuts off emails above 102 KB", size>>10)
	}

	if hasOpenLiquid(c.Subject + c.HTML + c.Text) {
		report(failure, "%s", "A {{ or a {% is not closed")
	}

	found.checkVariables(c.Subject+"\n"+c.HTML+"\n"+c.Text, use, report)

	foundLinks, images := links.Find(c.HTML)
	found.checkLinks(foundLinks, use.Step, locale, report)
	found.checkImages(images, use.Step, locale, report)
}

func unsubscribeProblem(c templates.Content, topic string) string {
	hasLink := strings.Contains(cmp.Or(c.HTML, c.Text), "unsubscribe_url")
	switch {
	case topic == "" && hasLink:
		return "There is an unsubscribe link and no topic"
	case topic != "" && !hasLink:
		return "There is no unsubscribe link"
	}

	return ""
}

func (found *inspection) checkVariables(source string, use Use, report reportFunc) {
	tags := liquidTag.FindAllString(inertLiquid.ReplaceAllString(source, ""), -1)
	for i, tag := range tags {
		tags[i] = quotedText.ReplaceAllString(tag, `""`)
	}

	if use.Template != "" || use.Text != "" {
		checkValues(tags, use, report)
	}

	found.checkFields(tags, use, report)
}

func checkValues(tags []string, use Use, report reportFunc) {
	known := knownVariables(tags, use)
	for _, tag := range tags {
		match := usedVariable.FindStringSubmatch(tag)
		if match == nil {
			continue
		}

		name := match[1]
		if !slices.Contains(known, name) {
			known = append(known, name)
			report(failure, "The field %s has no value", name)
		}
	}
}

func knownVariables(tags []string, use Use) []string {
	known := slices.Clone(builtInVariables)
	for _, tag := range tags {
		if match := localVariable.FindStringSubmatch(tag); match != nil {
			known = append(known, match[1])
		}
	}

	known = slices.AppendSeq(known, maps.Keys(use.Data))
	if use.Step != "" {
		known = append(known, "event")
	}

	if use.Object != "" {
		known = append(known, use.Object, "relationship")
	}

	return known
}

func (found *inspection) checkFields(tags []string, use Use, report reportFunc) {
	attributes := found.attributes(use.Object)
	tested := testedFields(tags)
	checked := map[string]bool{}
	for _, tag := range tags {
		for _, match := range fieldAccess.FindAllStringSubmatch(tag, -1) {
			path, owner, name := match[0], match[1], match[2]
			if checked[path] {
				continue
			}

			checked[path] = true
			if owner == "event" {
				if found.lacksEventField(use.Event, name) {
					report(warning, "No recent %s event has the field %s", use.Event, name)
				}

				continue
			}

			names, known := attributes[owner]
			if !known || slices.Contains(contactFields, name) {
				continue
			}

			hasFallback := tested[path] || strings.Contains(tag, "default")
			if !slices.Contains(names, name) {
				report(warning, "No recent %s has the attribute %s", owner, name)
			} else if !hasFallback {
				report(warning, "%s is empty for a %s without it and has no default", path, owner)
			}
		}
	}
}

func (found *inspection) attributes(object string) map[string][]string {
	attributes := map[string][]string{"contact": found.contactAttributes}
	for _, t := range found.objectTypes {
		if t.Name == object {
			attributes[t.Name] = t.Attributes
			attributes["relationship"] = t.RelationshipAttributes
		}
	}

	return attributes
}

func (found *inspection) lacksEventField(event, field string) bool {
	for _, e := range found.events {
		if e.Name == event {
			return !slices.Contains(e.Fields, field)
		}
	}

	return false
}

func testedFields(tags []string) map[string]bool {
	tested := map[string]bool{}
	for _, tag := range tags {
		if !strings.HasPrefix(tag, "{%") {
			continue
		}

		for _, path := range fieldAccess.FindAllString(tag, -1) {
			tested[path] = true
		}
	}

	return tested
}

func (found *inspection) checkLinks(all []links.Link, step, locale string, report reportFunc) {
	for _, link := range all {
		address := link.URL
		if base, query, _ := strings.Cut(address, "?"); hasLiquid(query) {
			address = base
		}

		address = links.Untag(address)
		name := linkName(link.Text)
		u, err := url.Parse(address)
		switch {
		case hasLiquid(address), len(address) > 1 && address[0] == '#':
		case address == "", address == "#", address == "mailto:", address == "tel:":
			report(failure, "The link %q has no address", name)
		case err != nil, u.Scheme == "", isWeb(u) && u.Host == "":
			report(failure, "The link %q has an address that is not complete: %s", name, address)
		case sampleHost.MatchString(u.Hostname()):
			report(warning, "The link %q opens a sample address: %s", name, address)
		case isWeb(u):
			found.targets = append(found.targets, target{Issue: Issue{
				Text:    fmt.Sprintf("The link %q", name),
				Link:    address,
				Locales: []string{locale},
				Step:    step,
			}})
		}
	}
}

func linkName(text string) string {
	if text == "" {
		return "without text"
	}

	letters := []rune(text)
	if len(letters) > maxLinkName {
		return string(letters[:maxLinkName]) + "…"
	}

	return text
}

func (found *inspection) checkImages(images []links.Image, step, locale string, report reportFunc) {
	withoutAlt := 0
	for _, image := range images {
		if !image.Alt {
			withoutAlt++
		}

		u, err := url.Parse(image.URL)
		switch {
		case hasLiquid(image.URL), strings.HasPrefix(image.URL, "cid:"):
		case image.URL == "":
			report(failure, "An image has no address")
		case err != nil, !isWeb(u), u.Host == "":
			report(failure, "An image has an address that cannot be opened in an email: %.80s", image.URL)
		default:
			found.targets = append(found.targets, target{isImage: true, Issue: Issue{
				Text:    "An image",
				Link:    image.URL,
				Locales: []string{locale},
				Step:    step,
			}})
		}
	}

	if withoutAlt > 0 {
		report(warning, "Images without alternative text: %d of %d", withoutAlt, len(images))
	}
}

func isWeb(u *url.URL) bool { return u.Scheme == "http" || u.Scheme == "https" }

func hasLiquid(s string) bool {
	return strings.Contains(s, "{{") || strings.Contains(s, "{%")
}

func hasOpenLiquid(source string) bool {
	source = inertLiquid.ReplaceAllString(source, "")
	return hasLiquid(liquidTag.ReplaceAllString(source, ""))
}

func (found *inspection) reporter(step string, locales ...string) reportFunc {
	return func(level, format string, args ...any) {
		found.add(Issue{Level: level, Text: fmt.Sprintf(format, args...), Locales: locales, Step: step})
	}
}

func (found *inspection) add(issue Issue) {
	same := slices.IndexFunc(found.issues, func(other Issue) bool {
		return other.Level == issue.Level &&
			other.Text == issue.Text &&
			other.Link == issue.Link &&
			other.Step == issue.Step
	})
	if same < 0 {
		found.issues = append(found.issues, issue)
		return
	}

	locales := &found.issues[same].Locales
	for _, locale := range issue.Locales {
		if !slices.Contains(*locales, locale) {
			*locales = append(*locales, locale)
		}
	}
}

func (found *inspection) findings(ctx context.Context) Findings {
	opened := found.openTargets(ctx)
	slices.SortStableFunc(found.issues, func(a, b Issue) int { return cmp.Compare(a.Level, b.Level) })
	return Findings{Issues: append([]Issue{}, found.issues...), Links: opened}
}

func (found *inspection) openTargets(ctx context.Context) []Link {
	addresses := map[string]bool{}
	for _, t := range found.targets {
		addresses[t.Link] = true
	}

	results := links.Visit(ctx, slices.Sorted(maps.Keys(addresses)))
	slices.SortStableFunc(found.targets, func(a, b target) int { return cmp.Compare(a.Link, b.Link) })

	opened := []Link{}
	for _, t := range found.targets {
		result := results[t.Link]
		state, problem := outcome(result)
		link := Link{URL: t.Link, State: state, Status: result.Status}
		if !t.isImage && !slices.Contains(opened, link) {
			opened = append(opened, link)
		}

		issue := t.Issue
		issue.Level = warning
		if problem != "" {
			issue.Text = t.Text + problem
			found.add(issue)
		}

		if t.isImage && result.Size > largeImage {
			issue.Text = fmt.Sprintf("%s is %.1f MB", t.Text, float64(result.Size)/largeImage)
			found.add(issue)
		}
	}

	return opened
}

func outcome(r links.Result) (state, problem string) {
	switch {
	case r.Missing:
		return "broken", " has a domain that does not exist"
	case r.Private:
		return "broken", " has a private address"
	case r.Failed:
		return "broken", " could not be opened"
	case r.Status == 404, r.Status == 410:
		return "broken", fmt.Sprintf(" was not found (status %d)", r.Status)
	case r.Status >= 500 && r.Status < 600:
		return "broken", fmt.Sprintf(" answered with an error (status %d)", r.Status)
	case r.Status >= 200 && r.Status < 400:
		return "working", ""
	}

	return "unknown", ""
}
