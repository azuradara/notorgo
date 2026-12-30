package api

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/auth"
	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/images"
)

func registerImages(api huma.API, svc Services, scope scoped) {
	huma.Get(api, "/v1/bucket", func(ctx context.Context, _ *struct{}) (*object[images.Bucket], error) {
		return one(svc.Images.Bucket(ctx))
	}, scope(auth.Admin))

	huma.Put(api, "/v1/bucket", byBody(svc.Images.SetBucket), scope(auth.Admin))

	huma.Get(api, "/v1/images", func(ctx context.Context, in *struct {
		Search string `query:"search" maxLength:"255" doc:"Part of the file name"`
		After  string `query:"after" format:"uuid" doc:"The ID of the last image of the previous page"`
		Limit  int32  `query:"limit" minimum:"1" maximum:"100" default:"50"`
	},
	) (*object[db.Page[images.Image]], error) {
		return one(svc.Images.List(ctx, in.Search, in.After, in.Limit))
	}, scope(auth.Read, about("List images", "")))

	huma.Post(api, "/v1/images", func(ctx context.Context, in *struct {
		RawBody huma.MultipartFormFiles[struct {
			File huma.FormFile `form:"file" required:"true" doc:"PNG, JPEG, GIF or WebP, up to 5 MB"`
		}]
	},
	) (*object[images.Image], error) {
		file := in.RawBody.Data().File
		return one(svc.Images.Upload(ctx, file.Filename, file))
	}, scope(
		auth.Write,
		about("Upload an image", "The image gets a public address with a random name and cannot be deleted. Uploads are refused with a `501` when no bucket is connected."),
		maxBody(images.MaxBytes+1<<20),
	))
}
