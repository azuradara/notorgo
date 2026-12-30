package journeys

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/messages"
)

func (s *Service) Check(ctx context.Context, id string) (messages.Findings, error) {
	row, err := s.q.Journey(ctx, id)
	if err != nil {
		return messages.Findings{}, db.NoRows(err, ErrNotFound)
	}

	d, err := parseDefinition(row.Definition)
	if err != nil {
		return messages.Findings{}, err
	}

	findings, err := s.messages.Review(ctx, d.messageUses())
	if err != nil {
		return findings, err
	}

	warnings, err := s.triggerWarnings(ctx, d)
	for _, text := range warnings {
		findings.Issues = append(findings.Issues, messages.Issue{Level: "warning", Text: text})
	}

	return findings, err
}

func (d Definition) messageUses() []messages.Use {
	var out []messages.Use
	for _, n := range d.nodes() {
		if input, _ := n.message(); input.Template != "" || input.Text != "" {
			out = append(out, d.messageUse(n))
		}
	}

	slices.SortFunc(out, func(a, b messages.Use) int { return cmp.Compare(a.Step, b.Step) })
	return out
}

func (d Definition) messageUse(n node) messages.Use {
	input, _ := n.message()
	out := messages.Use{
		Channel:  input.Channel,
		Template: input.Template,
		Text:     input.Text,
		Topic:    input.Topic,
		Step:     n.ID,
		Data:     input.Data,
		Object:   d.Object,
	}
	if d.Trigger.Event != nil {
		out.Event = d.Trigger.Event.Name
	}

	return out
}

func (s *Service) triggerWarnings(ctx context.Context, d Definition) ([]string, error) {
	var out []string
	match := d.Trigger.Match
	if d.Object != "" && match != nil && match.Existing && d.Trigger.Conditions != nil {
		total, highest, err := s.countExisting(ctx, d)
		if err != nil {
			return out, err
		}

		if highest > 1 {
			out = append(out, fmt.Sprintf("Up to %d runs start after the publish. One contact can get %d of them", total, highest))
		}
	}

	if d.Trigger.Event == nil {
		return out, nil
	}

	seen, err := s.q.EventSeen(ctx, d.Trigger.Event.Name)
	if err == nil && !seen {
		out = append(out, "The event "+d.Trigger.Event.Name+" was never received")
	}

	return out, err
}

func (s *Service) countExisting(ctx context.Context, d Definition) (total, highestPerContact int64, err error) {
	from, args, scope := d.audience(nil)
	where, args, err := s.segments.Compile(ctx, *d.Trigger.Conditions, scope, args...)
	if _, refused := errors.AsType[huma.StatusError](err); refused {
		return 0, 0, nil
	}

	if err != nil {
		return 0, 0, err
	}

	query := "SELECT coalesce(sum(x.runs), 0)::bigint, coalesce(max(x.runs), 0) FROM (SELECT count(*) AS runs FROM " + from + " WHERE " + where + " GROUP BY c.id) x"
	err = s.pool.QueryRow(ctx, query, args...).Scan(&total, &highestPerContact)
	return total, highestPerContact, err
}
