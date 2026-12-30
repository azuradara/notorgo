package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/app"
	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/users"
	"github.com/azuradara/notorgo/migrations"
)

var version = "dev"

const usage = `usage: notorgo serve | worker | migrate
       notorgo key create <name> <scope>... | key list | key revoke <id>
       notorgo user create <email> <role> | user link <email>
scopes: read, write, send
roles: admin, editor, viewer`

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}

	c, err := app.Load()
	if err != nil {
		return err
	}

	pool, err := pgxpool.New(ctx, c.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	switch {
	case args[0] == "serve":
		return app.Serve(ctx, version, c, pool)
	case args[0] == "worker":
		return app.Work(ctx, c, pool)
	case args[0] == "migrate":
		return migrations.Up(ctx, pool)
	case args[0] == "key" && len(args) > 1:
		return runKey(ctx, auth.NewService(pool), args[1], args[2:])
	case args[0] == "user" && len(args) > 2:
		return runUser(ctx, pool, c.AppURL, args[1], args[2:])
	}

	return errors.New(usage)
}

func runKey(ctx context.Context, authSvc *auth.Service, action string, args []string) error {
	switch {
	case action == "create" && len(args) > 1:
		key, err := authSvc.Create(ctx, args[0], args[1:])
		if err != nil {
			return err
		}

		_, err = fmt.Println(key)
		return err
	case action == "list":
		return listKeys(ctx, authSvc)
	case action == "revoke" && len(args) == 1:
		id, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return errors.New(usage)
		}

		return authSvc.Revoke(ctx, id)
	}

	return errors.New(usage)
}

func listKeys(ctx context.Context, authSvc *auth.Service) error {
	keys, err := authSvc.List(ctx)
	if err != nil {
		return err
	}

	for _, key := range keys {
		used := "never used"
		if key.LastUsedAt != nil {
			used = "used " + key.LastUsedAt.Format(time.DateTime)
		}

		fmt.Printf("%d\t%s\t%s\t%s\n", key.ID, key.Name, strings.Join(key.Scopes, ","), used)
	}

	return nil
}

func runUser(ctx context.Context, pool *pgxpool.Pool, url, action string, args []string) error {
	usersSvc, err := users.NewService(pool, nil, url)
	if err != nil {
		return err
	}

	var user users.User
	switch {
	case action == "create" && len(args) == 2:
		user, err = usersSvc.Create(ctx, args[0], args[1])
	case action == "link" && len(args) == 1:
		user, err = usersSvc.Find(ctx, args[0])
	default:
		return errors.New(usage)
	}

	if err != nil {
		return err
	}

	link, err := usersSvc.Link(ctx, user)
	if err != nil {
		return err
	}

	_, err = fmt.Println("Set the password at " + link)
	return err
}
