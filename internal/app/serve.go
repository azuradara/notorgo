package app

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"golang.org/x/sync/errgroup"

	"github.com/azuradara/notorgo/internal/api"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/mcp"
	"github.com/azuradara/notorgo/internal/server"
	"github.com/azuradara/notorgo/internal/ses"
	"github.com/azuradara/notorgo/internal/whatsapp"
	"github.com/azuradara/notorgo/web"
)

func Serve(ctx context.Context, version string, c Config, pool *pgxpool.Pool) error {
	jobs, err := river.NewClient(riverpgxv5.New(pool), &river.Config{Logger: slog.Default()})
	if err != nil {
		return err
	}

	svc, err := build(pool, jobs, c)
	if err != nil {
		return err
	}

	handler, err := newHandler(version, c, pool, svc)
	if err != nil {
		return err
	}

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return server.Listen(ctx, c.Listen, handler) })
	g.Go(func() error { return server.Listen(ctx, c.Metrics, promhttp.Handler()) })
	return g.Wait()
}

func newHandler(version string, c Config, pool *pgxpool.Pool, svc api.Services) (http.Handler, error) {
	dashboard, err := web.Handler()
	if err != nil {
		return nil, err
	}

	preferences, err := svc.Consent.Page()
	if err != nil {
		return nil, err
	}

	app := http.NewServeMux()
	app.Handle("/", dashboard)
	app.HandleFunc("GET /favicon.svg", svc.Settings.Icon)
	app.Handle("/v1/", http.NotFoundHandler())
	api.Register(app, version, svc, strings.HasPrefix(c.AppURL, "https:"))
	app.Handle("/mcp", mcp.Handler(version, svc))
	app.HandleFunc("GET /healthz", health(pool))
	app.Handle("POST "+ses.Path, sesWebhook(pool, svc))
	app.Handle(whatsapp.Path, &whatsapp.Webhook{
		Service: svc.WhatsApp,
		Queue:   svc.Messages.QueueEvents,
		Track:   svc.Contacts.Track,
		Reply:   svc.Messages.ReplyUnknown,
	})

	public := http.NewServeMux()
	redirect := &whatsapp.Redirect{Service: svc.WhatsApp, Queue: svc.Messages.QueueEvents}
	for _, mux := range []*http.ServeMux{app, public} {
		mux.Handle("/preferences/{token}", preferences)
		mux.Handle("GET "+whatsapp.LinkPath+"{code}", redirect)
	}

	return http.NewCrossOriginProtection().Handler(splitHosts(c, app, public)), nil
}

func health(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		}
	}
}

func sesWebhook(pool *pgxpool.Pool, svc api.Services) *ses.Webhook {
	return &ses.Webhook{
		Topics: db.New(pool).KnownTopic,
		Queue:  svc.Messages.QueueEvents,
		HTTP: &http.Client{
			Timeout:       10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func splitHosts(c Config, app, public http.Handler) http.Handler {
	appHost := host(c.AppURL)
	publicHost := host(c.PublicURL)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !utf8.ValidString(r.URL.Path) || strings.Contains(r.URL.Path, "\x00") {
			http.NotFound(w, r)
			return
		}

		if appHost != publicHost && host("http://"+r.Host) == publicHost {
			public.ServeHTTP(w, r)
			return
		}

		app.ServeHTTP(w, r)
	})
}
