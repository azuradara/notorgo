package imports

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/azuradara/notorgo/internal/amazon"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/images"
	"github.com/azuradara/notorgo/internal/secret"
	"github.com/azuradara/notorgo/internal/segments"
)

const MaxBytes = 50 << 20

var (
	errNotFound   = huma.Error404NotFound("import not found")
	errStarted    = huma.Error409Conflict("the import is already running or finished")
	errUnchecked  = huma.Error409Conflict("the import has to be checked first")
	errDeleted    = huma.Error410Gone("the file was deleted, since the import is older than 30 days")
	errKeyChanged = huma.Error422UnprocessableEntity("the file cannot be read, since the SECRET_KEY of the server was changed after the upload")
)

type Import struct {
	ID         string     `json:"id"`
	Filename   string     `json:"filename"`
	Status     string     `json:"status" enum:"uploaded,checking,checked,importing,finished,failed"`
	Columns    []Column   `json:"columns"`
	Segment    *string    `json:"segment"`
	Create     bool       `json:"create"`
	Total      int32      `json:"total"`
	Done       int32      `json:"done"`
	Created    int32      `json:"created"`
	Updated    int32      `json:"updated"`
	Refused    int32      `json:"refused"`
	Error      *string    `json:"error"`
	HasFile    bool       `json:"has_file"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

type Reason struct {
	Reason string `json:"reason"`
	Rows   int64  `json:"rows"`
}

type Details struct {
	Import
	Reasons []Reason `json:"reasons"`
}

type Service struct {
	pool     *pgxpool.Pool
	q        *db.Queries
	jobs     *river.Client[pgx.Tx]
	images   *images.Service
	segments *segments.Service
	box      secret.Box
}

func NewService(
	pool *pgxpool.Pool,
	jobs *river.Client[pgx.Tx],
	imagesSvc *images.Service,
	segmentsSvc *segments.Service,
	key string,
) (*Service, error) {
	box, err := secret.NewBox(key, "imports")
	return &Service{
		pool:     pool,
		q:        db.New(pool),
		jobs:     jobs,
		images:   imagesSvc,
		segments: segmentsSvc,
		box:      box,
	}, err
}

func (s *Service) Upload(ctx context.Context, filename string, in io.Reader) (Import, error) {
	content, err := io.ReadAll(io.LimitReader(in, MaxBytes+1))
	if err != nil {
		return Import{}, err
	}

	if len(content) > MaxBytes {
		return Import{}, huma.Error413RequestEntityTooLarge("the file is larger than 50 MB")
	}

	f, err := parse(content)
	if err != nil {
		return Import{}, err
	}

	columns, total, err := f.inspect()
	if err != nil {
		return Import{}, err
	}

	raw, err := json.Marshal(columns)
	if err != nil {
		return Import{}, err
	}

	key := "imports/" + strings.ToLower(rand.Text())
	if err := s.images.Store(ctx, key, s.box.AEAD.Seal(nil, nil, content, nil)); err != nil {
		return Import{}, err
	}

	row, err := s.q.CreateImport(ctx, db.CreateImportParams{
		Filename: path.Base(filename),
		Key:      &key,
		Columns:  raw,
		Total:    int32(total),
	})
	if err != nil {
		return Import{}, err
	}

	return body(row)
}

func (s *Service) List(ctx context.Context, after string, limit int32) (db.Page[Import], error) {
	rows, err := s.q.ListImports(ctx, db.ListImportsParams{After: db.Optional(after), Lim: limit + 1})
	return db.NewPage(rows, err, limit, body)
}

func (s *Service) Get(ctx context.Context, id string) (Details, error) {
	row, err := s.q.FindImport(ctx, id)
	if err != nil {
		return Details{}, db.NoRows(err, errNotFound)
	}

	in, err := body(row)
	if err != nil {
		return Details{}, err
	}

	rows, err := s.q.RefusalReasons(ctx, id)
	reasons, err := db.Map(rows, err, func(r db.RefusalReasonsRow) Reason { return Reason(r) })
	return Details{Import: in, Reasons: reasons}, err
}

func (s *Service) Check(ctx context.Context, id string, options Options) (Import, error) {
	saved, err := s.Get(ctx, id)
	if err != nil {
		return Import{}, err
	}

	if err := options.apply(saved.Columns); err != nil {
		return Import{}, err
	}

	if options.Segment != "" {
		_, err := s.segments.Manual(ctx, options.Segment)
		if err != nil && !errors.Is(err, segments.ErrNotFound) {
			return Import{}, err
		}
	}

	raw, err := json.Marshal(saved.Columns)
	if err != nil {
		return Import{}, err
	}

	return s.enqueue(ctx, id, errStarted, func(q *db.Queries, _ pgx.Tx) (db.Import, error) {
		return q.CheckImport(ctx, db.CheckImportParams{
			ID:             id,
			Columns:        raw,
			Segment:        db.Optional(options.Segment),
			CreateContacts: options.Create,
		})
	})
}

func (s *Service) Start(ctx context.Context, id string) (Import, error) {
	return s.enqueue(ctx, id, errUnchecked, func(q *db.Queries, tx pgx.Tx) (db.Import, error) {
		row, err := q.StartImport(ctx, id)
		if err != nil || row.Segment == nil {
			return row, err
		}

		_, err = s.segments.With(tx).Save(ctx, segments.Segment{Name: *row.Segment})
		return row, err
	})
}

func (s *Service) enqueue(
	ctx context.Context,
	id string,
	errWrongStatus error,
	change func(*db.Queries, pgx.Tx) (db.Import, error),
) (Import, error) {
	var in Import
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		row, err := change(q, tx)
		if err != nil {
			return db.NoRows(err, errWrongStatus)
		}

		in, err = body(row)
		if err != nil {
			return err
		}

		if err := q.DeleteRefusals(ctx, id); err != nil {
			return err
		}

		_, err = s.jobs.InsertTx(ctx, tx, Job{ImportID: id}, nil)
		return err
	})
	return in, err
}

func (s *Service) Refused(ctx context.Context, id string) (string, []byte, error) {
	row, err := s.q.FindImport(ctx, id)
	if err != nil {
		return "", nil, db.NoRows(err, errNotFound)
	}

	f, err := s.load(ctx, row)
	if err != nil {
		return "", nil, err
	}

	refusals, err := s.q.Refusals(ctx, id)
	if err != nil {
		return "", nil, err
	}

	reasons := make(map[int]string, len(refusals))
	for _, r := range refusals {
		reasons[int(r.Row)] = r.Reason
	}

	var content bytes.Buffer
	w := csv.NewWriter(&content)
	w.Comma = f.comma
	_ = w.Write(append([]string{"_row", "_reason"}, f.header...))
	for l, err := range f.lines() {
		if err != nil {
			return "", nil, err
		}

		if reason, ok := reasons[l.number]; ok {
			_ = w.Write(append([]string{strconv.Itoa(l.number), reason}, l.cells...))
		}
	}

	w.Flush()
	return "refused-" + row.Filename, content.Bytes(), w.Error()
}

func (s *Service) load(ctx context.Context, row db.Import) (file, error) {
	if row.Key == nil {
		return file{}, errDeleted
	}

	sealed, err := s.images.Load(ctx, *row.Key)
	if err != nil {
		return file{}, errors.New("the file cannot be downloaded from the bucket: " + amazon.Reason(err))
	}

	content, err := s.box.AEAD.Open(nil, nil, sealed, nil)
	if err != nil {
		return file{}, errKeyChanged
	}

	return parse(content)
}

func body(row db.Import) (Import, error) {
	in := Import{
		ID:         row.ID,
		Filename:   row.Filename,
		Status:     row.Status,
		Segment:    row.Segment,
		Create:     row.CreateContacts,
		Total:      row.Total,
		Done:       row.Done,
		Created:    row.Created,
		Updated:    row.Updated,
		Refused:    row.Refused,
		Error:      row.Error,
		HasFile:    row.Key != nil,
		CreatedAt:  row.CreatedAt,
		FinishedAt: row.FinishedAt,
	}
	err := json.Unmarshal(row.Columns, &in.Columns)
	return in, err
}
