package imports

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
)

const (
	Queue = "imports"

	statusChecking  = "checking"
	statusImporting = "importing"

	maxRunTime = 15 * time.Second
	batchSize  = 500
)

type Job struct {
	ImportID string `json:"import_id"`
}

func (Job) Kind() string { return "import" }

func (Job) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: Queue, MaxAttempts: 5} }

type Worker struct {
	river.WorkerDefaults[Job]
	*Service
}

func (*Worker) Timeout(*river.Job[Job]) time.Duration { return 5 * time.Minute }

func (w *Worker) Work(ctx context.Context, job *river.Job[Job]) error {
	row, err := w.q.FindImport(ctx, job.Args.ImportID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	if row.Status != statusChecking && row.Status != statusImporting {
		return nil
	}

	finished, err := w.run(ctx, row)
	if err != nil {
		return w.noteFailure(ctx, job, err)
	}

	if !finished {
		return river.JobSnooze(0)
	}

	return w.q.EndImport(ctx, row.ID)
}

func (w *Worker) noteFailure(ctx context.Context, job *river.Job[Job], cause error) error {
	_, refused := errors.AsType[huma.StatusError](cause)
	err := w.q.NoteImport(context.WithoutCancel(ctx), db.NoteImportParams{
		ID:     job.Args.ImportID,
		Error:  cause.Error(),
		Failed: refused || job.Attempt >= job.MaxAttempts,
	})
	if refused {
		return err
	}

	return errors.Join(cause, err)
}

func (w *Worker) run(ctx context.Context, row db.Import) (finished bool, err error) {
	in, err := body(row)
	if err != nil {
		return false, err
	}

	f, err := w.load(ctx, row)
	if err != nil {
		return false, err
	}

	segmentID, err := w.segmentID(ctx, row)
	if err != nil {
		return false, err
	}

	idColumn := slices.IndexFunc(in.Columns, func(c Column) bool { return c.Attribute == idAttribute })
	deadline := time.Now().Add(maxRunTime)
	seen := make(map[string]bool, row.Total)
	entries := make([]entry, 0, batchSize)
	position := int32(0)
	for l, err := range f.lines() {
		if err != nil {
			return false, err
		}

		position++
		contactID := l.cells[idColumn]
		repeated := seen[contactID]
		seen[contactID] = true
		if position <= row.Done {
			continue
		}

		e := newEntry(l, contactID, in.Columns)
		if e.refusal == "" && repeated {
			e.refusal = "the ID is also in an earlier row"
		}

		entries = append(entries, e)
		if len(entries) < batchSize {
			continue
		}

		if err := w.saveBatch(ctx, row, segmentID, entries); err != nil {
			return false, err
		}

		entries = entries[:0]
		if time.Now().After(deadline) {
			return false, nil
		}
	}

	if err := w.saveBatch(ctx, row, segmentID, entries); err != nil {
		return false, err
	}

	return true, nil
}

func (w *Worker) segmentID(ctx context.Context, row db.Import) (*int64, error) {
	if row.Status != statusImporting || row.Segment == nil {
		return nil, nil
	}

	id, err := w.segments.Manual(ctx, *row.Segment)
	if err != nil {
		return nil, err
	}

	return &id, nil
}

type entry struct {
	row     int
	ref     contacts.Ref
	refusal string
}

func newEntry(l line, contactID string, columns []Column) entry {
	e := entry{row: l.number, ref: contacts.Ref{ID: contactID, Attributes: map[string]any{}}}
	if contactID == "" {
		e.refusal = "the ID is empty"
		return e
	}

	if utf8.RuneCountInString(contactID) > 255 {
		e.refusal = "the ID is longer than 255 characters"
		return e
	}

	if !isBlank(l.cells[len(columns):]) {
		e.refusal = "the row has more cells than the first row"
		return e
	}

	for i, c := range columns {
		if c.Attribute != "" && c.Attribute != idAttribute && l.cells[i] != "" {
			e.ref.Attributes[c.Attribute] = c.value(l.cells[i])
		}
	}

	if err := e.ref.Normalize(); err != nil {
		e.refusal = err.Error()
	}

	return e
}

func (w *Worker) saveBatch(ctx context.Context, row db.Import, segmentID *int64, entries []entry) error {
	if len(entries) == 0 {
		return nil
	}

	slices.SortStableFunc(entries, func(a, b entry) int { return strings.Compare(a.ref.ID, b.ref.ID) })
	return pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		q := w.q.WithTx(tx)
		known, err := knownContacts(ctx, q, entries)
		if err != nil {
			return err
		}

		progress := db.AdvanceImportParams{ID: row.ID, Done: int32(len(entries))}
		refusals := db.AddRefusalsParams{ImportID: row.ID}
		var saved []int64
		for _, e := range entries {
			exists := known[e.ref.ID]
			if e.refusal == "" && !exists && !row.CreateContacts {
				e.refusal = "no contact has this ID"
			}

			if e.refusal != "" {
				refusals.Rows = append(refusals.Rows, int32(e.row))
				refusals.Reasons = append(refusals.Reasons, e.refusal)
				progress.Refused++
				continue
			}

			if exists {
				progress.Updated++
			} else {
				progress.Created++
			}

			if row.Status != statusImporting {
				continue
			}

			c, err := contacts.Save(ctx, q, e.ref)
			if err != nil {
				return err
			}

			saved = append(saved, c.ID)
		}

		if segmentID != nil {
			err := q.AddSegmentContacts(ctx, db.AddSegmentContactsParams{Segment: *segmentID, Contacts: saved})
			if err != nil {
				return err
			}
		}

		if err := q.AddRefusals(ctx, refusals); err != nil {
			return err
		}

		return q.AdvanceImport(ctx, progress)
	})
}

func knownContacts(ctx context.Context, q *db.Queries, entries []entry) (map[string]bool, error) {
	ids := make([]string, len(entries))
	for i, e := range entries {
		ids[i] = e.ref.ID
	}

	found, err := q.KnownContacts(ctx, ids)
	if err != nil {
		return nil, err
	}

	known := make(map[string]bool, len(found))
	for _, id := range found {
		known[id] = true
	}

	return known, nil
}

type Purge struct{}

func (Purge) Kind() string { return "purge_imports" }

type Purger struct {
	river.WorkerDefaults[Purge]
	*Service
}

func (p *Purger) Work(ctx context.Context, _ *river.Job[Purge]) error {
	rows, err := p.q.ExpiredImports(ctx)
	if err != nil {
		return err
	}

	for _, r := range rows {
		if err := p.images.Remove(ctx, r.Key); err != nil {
			return err
		}

		if err := p.q.DeleteUnfinishedImport(ctx, r.ID); err != nil {
			return err
		}

		if err := p.q.DeleteRefusals(ctx, r.ID); err != nil {
			return err
		}

		if err := p.q.ForgetImport(ctx, r.ID); err != nil {
			return err
		}
	}

	return nil
}
