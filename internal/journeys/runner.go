package journeys

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/segments"
	"github.com/azuradara/notorgo/internal/templates"
)

const Queue = "journeys"

type Advance struct {
	RunID string `json:"run_id"`
}

func (Advance) Kind() string { return "advance_journey" }

func (Advance) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: Queue} }

type Runner struct {
	river.WorkerDefaults[Advance]
	pool      *pgxpool.Pool
	q         *db.Queries
	segments  *segments.Service
	messages  *messages.Service
	contacts  *contacts.Service
	templates *templates.Service
}

func NewRunner(
	pool *pgxpool.Pool,
	segmentsSvc *segments.Service,
	messagesSvc *messages.Service,
	contactsSvc *contacts.Service,
	templatesSvc *templates.Service,
) *Runner {
	return &Runner{
		pool:      pool,
		q:         db.New(pool),
		segments:  segmentsSvc,
		messages:  messagesSvc,
		contacts:  contactsSvc,
		templates: templatesSvc,
	}
}

func (r *Runner) Work(ctx context.Context, job *river.Job[Advance]) error {
	for {
		s, err := r.load(ctx, job.Args.RunID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}

		if err != nil {
			return err
		}

		if err := r.convert(ctx, s); err != nil {
			return err
		}

		if s.JourneyRun.Status != active {
			return nil
		}

		d, err := r.decide(ctx, s)
		if err != nil {
			return err
		}

		if d.wakeAt.IsZero() {
			if err := r.apply(ctx, s, d); err != nil {
				return err
			}

			continue
		}

		if timer := s.JourneyRun.WakeAt; timer != nil && !d.wakeAt.After(*timer) {
			return waitForTimer(job, *timer)
		}

		if err := r.sleep(ctx, s, d.wakeAt); err != nil {
			return err
		}
	}
}

func waitForTimer(job *river.Job[Advance], timer time.Time) error {
	if job.ScheduledAt.Before(timer) {
		return nil
	}

	return river.JobSnooze(max(time.Until(timer), 0))
}

type runState struct {
	db.RunRow
	definition   Definition
	step         node
	contact      map[string]any
	event        map[string]any
	object       templates.Record
	relationship templates.Record
}

func (r *Runner) load(ctx context.Context, id string) (runState, error) {
	row, err := r.q.Run(ctx, id)
	if err != nil {
		return runState{}, err
	}

	s := runState{RunRow: row}
	if s.definition, err = parseDefinition(row.Definition); err != nil {
		return s, err
	}

	if row.JourneyRun.Step != nil {
		s.step = s.definition.nodes()[*row.JourneyRun.Step]
	}

	if s.contact, err = contacts.Variables(row.Contact); err != nil {
		return s, err
	}

	if err := json.Unmarshal(row.EventData, &s.event); err != nil {
		return s, err
	}

	if err := json.Unmarshal(row.ObjectAttributes, &s.object); err != nil {
		return s, err
	}

	if row.Object != nil {
		s.object["id"] = *row.Object
	}

	err = json.Unmarshal(row.Relationship, &s.relationship)
	return s, err
}

func (s runState) variables() map[string]any {
	out := map[string]any{"contact": s.contact, "event": s.event}
	if s.definition.Object != "" {
		out[s.definition.Object] = s.object
		out["relationship"] = s.relationship
	}

	return out
}

func (r *Runner) convert(ctx context.Context, s runState) error {
	goal := s.definition.Goal
	if goal == nil || s.JourneyRun.ConvertedAt != nil || !s.JourneyRun.GoalOpen {
		return nil
	}

	since := s.JourneyRun.EnteredAt
	if s.JourneyRun.LastSentAt != nil {
		since = *s.JourneyRun.LastSentAt
	}

	if !goal.needsEngagement() && time.Since(since) > time.Duration(goal.days())*24*time.Hour {
		return nil
	}

	ok, err := r.matches(ctx, s, goal.condition())
	if err != nil || !ok {
		return err
	}

	return r.q.ConvertRun(ctx, s.JourneyRun.ID)
}

