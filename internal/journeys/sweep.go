package journeys

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/segments"
)

type Sweep struct {
	JourneyID string `json:"journey_id"`
}

func (Sweep) Kind() string { return "sweep_journeys" }

func (Sweep) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue: Queue,
		UniqueOpts: river.UniqueOpts{
			ByArgs: true,
			ByState: []rivertype.JobState{
				rivertype.JobStateAvailable,
				rivertype.JobStatePending,
				rivertype.JobStateRunning,
				rivertype.JobStateScheduled,
				rivertype.JobStateRetryable,
			},
		},
	}
}

type Sweeper struct {
	river.WorkerDefaults[Sweep]
	pool     *pgxpool.Pool
	q        *db.Queries
	segments *segments.Service
}

func NewSweeper(pool *pgxpool.Pool, segmentsSvc *segments.Service) *Sweeper {
	return &Sweeper{pool: pool, q: db.New(pool), segments: segmentsSvc}
}

func (*Sweeper) Timeout(*river.Job[Sweep]) time.Duration { return 10 * time.Minute }

func (w *Sweeper) Work(ctx context.Context, job *river.Job[Sweep]) error {
	if job.Args.JourneyID == "" {
		return w.enqueueSweeps(ctx)
	}

	journey, err := w.q.Journey(ctx, job.Args.JourneyID)
	if err != nil {
		return err
	}

	if journey.Status == active {
		if err := w.startRuns(ctx, journey); err != nil {
			return err
		}
	}

	versions, err := w.q.OpenVersions(ctx, db.OpenVersionsParams{JourneyID: journey.ID, GoalDays: maxGoalDays})
	if err != nil {
		return err
	}

	for _, version := range versions {
		if err := w.checkRuns(ctx, version); err != nil {
			return err
		}
	}

	return nil
}

func (w *Sweeper) enqueueSweeps(ctx context.Context) error {
	ids, err := w.q.JourneysToSweep(ctx)
	if err != nil || len(ids) == 0 {
		return err
	}

	jobs := make([]river.InsertManyParams, len(ids))
	for i, id := range ids {
		jobs[i] = river.InsertManyParams{Args: Sweep{id}}
	}

	_, err = river.ClientFromContext[pgx.Tx](ctx).InsertMany(ctx, jobs)
	return err
}

func (w *Sweeper) startRuns(ctx context.Context, journey db.Journey) error {
	version, err := w.q.JourneyVersion(ctx, db.JourneyVersionParams{JourneyID: journey.ID, Version: *journey.Version})
	if err != nil {
		return err
	}

	d, err := parseDefinition(version.Definition)
	if err != nil {
		return err
	}

	if d.Trigger.Event != nil {
		return nil
	}

	return pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		q := w.q.WithTx(tx)
		if _, err := q.LockActiveJourney(ctx, db.LockActiveJourneyParams{ID: journey.ID, Version: journey.Version}); err != nil {
			return db.NoRows(err, nil)
		}

		entries, err := w.newEntries(ctx, tx, journey, d)
		if err != nil || len(entries) == 0 {
			return err
		}

		created, err := q.CreateRuns(ctx, createRunsParams(version, d, entries))
		if err != nil {
			return err
		}

		if err := closeReachedGoals(ctx, tx, w.segments, d, created); err != nil {
			return err
		}

		return advanceAll(ctx, tx, created)
	})
}

func (w *Sweeper) newEntries(ctx context.Context, tx pgx.Tx, journey db.Journey, d Definition) ([]entry, error) {
	if d.Trigger.Match != nil {
		return newMatches(ctx, tx, w.segments, journey.ID, d)
	}

	return dueDates(ctx, tx, w.segments, journey, d)
}

