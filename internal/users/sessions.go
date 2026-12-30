package users

import (
	"context"
	"crypto/rand"
	"errors"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/db"
)

const SessionTime = 14 * 24 * time.Hour

var (
	ErrLogin   = huma.Error401Unauthorized("wrong email or password, or too many attempts")
	ErrSession = huma.Error401Unauthorized("not logged in")
)

func (s *Service) Login(ctx context.Context, email, password string) (string, User, error) {
	row, err := s.q.ClaimAttempt(ctx, normalizeEmail(email))
	refused := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !refused {
		return "", User{}, err
	}

	stored := s.decoy
	if !refused {
		stored = *row.Password
	}

	match, err := s.compare(password, stored)
	if err != nil {
		return "", User{}, err
	}

	if refused || !match {
		return "", User{}, ErrLogin
	}

	token, err := openSession(ctx, s.q, row.ID)
	return token, fromRow(row), err
}

func (s *Service) Session(ctx context.Context, token string) (User, error) {
	row, err := s.q.SessionUser(ctx, auth.Hash(token))
	return fromRow(row), db.NoRows(err, ErrSession)
}

func (s *Service) Logout(ctx context.Context, token string) error {
	return s.q.DeleteSession(ctx, auth.Hash(token))
}

func (s *Service) compare(password, stored string) (bool, error) {
	s.hashing <- struct{}{}
	defer func() { <-s.hashing }()

	return argon2id.ComparePasswordAndHash(password, stored)
}

func openSession(ctx context.Context, q *db.Queries, userID int64) (string, error) {
	if err := q.CompleteLogin(ctx, userID); err != nil {
		return "", err
	}

	token := rand.Text()
	return token, q.CreateSession(ctx, db.CreateSessionParams{
		Hash:      auth.Hash(token),
		UserID:    userID,
		ExpiresAt: time.Now().Add(SessionTime),
	})
}
