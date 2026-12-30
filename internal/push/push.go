package push

import (
	"strings"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/secret"
	"github.com/azuradara/notorgo/internal/templates"
)

type Service struct {
	pool        *pgxpool.Pool
	q           *db.Queries
	templates   *templates.Service
	box         secret.Box
	firebaseURL string
	gateways    *lru.Cache[string, gateway]
}

func NewService(pool *pgxpool.Pool, templatesSvc *templates.Service, key, firebaseURL string) (*Service, error) {
	box, err := secret.NewBox(key, "push")
	if err != nil {
		return nil, err
	}

	gateways, err := lru.New[string, gateway](16)
	if err != nil {
		return nil, err
	}

	return &Service{
		pool:        pool,
		q:           db.New(pool),
		templates:   templatesSvc,
		box:         box,
		firebaseURL: strings.TrimSuffix(firebaseURL, "/"),
		gateways:    gateways,
	}, nil
}
