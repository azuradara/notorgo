package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"slices"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/db"
)

const (
	Read  = "read"
	Write = "write"
	Send  = "send"
	Admin = "admin"
	Test  = Send + " " + Read
)

var (
	Scopes     = []string{Read, Write, Send}
	ErrInvalid = errors.New("invalid API key")
)

type Service struct {
	q *db.Queries
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{db.New(pool)}
}

func (s *Service) Create(ctx context.Context, name string, scopes []string) (string, error) {
	for _, scope := range scopes {
		if !slices.Contains(Scopes, scope) {
			return "", huma.Error422UnprocessableEntity("unknown scope " + scope)
		}
	}

	key := "notorgo_" + rand.Text()
	return key, s.q.CreateKey(ctx, db.CreateKeyParams{Name: name, Hash: Hash(key), Scopes: scopes})
}

func (s *Service) Verify(ctx context.Context, key string) (db.ApiKey, error) {
	k, err := s.q.KeyByHash(ctx, Hash(key))
	if err != nil {
		return k, db.NoRows(err, ErrInvalid)
	}

	return k, s.q.TouchKey(ctx, k.ID)
}

func (s *Service) List(ctx context.Context) ([]db.ApiKey, error) {
	return s.q.ListKeys(ctx)
}

func (s *Service) Revoke(ctx context.Context, id int64) error {
	n, err := s.q.DeleteKey(ctx, id)
	return db.Found(n, err, huma.Error404NotFound("API key not found"))
}

func Hash(key string) []byte {
	sum := sha256.Sum256([]byte(key))
	return sum[:]
}