func createRunsParams(version db.JourneyVersion, d Definition, entries []entry) db.CreateRunsParams {
	params := db.CreateRunsParams{
		JourneyID: version.JourneyID,
		Version:   version.Version,
		Step:      d.Steps[0].ID,
		Once:      d.frequency() == once,
	}
	if d.frequency() == interval {
		params.Days = int32(d.Frequency.Days)
	}

	for _, e := range entries {
		params.ContactIds = append(params.ContactIds, e.ContactID)
		if e.ObjectID != nil {
			params.ObjectIds = append(params.ObjectIds, *e.ObjectID)
		}
	}

	return params
}

func (w *Sweeper) checkRuns(ctx context.Context, version db.JourneyVersion) error {
	d, err := parseDefinition(version.Definition)
	if err != nil {
		return err
	}

	wake, args, err := w.wakeCondition(ctx, version, d)
	if err != nil {
		return err
	}

	return pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		if wake != "" {
			rows, _ := tx.Query(ctx, "SELECT r.id::text FROM "+runTables+" WHERE r.journey_id = $1 AND r.version = $2 AND r.status = 'active' AND ("+wake+")", args...)
			ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
			if err != nil {
				return err
			}

			if err := advanceAll(ctx, tx, ids); err != nil {
				return err
			}
		}

		return w.convertRuns(ctx, tx, version, d)
	})
}

func (w *Sweeper) wakeCondition(ctx context.Context, version db.JourneyVersion, d Definition) (string, []any, error) {
	var parts []string
	args := []any{version.JourneyID, version.Version}
	if d.Exit != nil && !onlyEvents(*d.Exit) {
		var exit string
		var err error
		exit, args, err = w.segments.Compile(ctx, sinceStart(*d.Exit), segments.Run, args...)
		if err != nil {
			return "", nil, err
		}

		parts = append(parts, exit)
	}

	if d.Object != "" {
		parts = append(parts, "l.contact_id IS NULL")
	}

	for _, n := range d.nodes() {
		if n.WaitUntil == nil || onlyEvents(anyOf(n.WaitUntil.Paths)) {
			continue
		}

		args = append(args, n.ID)
		atStep := "r.wake_at IS NOT NULL AND r.step = " + segments.Placeholder(len(args)) + "::text"
		var path string
		var err error
		path, args, err = w.segments.Compile(ctx, anyOf(n.WaitUntil.Paths), segments.Run, args...)
		if err != nil {
			return "", nil, err
		}

		parts = append(parts, atStep+" AND "+path)
	}

	return strings.Join(parts, " OR "), args, nil
}

func (w *Sweeper) convertRuns(ctx context.Context, tx pgx.Tx, version db.JourneyVersion, d Definition) error {
	if d.Goal == nil || onlyEvents(d.Goal.Conditions) && !d.Goal.needsEngagement() {
		return nil
	}

	since := "coalesce(r.last_sent_at, r.entered_at)"
	days := d.Goal.days()
	if d.Goal.needsEngagement() {
		since = "coalesce(r.finished_at, now())"
		days = maxGoalDays
	}

	where, args, err := w.segments.With(tx).Compile(
		ctx, d.Goal.condition(), segments.Run, version.JourneyID, version.Version, days,
	)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, "UPDATE journey_runs SET converted_at = now() WHERE id IN (SELECT r.id FROM "+runTables+
		" WHERE r.journey_id = $1 AND r.version = $2 AND r.converted_at IS NULL AND r.goal_open AND "+since+" > now() - make_interval(days => $3::int) AND "+where+")", args...)
	return err
}

func advanceAll(ctx context.Context, tx pgx.Tx, runIDs []string) error {
	for chunk := range slices.Chunk(runIDs, 5000) {
		jobs := make([]river.InsertManyParams, len(chunk))
		for i, id := range chunk {
			jobs[i] = river.InsertManyParams{Args: Advance{id}, InsertOpts: &river.InsertOpts{Priority: 3}}
		}

		if _, err := river.ClientFromContext[pgx.Tx](ctx).InsertManyFastTx(ctx, tx, jobs); err != nil {
			return err
		}
	}

	return nil
}
