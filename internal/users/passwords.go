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
	"github.com/azuradara/notorgo/internal/messages"
)

const (
	inviteTime = 7 * 24 * time.Hour
	resetTime  = time.Hour

	minPassword = 12
	maxPassword = 128
)

var (
	errSoon = huma.Error429TooManyRequests("an email was sent less than a minute ago")

	hashParams = &argon2id.Params{
		Memory:      19 * 1024,
		Iterations:  2,
		Parallelism: 1,
		SaltLength:  16,
		KeyLength:   32,
	}
)

func (s *Service) Link(ctx context.Context, u User) (string, error) {
	valid := resetTime
	if u.Invited {
		valid = inviteTime
	}

	token := rand.Text()
	n, err := s.q.SavePasswordLink(ctx, db.SavePasswordLinkParams{
		UserID:    u.ID,
		Hash:      auth.Hash(token),
		ExpiresAt: time.Now().Add(valid),
	})
	return s.url + "/password#" + token, db.Found(n, err, errSoon)
}

func (s *Service) Invite(ctx context.Context, id int64) error {
	row, err := s.q.User(ctx, id)
	if err != nil {
		return db.NoRows(err, ErrNotFound)
	}

	return s.sendLink(ctx, fromRow(row))
}

func (s *Service) Forgot(ctx context.Context, email string) error {
	u, err := s.Find(ctx, email)
	if errors.Is(err, ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	err = s.sendLink(ctx, u)
	if errors.Is(err, errSoon) {
		return nil
	}

	return err
}

func (s *Service) Redeem(ctx context.Context, link, password string) (string, User, error) {
	hash, err := hashPassword(password)
	if err != nil {
		return "", User{}, err
	}

	var token string
	var row db.User
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		id, err := q.UsePasswordLink(ctx, auth.Hash(link))
		if err != nil {
			return db.NoRows(err, huma.Error422UnprocessableEntity("the link is expired or was used"))
		}

		token, err = replacePassword(ctx, q, id, hash)
		if err != nil {
			return err
		}

		row, err = q.User(ctx, id)
		return err
	})
	return token, fromRow(row), err
}

func (s *Service) ChangePassword(ctx context.Context, u User, current, password string) (string, error) {
	hash, err := hashPassword(password)
	if err != nil {
		return "", err
	}

	_, _, err = s.Login(ctx, u.Email, current)
	if errors.Is(err, ErrLogin) {
		return "", huma.Error422UnprocessableEntity("wrong current password, or too many attempts")
	}

	if err != nil {
		return "", err
	}

	var token string
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		token, err = replacePassword(ctx, s.q.WithTx(tx), u.ID, hash)
		return err
	})
	return token, err
}

func (s *Service) sendLink(ctx context.Context, u User) error {
	link, err := s.Link(ctx, u)
	if err != nil {
		return err
	}

	in := messages.Input{
		To:       messages.Addresses{u.Email},
		KeepBody: new(false),
		Type:     "notorgo_password_reset",
		Subject:  "Reset your notorgo password",
		Text: "Open this link within one hour to set a new password:\n\n" + link +
			"\n\nIgnore this email if you did not ask for it.",
	}
	if u.Invited {
		in.Type = "notorgo_invite"
		in.Subject = "You are invited to notorgo"
		in.Text = "Open this link within 7 days to set your password:\n\n" + link
	}

	_, err = s.messages.Send(ctx, in)
	return err
}

func hashPassword(password string) (string, error) {
	if len(password) < minPassword || len(password) > maxPassword {
		return "", huma.Error422UnprocessableEntity("the password needs 12 to 128 characters")
	}

	return argon2id.CreateHash(password, hashParams)
}

func replacePassword(ctx context.Context, q *db.Queries, userID int64, hash string) (string, error) {
	if err := q.SetPassword(ctx, db.SetPasswordParams{ID: userID, Password: &hash}); err != nil {
		return "", err
	}

	if err := q.DeleteSessions(ctx, userID); err != nil {
		return "", err
	}

	return openSession(ctx, q, userID)
}
