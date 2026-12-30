package segments

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
)

const searchTimeout = 30 * time.Second

var (
	zeroPrefixed = regexp.MustCompile(`^0+[1-9][0-9]{5,}$`)
	wildcards    = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
)

type Query struct {
	Search     string     `json:"search,omitempty" maxLength:"255" doc:"Parts of the email address, the ID, the phone number or the attributes 'name', 'first_name' and 'last_name'. Every word has to match" example:"ada acme"`
	Conditions *Condition `json:"conditions,omitempty"`
}

type Preview struct {
	Count    int64              `json:"count" doc:"Contacts who match" example:"1240"`
	Contacts []contacts.Contact `json:"contacts" doc:"The first 10 contacts"`
}

func (s *Service) Preview(ctx context.Context, query Query) (Preview, error) {
	where, args, err := s.match(ctx, query)
	if err != nil {
		return Preview{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, searchTimeout)
	defer cancel()
	out := Preview{Contacts: []contacts.Contact{}}
	var ids []int64
	err = s.pool.QueryRow(ctx, `WITH matched AS MATERIALIZED (SELECT c.id FROM contacts c WHERE `+where+`)
		SELECT (SELECT count(*) FROM matched), ARRAY(SELECT id FROM matched ORDER BY id LIMIT 10)`, args...).Scan(&out.Count, &ids)
	if err != nil {
		return out, timedOut(err)
	}

	rows, err := s.q.ContactsByID(ctx, ids)
	out.Contacts, err = db.Try(rows, err, contacts.FromRow)
	return out, err
}

func (s *Service) Search(ctx context.Context, query Query, after string, limit int32) (db.Page[contacts.Contact], error) {
	where, args, err := s.match(ctx, query)
	if err != nil {
		return db.Page[contacts.Contact]{}, err
	}

	if after != "" {
		args = append(args, after)
		where += " AND c.id < (SELECT a.id FROM contacts a WHERE a.external_id = " + Placeholder(len(args)) + ")"
	}

	ctx, cancel := context.WithTimeout(ctx, searchTimeout)
	defer cancel()
	args = append(args, limit+1)
	found, err := s.pool.Query(ctx, "SELECT c.id FROM contacts c WHERE "+where+" ORDER BY c.id DESC LIMIT "+Placeholder(len(args)), args...)
	if err != nil {
		return db.Page[contacts.Contact]{}, timedOut(err)
	}

	ids, err := pgx.CollectRows(found, pgx.RowTo[int64])
	if err != nil {
		return db.Page[contacts.Contact]{}, timedOut(err)
	}

	rows, err := s.q.ContactsByID(ctx, ids)
	slices.Reverse(rows)
	return db.NewPage(rows, err, limit, contacts.FromRow)
}

func (s *Service) match(ctx context.Context, query Query) (string, []any, error) {
	where := "true"
	var args []any
	if query.Conditions != nil {
		var err error
		if where, args, err = s.Compile(ctx, *query.Conditions, Everyone); err != nil {
			return "", nil, err
		}
	}

	where = "(" + where + ")"
	for word := range strings.FieldsSeq(query.Search) {
		if zeroPrefixed.MatchString(word) {
			word = strings.TrimLeft(word, "0")
		}

		args = append(args, "%"+wildcards.Replace(word)+"%")
		where += " AND contact_text(c.email, c.external_id, c.phone, c.attributes) ILIKE " + Placeholder(len(args))
	}

	return where, args, nil
}

func timedOut(err error) error {
	if errors.Is(err, context.DeadlineExceeded) || pgconn.Timeout(err) {
		return huma.Error422UnprocessableEntity("the search took more than 30 seconds")
	}

	return err
}
