package users

import (
	"context"
	"crypto/rand"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/messages"
)

const (
	Admin  = "admin"
	Editor = "editor"
	Viewer = "viewer"
)

var (
	ErrNotFound = huma.Error404NotFound("user not found")

	scopes = map[string][]string{
		Admin:  {auth.Read, auth.Write, auth.Send, auth.Admin},
		Editor: {auth.Read, auth.Write, auth.Send},
		Viewer: {auth.Read},
	}
)

type User struct {
	ID          int64      `json:"id"`
	Email       string     `json:"email"`
	Role        string     `json:"role"`
	Invited     bool       `json:"invited" doc:"True until the user sets a password"`
	CreatedAt   time.Time  `json:"created_at"`
	LastLoginAt *time.Time `json:"last_login_at"`
}

func (u User) Can(scope string) bool { return slices.Contains(scopes[u.Role], scope) }

type Service struct {
	pool     *pgxpool.Pool
	q        *db.Queries
	messages *messages.Service
	url      string
	decoy    string
	hashing  chan struct{}
}

func NewService(pool *pgxpool.Pool, messagesSvc *messages.Service, url string) (*Service, error) {
	decoy, err := argon2id.CreateHash(rand.Text(), hashParams)
	if err != nil {
		return nil, err
	}

	return &Service{
		pool:     pool,
		q:        db.New(pool),
		messages: messagesSvc,
		url:      strings.TrimSuffix(url, "/"),
		decoy:    decoy,
		hashing:  make(chan struct{}, runtime.NumCPU()),
	}, nil
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	rows, err := s.q.ListUsers(ctx)
	return db.Map(rows, err, fromRow)
}

func (s *Service) Find(ctx context.Context, email string) (User, error) {
	row, err := s.q.UserByEmail(ctx, normalizeEmail(email))
	return fromRow(row), db.NoRows(err, ErrNotFound)
}

func (s *Service) Create(ctx context.Context, email, role string) (User, error) {
	if _, ok := scopes[role]; !ok {
		return User{}, huma.Error422UnprocessableEntity("unknown role " + role)
	}

	address, err := contacts.NormalizeEmail(email)
	if err != nil {
		return User{}, err
	}

	row, err := s.q.CreateUser(ctx, db.CreateUserParams{Email: address, Role: role})
	return fromRow(row), db.NoRows(err, huma.Error409Conflict("a user with this email address exists"))
}

func (s *Service) SetRole(ctx context.Context, id int64, role string) (User, error) {
	var row db.User
	err := s.keepAdmin(ctx, id, role == Admin, func(q *db.Queries) error {
		var err error
		row, err = q.SetRole(ctx, db.SetRoleParams{ID: id, Role: role})
		return db.NoRows(err, ErrNotFound)
	})
	return fromRow(row), err
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.keepAdmin(ctx, id, false, func(q *db.Queries) error {
		n, err := q.DeleteUser(ctx, id)
		return db.Found(n, err, ErrNotFound)
	})
}

func (s *Service) keepAdmin(ctx context.Context, id int64, staysAdmin bool, change func(*db.Queries) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		admins, err := q.LockAdmins(ctx)
		if err != nil {
			return err
		}

		if !staysAdmin && len(admins) == 1 && admins[0] == id {
			return huma.Error409Conflict("this is the last admin")
		}

		return change(q)
	})
}

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func fromRow(row db.User) User {
	return User{
		ID:          row.ID,
		Email:       row.Email,
		Role:        row.Role,
		Invited:     row.Password == nil,
		CreatedAt:   row.CreatedAt,
		LastLoginAt: row.LastLoginAt,
	}
}
