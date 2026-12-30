package segments

import (
	"context"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/db"
)

func (s *Service) Where(ctx context.Context, name string) (string, []any, error) {
	segment, err := s.Get(ctx, name)
	if err != nil {
		return "", nil, err
	}

	if segment.Conditions == nil {
		return s.Compile(ctx, Condition{Segment: name}, Everyone)
	}

	return s.Compile(ctx, *segment.Conditions, Everyone)
}

func (s *Service) Matches(ctx context.Context, contactID int64, objectID *int64, c Condition) (bool, error) {
	from := "contacts c"
	args := []any{contactID}
	scope := Contact
	if objectID != nil {
		from += " JOIN relationships l ON l.contact_id = c.id JOIN objects o ON o.id = l.object_id AND o.id = $2"
		args = append(args, *objectID)
		scope = Pair
	}

	where, args, err := s.Compile(ctx, c, scope, args...)
	if err != nil {
		return false, err
	}

	var ok bool
	err = s.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM "+from+" WHERE c.id = $1 AND "+where+")", args...).Scan(&ok)
	return ok, err
}

func (s *Service) Compile(ctx context.Context, c Condition, scope Scope, args ...any) (string, []any, error) {
	return s.compile(ctx, c, scope, nil, args)
}

func (s *Service) compile(
	ctx context.Context, c Condition, scope Scope, parents []string, args []any,
) (string, []any, error) {
	resolved, err := s.resolve(ctx, c, parents)
	if err != nil {
		return "", nil, err
	}

	builder := compiler{args: args, scope: scope}
	sql, err := builder.condition(resolved, 1)
	if err != nil {
		return "", nil, huma.Error422UnprocessableEntity(err.Error())
	}

	return sql, builder.args, nil
}

func (s *Service) resolve(ctx context.Context, c Condition, parents []string) (Condition, error) {
	if c.Segment != "" {
		if err := s.resolveSegment(ctx, &c, parents); err != nil {
			return c, err
		}
	}

	if c.Not != nil {
		not, err := s.resolve(ctx, *c.Not, parents)
		if err != nil {
			return c, err
		}

		c.Not = &not
	}

	var err error
	if c.And, err = s.resolveAll(ctx, c.And, parents); err != nil {
		return c, err
	}

	c.Or, err = s.resolveAll(ctx, c.Or, parents)
	return c, err
}

func (s *Service) resolveAll(ctx context.Context, conditions []Condition, parents []string) ([]Condition, error) {
	out := make([]Condition, len(conditions))
	for i, c := range conditions {
		var err error
		if out[i], err = s.resolve(ctx, c, parents); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (s *Service) resolveSegment(ctx context.Context, c *Condition, parents []string) error {
	if slices.Contains(parents, c.Segment) {
		return huma.Error422UnprocessableEntity("the segment " + c.Segment + " contains itself")
	}

	row, err := s.q.Segment(ctx, c.Segment)
	if err != nil {
		return db.NoRows(err, huma.Error422UnprocessableEntity("unknown segment "+c.Segment))
	}

	if row.Conditions == nil {
		c.manual = &row.ID
		return nil
	}

	segment, err := fromRow(row)
	if err != nil {
		return err
	}

	conditions, err := s.resolve(ctx, *segment.Conditions, append(slices.Clone(parents), c.Segment))
	if err != nil {
		return err
	}

	c.saved = &conditions
	return nil
}
