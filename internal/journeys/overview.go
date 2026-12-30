package journeys

import (
	"context"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/messages"
)

type Trend struct {
	ID        string  `json:"id" doc:"The ID of the journey" example:"019b1c1e-7d2a-7c1e-9b51-2f6f0c9d3a10"`
	Entries   []int64 `json:"entries" doc:"Contacts who entered in each hour or day, from the oldest to the newest" example:"[31,42,38,45]"`
	Active    int64   `json:"active" doc:"Contacts who are in the journey now" example:"85"`
	Converted int64   `json:"converted" doc:"Contacts who entered in the period and reached the goal" example:"52"`
	Sent      int64   `json:"sent" example:"310"`
	Delivered int64   `json:"delivered" example:"306"`
	Opened    int64   `json:"opened" example:"170"`
	Clicked   int64   `json:"clicked" example:"44"`
}

func (s *Service) Activity(ctx context.Context, days int, timezone string) ([]Trend, error) {
	unit, since := db.Period(days)
	rows, err := s.q.JourneyActivity(ctx, db.JourneyActivityParams{Unit: unit, Timezone: timezone, Since: since})
	return db.Map(rows, db.Timezone(err), func(r db.JourneyActivityRow) Trend {
		return Trend{
			ID:        r.ID,
			Entries:   r.Entries,
			Active:    r.Active,
			Converted: r.Converted,
			Sent:      r.Sent,
			Delivered: r.Delivered,
			Opened:    r.Opened,
			Clicked:   r.Clicked,
		}
	})
}

type Overview struct {
	Journey
	Runs  RunCounts             `json:"runs"`
	Steps map[string]StepCounts `json:"steps" doc:"By step ID, for all versions together" example:"{\"welcome\":{\"entered\":1240,\"waiting\":0,\"errors\":0,\"skipped\":0}}"`
}

type RunCounts struct {
	Entered   int64 `json:"entered" example:"1240"`
	Active    int64 `json:"active" example:"85"`
	Completed int64 `json:"completed" example:"1100"`
	Exited    int64 `json:"exited" doc:"Runs that ended because of the exit conditions or a removed relationship" example:"55"`
	Cancelled int64 `json:"cancelled"`
	Converted int64 `json:"converted" doc:"Contacts who reached the goal" example:"410"`
}

type StepCounts struct {
	Entered  int64            `json:"entered" example:"1240"`
	Waiting  int64            `json:"waiting" doc:"Contacts who are at this step now" example:"85"`
	Errors   int64            `json:"errors" doc:"Steps that failed, e.g. an email to a contact without an address"`
	Skipped  int64            `json:"skipped" doc:"Contacts who did not match 'only_if', or whose address got the message through another contact"`
	Paths    map[string]int64 `json:"paths,omitempty" doc:"How many contacts took each path, by path ID. The ID is 'else' for the path of 'else'"`
	Messages *messages.Counts `json:"messages,omitempty"`
}

func (c *StepCounts) add(row db.StepStatsRow) {
	c.Entered += row.Entered
	c.Waiting += row.Waiting
	c.Errors += row.Errors
	switch row.Outcome {
	case "":
	case skipped:
		c.Skipped = row.Entered
	default:
		if c.Paths == nil {
			c.Paths = map[string]int64{}
		}

		c.Paths[row.Outcome] = row.Entered
	}
}

func (s *Service) Get(ctx context.Context, id string) (Overview, error) {
	row, err := s.q.Journey(ctx, id)
	if err != nil {
		return Overview{}, db.NoRows(err, ErrNotFound)
	}

	journey, err := fromRow(row)
	if err != nil {
		return Overview{}, err
	}

	runs, err := s.q.RunStats(ctx, id)
	if err != nil {
		return Overview{}, err
	}

	steps, err := s.stepCounts(ctx, id)
	return Overview{Journey: journey, Runs: RunCounts(runs), Steps: steps}, err
}

func (s *Service) stepCounts(ctx context.Context, id string) (map[string]StepCounts, error) {
	stats, err := s.q.StepStats(ctx, id)
	if err != nil {
		return nil, err
	}

	out := map[string]StepCounts{}
	for _, row := range stats {
		counts := out[row.Step]
		counts.add(row)
		out[row.Step] = counts
	}

	sent, err := s.q.JourneyMessageStats(ctx, id)
	if err != nil {
		return nil, err
	}

	for _, row := range sent {
		counts := out[row.Step]
		counts.Messages = &messages.Counts{
			Queued:     row.Queued,
			Sent:       row.Sent,
			Delivered:  row.Delivered,
			Opened:     row.Opened,
			Clicked:    row.Clicked,
			Bounced:    row.Bounced,
			Complained: row.Complained,
			Failed:     row.Failed,
			Suppressed: row.Suppressed,
		}
		out[row.Step] = counts
	}

	return out, nil
}
