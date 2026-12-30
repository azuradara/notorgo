package api

import (
	"context"
	"mime"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/imports"
)

type download struct {
	Type        string `header:"Content-Type"`
	Disposition string `header:"Content-Disposition"`
	Body        []byte
}

func registerImports(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/imports", func(ctx context.Context, in *struct {
		After string `query:"after" format:"uuid"`
		Limit int32  `query:"limit" minimum:"1" maximum:"100" default:"50"`
	},
	) (*object[db.Page[imports.Import]], error) {
		return one(svc.Imports.List(ctx, in.After, in.Limit))
	}, scope(auth.Read, hidden))

	huma.Post(api, "/v1/imports", func(ctx context.Context, in *struct {
		RawBody huma.MultipartFormFiles[struct {
			File huma.FormFile `form:"file" required:"true"`
		}]
	},
	) (*object[imports.Import], error) {
		file := in.RawBody.Data().File
		return one(svc.Imports.Upload(ctx, file.Filename, file))
	}, scope(auth.Write, hidden, maxBody(imports.MaxBytes+1<<20), readTimeout(5*time.Minute)))

	huma.Get(api, "/v1/imports/{id}", byID(svc.Imports.Get), scope(auth.Read, hidden))

	huma.Post(api, "/v1/imports/{id}/check", func(ctx context.Context, in *struct {
		ID   string `path:"id" format:"uuid"`
		Body imports.Options
	},
	) (*object[imports.Import], error) {
		return one(svc.Imports.Check(ctx, in.ID, in.Body))
	}, scope(auth.Write, hidden))

	huma.Post(api, "/v1/imports/{id}/start", byID(svc.Imports.Start), scope(auth.Write, hidden))

	huma.Get(api, "/v1/imports/{id}/refused", func(ctx context.Context, in *uuidPath) (*download, error) {
		name, content, err := svc.Imports.Refused(ctx, in.ID)
		if err != nil {
			return nil, Internal(err)
		}

		return &download{
			Type:        "text/csv; charset=utf-8",
			Disposition: mime.FormatMediaType("attachment", map[string]string{"filename": name}),
			Body:        content,
		}, nil
	}, scope(auth.Read, hidden))
}
