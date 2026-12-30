package broadcasts

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/messages"
)

func (s *Service) Send(ctx context.Context, id string, at *time.Time) (Broadcast, error) {
	if at == nil {
		at = new(time.Now())
	}

	b, err := s.find(ctx, id)
	if err != nil {
		return Broadcast{}, err
	}

	use, err := templateUse(b)
	if err != nil {
		return Broadcast{}, err
	}

	if err := s.messages.CheckUse(ctx, use); err != nil {
		return Broadcast{}, err
	}

	if checkLimit := s.channels[b.Channel].checkLimit; checkLimit != nil {
		recipients, _, err := s.countAudience(ctx, b)
		if err != nil {
			return Broadcast{}, err
		}

		sendsNow := !at.After(time.Now())
		if err := checkLimit(ctx, s.q, recipients, sendsNow); err != nil {
			return Broadcast{}, err
		}
	}

	return s.move(ctx, id, scheduled, at, draft)
}

func (s *Service) Check(ctx context.Context, id string) (messages.Findings, error) {
	b, err := s.find(ctx, id)
	if err != nil {
		return messages.Findings{}, err
	}

	use, err := templateUse(b)
	if err != nil {
		return messages.Findings{}, err
	}

	findings, err := s.messages.Review(ctx, []messages.Use{use})
	if err != nil {
		return messages.Findings{}, err
	}

	if len(findings.Issues) == 0 {
		issues, err := s.limitIssues(ctx, b)
		if err != nil {
			return messages.Findings{}, err
		}

		findings.Issues = append(findings.Issues, issues...)
	}

	same, err := s.q.SameBroadcasts(ctx, db.SameBroadcastsParams{
		ID:       b.ID,
		Channel:  b.Channel,
		Template: b.Template,
		Segment:  b.Segment,
	})
	if err != nil {
		return messages.Findings{}, err
	}

	for _, name := range same {
		findings.Issues = append(findings.Issues, messages.Issue{
			Level: "warning",
			Text:  "The broadcast \"" + name + "\" has the same template and segment",
		})
	}

	return findings, nil
}

func (s *Service) limitIssues(ctx context.Context, b db.Broadcast) ([]messages.Issue, error) {
	checkLimit := s.channels[b.Channel].checkLimit
	if checkLimit == nil {
		return nil, nil
	}

	recipients, _, err := s.countAudience(ctx, b)
	if err != nil {
		return nil, err
	}

	for _, check := range []struct {
		level    string
		sendsNow bool
	}{{"error", false}, {"warning", true}} {
		err := checkLimit(ctx, s.q, recipients, check.sendsNow)
		if refused, ok := errors.AsType[huma.StatusError](err); ok {
			return []messages.Issue{{Level: check.level, Text: refused.Error()}}, nil
		}

		if err != nil {
			return nil, err
		}
	}

	return nil, nil
}

func templateUse(b db.Broadcast) (messages.Use, error) {
	use := messages.Use{Channel: b.Channel, Template: b.Template, Topic: b.Topic}
	err := json.Unmarshal(b.Data, &use.Data)
	return use, err
}

func (s *Service) Pause(ctx context.Context, id string) (Broadcast, error) {
	return s.move(ctx, id, paused, nil, sending)
}

func (s *Service) Resume(ctx context.Context, id string) (Broadcast, error) {
	return s.move(ctx, id, sending, nil, paused)
}

func (s *Service) Cancel(ctx context.Context, id string) (Broadcast, error) {
	b, err := s.move(ctx, id, draft, nil, scheduled)
	if refused, ok := errors.AsType[huma.StatusError](err); ok && refused.GetStatus() == http.StatusConflict {
		return s.move(ctx, id, cancelled, nil, sending, paused)
	}

	return b, err
}

func (s *Service) move(ctx context.Context, id, status string, sendAt *time.Time, from ...string) (Broadcast, error) {
	var b db.Broadcast
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		params := db.MoveBroadcastParams{ID: id, Status: status, SendAt: sendAt, FromStatus: from}
		if status != draft && status != paused {
			opts := &river.InsertOpts{}
			if sendAt != nil {
				opts.ScheduledAt = *sendAt
			}

			inserted, err := s.jobs.InsertTx(ctx, tx, Feed{BroadcastID: id}, opts)
			if err != nil {
				return err
			}

			params.JobID = &inserted.Job.ID
		}

		var err error
		b, err = s.q.WithTx(tx).MoveBroadcast(ctx, params)
		return err
	})
	if err != nil {
		return Broadcast{}, s.explainNoRows(ctx, id, err)
	}

	return toBroadcast(b)
}
