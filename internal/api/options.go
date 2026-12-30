package api

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

type option = func(*huma.Operation)

func accepted(o *huma.Operation) { o.DefaultStatus = http.StatusAccepted }

func large(o *huma.Operation) { o.MaxBodyBytes = 10 << 20 }

func maxBody(bytes int64) option {
	return func(o *huma.Operation) { o.MaxBodyBytes = bytes }
}

func readTimeout(timeout time.Duration) option {
	return func(o *huma.Operation) { o.BodyReadTimeout = timeout }
}
