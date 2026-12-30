package app

import (
	"errors"
	"net/url"
	"os"
	"strings"

	"github.com/azuradara/notorgo/internal/push"
	"github.com/azuradara/notorgo/internal/whatsapp"
)

type Config struct {
	DatabaseURL string
	Listen      string
	Metrics     string
	AppURL      string
	PublicURL   string
	Locale      string
	SecretKey   string
	WhatsAppURL string
	FirebaseURL string
}

func Load() (Config, error) {
	c := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Listen:      env("LISTEN", ":8080"),
		Metrics:     env("METRICS_LISTEN", ":9090"),
		AppURL:      os.Getenv("APP_URL"),
		PublicURL:   env("PUBLIC_URL", os.Getenv("APP_URL")),
		Locale:      env("DEFAULT_LOCALE", "en"),
		SecretKey:   os.Getenv("SECRET_KEY"),
		WhatsAppURL: env("WHATSAPP_API_URL", whatsapp.GraphURL),
		FirebaseURL: env("FIREBASE_API_URL", push.FirebaseURL),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is missing")
	}

	if host(c.AppURL) == "" {
		return c, errors.New("APP_URL must be an address such as https://notorgo.acme.test")
	}

	if host(c.PublicURL) == "" {
		return c, errors.New("PUBLIC_URL must be an address such as https://go.acme.test")
	}

	return c, nil
}

func host(address string) string {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}

	return strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}