func (r *Runner) matches(ctx context.Context, s runState, c segments.Condition) (bool, error) {
	where, args, err := r.segments.Compile(ctx, c, segments.Run, s.JourneyRun.ID)
	if err != nil {
		return false, err
	}

	var ok bool
	err = r.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM "+runTables+" WHERE r.id = $1 AND "+where+")", args...).Scan(&ok)
	return ok, err
}

func (r *Runner) apply(ctx context.Context, s runState, d decision) error {
	run := s.JourneyRun
	jobs := river.ClientFromContext[pgx.Tx](ctx)
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if d.message != nil {
			held, taken, err := s.checkRecipient(ctx, q, d.message)
			if err != nil || held {
				return err
			}

			if taken {
				d.message = nil
				d.outcome = skipped
			}
		}

		moved, err := q.MoveRun(ctx, moveParams(run, d))
		if err != nil || moved == 0 {
			return err
		}

		if err := q.LeaveStep(ctx, db.LeaveStepParams{
			RunID:   run.ID,
			Step:    *run.Step,
			Error:   db.Optional(d.failure),
			Outcome: db.Optional(d.outcome),
		}); err != nil {
			return err
		}

		if d.message != nil {
			if _, err := d.message.Create(ctx, tx, jobs); err != nil {
				return err
			}
		}

		if d.webhook != nil {
			if _, err := jobs.InsertTx(ctx, tx, *d.webhook, nil); err != nil {
				return err
			}
		}

		if d.next == "" {
			return nil
		}

		return q.EnterStep(ctx, db.EnterStepParams{RunID: run.ID, Step: d.next, JourneyID: run.JourneyID})
	})
}

func moveParams(run db.JourneyRun, d decision) db.MoveRunParams {
	params := db.MoveRunParams{
		ID:         run.ID,
		Step:       *run.Step,
		Next:       db.Optional(d.next),
		Status:     active,
		ExitReason: db.Optional(d.exitReason),
	}
	switch {
	case d.exitReason != "":
		params.Status = exited
	case d.next == "":
		params.Status = completed
	}

	if d.message != nil {
		params.SentAt = new(time.Now())
	}

	return params
}

func (s runState) checkRecipient(
	ctx context.Context, q *db.Queries, message *messages.Prepared,
) (held, taken bool, err error) {
	if input, _ := s.step.message(); input.Topic == "" {
		return false, false, nil
	}

	if err := q.LockContact(ctx, s.JourneyRun.ContactID); err != nil {
		return false, false, err
	}

	heldUntil, err := s.heldUntil(ctx, q)
	if err != nil || !heldUntil.IsZero() {
		return true, false, err
	}

	taken, err = s.addressTaken(ctx, q, message.Address())
	return false, taken, err
}

func (s runState) addressTaken(ctx context.Context, q *db.Queries, address string) (bool, error) {
	var since time.Time
	switch s.definition.frequency() {
	case always:
		return false, nil
	case interval:
		since = time.Now().AddDate(0, 0, -s.definition.Frequency.Days)
	}

	run := s.JourneyRun
	if err := q.LockJourneyAddress(ctx, db.LockJourneyAddressParams{
		JourneyID: run.JourneyID,
		Step:      *run.Step,
		Address:   address,
	}); err != nil {
		return false, err
	}

	return q.ReachedByOther(ctx, db.ReachedByOtherParams{
		Address:   address,
		JourneyID: run.JourneyID,
		Step:      *run.Step,
		ContactID: run.ContactID,
		ObjectID:  run.ObjectID,
		Since:     since,
	})
}

func (r *Runner) sleep(ctx context.Context, s runState, until time.Time) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		updated, err := r.q.WithTx(tx).SleepRun(ctx, db.SleepRunParams{
			ID:     s.JourneyRun.ID,
			Step:   *s.JourneyRun.Step,
			WakeAt: until,
			Was:    s.JourneyRun.WakeAt,
		})
		if err != nil || updated == 0 {
			return err
		}

		_, err = river.ClientFromContext[pgx.Tx](ctx).InsertTx(ctx, tx, Advance{s.JourneyRun.ID}, &river.InsertOpts{ScheduledAt: until})
		return err
	})
}
