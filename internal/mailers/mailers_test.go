package mailers_test

import (
	"bufio"
	"errors"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/email"
	"github.com/azuradara/notorgo/internal/mailers"
	"github.com/azuradara/notorgo/internal/settings"
)

const secretKey = "0123456789abcdef0123456789abcdef"

func setup(t *testing.T) (*pgxpool.Pool, *mailers.Service) {
	t.Helper()
	pool := dbtest.New(t)
	_, err := pool.Exec(t.Context(), "UPDATE settings SET transactional_mailer = NULL, marketing_mailer = NULL")
	if err != nil {
		t.Fatal(err)
	}

	return pool, service(t, pool, secretKey)
}

func service(t *testing.T, pool *pgxpool.Pool, key string) *mailers.Service {
	t.Helper()
	s, err := mailers.NewService(pool, settings.NewService(pool), key, "https://notorgo.acme.test/")
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func smtp(t *testing.T) (int, *atomic.Int32) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = l.Close() })
	sent := &atomic.Int32{}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}

			go serve(c, sent)
		}
	}()

	return l.Addr().(*net.TCPAddr).Port, sent
}

func serve(c net.Conn, sent *atomic.Int32) {
	defer func() { _ = c.Close() }()

	_, _ = io.WriteString(c, "220 acme.test\r\n")
	body := false
	for lines := bufio.NewScanner(c); lines.Scan(); {
		line := lines.Text()
		answer := "250 ok"
		switch {
		case body && line != ".":
			continue
		case body:
			body = false
			sent.Add(1)
		case strings.HasPrefix(line, "EHLO"):
			answer = "250-acme.test\r\n250 AUTH PLAIN"
		case strings.HasPrefix(line, "AUTH"):
			answer = "235 ok"
		case line == "DATA":
			body = true
			answer = "354 go"
		case line == "QUIT":
			answer = "221 bye"
		}

		_, _ = io.WriteString(c, answer+"\r\n")
	}
}

func input(name string, port int) mailers.Connection {
	return mailers.Connection{
		Name:   name,
		Secret: "lantern",
		SMTP:   &email.SMTPConfig{Host: "127.0.0.1", Port: port, Username: "ada", Encryption: email.None},
	}
}

func TestSecret(t *testing.T) {
	pool, s := setup(t)
	port, sent := smtp(t)
	m, err := s.Create(t.Context(), input("Main", port))
	if err != nil {
		t.Fatal(err)
	}

	var plain bool
	err = pool.QueryRow(t.Context(), "SELECT bool_or(m::text LIKE '%lantern%' OR secret = 'lantern') FROM mailers m").Scan(&plain)
	if err != nil || plain {
		t.Fatalf("the password is readable: %v", err)
	}

	change := input("Renamed", port)
	change.Secret = ""
	if _, err := s.Update(t.Context(), m.ID, change); err != nil {
		t.Fatal(err)
	}

	if err := s.SendTest(t.Context(), m.ID, "ada@example.test"); err != nil || sent.Load() != 1 {
		t.Fatalf("sent %d: %v", sent.Load(), err)
	}

	change.SMTP.Host = "localhost"
	if _, err := s.Update(t.Context(), m.ID, change); err == nil {
		t.Fatal("the saved password was sent to another server")
	}

	otherKey := service(t, pool, strings.Repeat("x", 32))
	if err := otherKey.SendTest(t.Context(), m.ID, "ada@example.test"); err == nil {
		t.Fatal("the password was read with another key")
	}

	if _, err := mailers.NewService(pool, nil, "short", ""); err == nil {
		t.Fatal("a short key was accepted")
	}
}

func TestRouter(t *testing.T) {
	pool, s := setup(t)
	mainPort, mainSent := smtp(t)
	newsPort, newsSent := smtp(t)
	router := mailers.NewRouter(s)
	m := delivery.Message{To: []string{"ada@example.test"}, From: "hello@acme.test", Text: "hi"}
	throttled := func(m delivery.Message) bool {
		_, err := router.Send(t.Context(), m)
		if err == nil {
			return false
		}

		wait, ok := errors.AsType[delivery.ThrottledError](err)
		if !ok || wait.Wait == 0 {
			t.Fatal(err)
		}

		return true
	}
	if !throttled(m) {
		t.Fatal("a message was sent without a mailer")
	}

	in := input("Main", mainPort)
	in.Daily = new(int32(3))
	first, err := s.Create(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}

	pair := m
	pair.Cc = []string{"bob@example.test"}
	if throttled(m) || throttled(pair) || !throttled(m) || mainSent.Load() != 2 {
		t.Fatalf("sent %d with a daily limit of 3", mainSent.Load())
	}

	_, err = pool.Exec(t.Context(), `
		INSERT INTO messages (request, channel, type, sender, recipients, cc, bcc, addresses, reply_to, subject, metadata,
			mailer_id, sent_at)
		SELECT '', 'email', '', '', '{}', '{}', '{}', '{a,b}', '{}', '', '{}', $1, now() - make_interval(hours => h)
		FROM unnest('{1,30}'::int[]) h`, first.ID)
	if err != nil {
		t.Fatal(err)
	}

	in.Daily = new(int32(4))
	in.PerSecond = new(int32(50))
	if _, err := s.Update(t.Context(), first.ID, in); err != nil {
		t.Fatal(err)
	}

	limits, err := router.Limits(t.Context())
	if err != nil || limits.PerSecond != 50 || limits.Left(100) != 2 || limits.Left(50) != 0 {
		t.Fatalf("got %+v %v", limits, err)
	}

	second, err := s.Create(t.Context(), input("News", newsPort))
	if err != nil {
		t.Fatal(err)
	}

	settingsSvc := settings.NewService(pool)
	all, err := settingsSvc.Get(t.Context())
	if err != nil || *all.Transactional.MailerID != first.ID || *all.Marketing.MailerID != first.ID {
		t.Fatalf("got %+v %v", all, err)
	}

	all.Marketing.MailerID = &second.ID
	if _, err := settingsSvc.Update(t.Context(), all); err != nil {
		t.Fatal(err)
	}

	m.Marketing = true
	receipt, err := router.Send(t.Context(), m)
	if err != nil || *receipt.MailerID != second.ID || newsSent.Load() != 1 {
		t.Fatalf("got %+v %v", receipt, err)
	}

	if err := s.Delete(t.Context(), second.ID); err == nil {
		t.Fatal("a mailer in use was deleted")
	}
}
