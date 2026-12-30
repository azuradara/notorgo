package broadcasts

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/segments"
)

const countTimeout = 30 * time.Second

func (s *Service) audience(ctx context.Context, b db.Broadcast) (string, []any, error) {
	where, args, err := s.segments.Where(ctx, b.Segment)
	if err != nil {
		return "", nil, err
	}

	args = append(args, b.Topic, b.Channel)
	topicArg := segments.Placeholder(len(args) - 1)
	channelArg := segments.Placeholder(len(args))
	channel := s.channels[b.Channel]
	column := channel.contactColumn
	return `SELECT DISTINCT ON (` + column + `) c.id
		FROM contacts c
		JOIN topics t ON t.name = ` + topicArg + `
		LEFT JOIN subscriptions s ON s.contact_id = c.id AND s.channel = ` + channelArg + ` AND s.topic = t.name
		WHERE ` + column + ` IS NOT NULL AND coalesce(s.subscribed, t.subscribed) AND NOT EXISTS (
			SELECT 1 FROM contacts o LEFT JOIN subscriptions x ON x.contact_id = o.id AND x.channel = ` + channelArg + ` AND x.topic = ` + topicArg + `
			WHERE o.` + strings.TrimPrefix(column, "c.") + ` = ` + column + ` AND (o.unsubscribed_at IS NOT NULL OR x.subscribed = false)
		) AND ` + channel.reachable + ` AND ` + where + `
		ORDER BY ` + column + `, c.id`, args, nil
}

func (s *Service) countAudience(ctx context.Context, b db.Broadcast) (recipients int64, firstContact *int64, err error) {
	query, args, err := s.audience(ctx, b)
	if err != nil {
		return 0, nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, countTimeout)
	defer cancel()

	row := s.pool.QueryRow(ctx, "SELECT count(*), min(id) FROM ("+query+") a", args...)
	err = row.Scan(&recipients, &firstContact)
	if errors.Is(err, context.DeadlineExceeded) || pgconn.Timeout(err) {
		return 0, nil, huma.Error422UnprocessableEntity("the audience took more than 30 seconds to count")
	}

	return recipients, firstContact, err
}
