package messages

import (
	"context"
	"time"

	"github.com/azuradara/notorgo/internal/db"
)

type Counts struct {
	Queued     int64 `json:"queued"`
	Sent       int64 `json:"sent" example:"1200"`
	Delivered  int64 `json:"delivered" example:"1188"`
	Opened     int64 `json:"opened" example:"540"`
	Clicked    int64 `json:"clicked" example:"96"`
	Bounced    int64 `json:"bounced" example:"10"`
	Complained int64 `json:"complained" doc:"Reported as spam"`
	Failed     int64 `json:"failed"`
	Suppressed int64 `json:"suppressed" doc:"Not sent because of a blocked address or a missing subscription"`
}

type Activity struct {
	At time.Time `json:"at" doc:"Start of the hour or the day"`
	Counts
}

type Stats struct {
	Type       string `json:"type" example:"order_shipped"`
	Channel    string `json:"channel" example:"email"`
	Total      int64  `json:"total" example:"1200"`
	Scheduled  int64  `json:"scheduled"`
	Queued     int64  `json:"queued"`
	Sent       int64  `json:"sent" example:"1200"`
	Delivered  int64  `json:"delivered" example:"1188"`
	Opened     int64  `json:"opened" example:"540"`
	Clicked    int64  `json:"clicked" example:"96"`
	Bounced    int64  `json:"bounced" example:"10"`
	Complained int64  `json:"complained" doc:"Reported as spam"`
	Failed     int64  `json:"failed"`
	Suppressed int64  `json:"suppressed" doc:"Not sent because of a blocked address or a missing subscription"`
	Cancelled  int64  `json:"cancelled"`
}

func (s *Service) Stats(ctx context.Context, days int, source string) ([]Stats, error) {
	rows, err := s.q.MessageStats(ctx, db.MessageStatsParams{
		Since:  time.Now().AddDate(0, 0, -days),
		Source: db.Optional(source),
	})
	return db.Map(rows, err, func(r db.MessageStatsRow) Stats { return Stats(r) })
}

func (s *Service) Activity(ctx context.Context, days int, timezone, source, channel string) ([]Activity, error) {
	unit, since := db.Period(days)
	rows, err := s.q.MessageActivity(ctx, db.MessageActivityParams{
		Unit:     unit,
		Timezone: timezone,
		Source:   db.Optional(source),
		Channel:  db.Optional(channel),
		Since:    since,
	})
	return db.Map(rows, db.Timezone(err), func(r db.MessageActivityRow) Activity {
		return Activity{
			At: r.At,
			Counts: Counts{
				Queued:     r.Queued,
				Sent:       r.Sent,
				Delivered:  r.Delivered,
				Opened:     r.Opened,
				Clicked:    r.Clicked,
				Bounced:    r.Bounced,
				Complained: r.Complained,
				Failed:     r.Failed,
				Suppressed: r.Suppressed,
			},
		}
	})
}
