package images

import (
	"context"
	"crypto/rand"
	"io"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/secret"
)

const MaxBytes = 5 << 20

var (
	errDisabled = huma.Error501NotImplemented("uploads need a bucket in the settings")
	extensions  = map[string]string{
		"image/png":  ".png",
		"image/jpeg": ".jpg",
		"image/gif":  ".gif",
		"image/webp": ".webp",
	}
)

type Image struct {
	ID          string    `json:"id" example:"019b1c1e-7d2a-7c1e-9b51-2f6f0c9d3a10"`
	URL         string    `json:"url" example:"https://cdn.example.com/images/8f14e45f.png"`
	Filename    string    `json:"filename" example:"logo.png"`
	ContentType string    `json:"content_type" example:"image/png"`
	Size        int64     `json:"size" doc:"In bytes" example:"18240"`
	CreatedAt   time.Time `json:"created_at"`
}

type Service struct {
	q   *db.Queries
	box secret.Box
}

func NewService(pool *pgxpool.Pool, key string) (*Service, error) {
	box, err := secret.NewBox(key, "bucket")
	return &Service{q: db.New(pool), box: box}, err
}

func (s *Service) Upload(ctx context.Context, filename string, file io.Reader) (Image, error) {
	b, password, err := s.connection(ctx)
	if err != nil {
		return Image{}, err
	}

	if b.Name == "" {
		return Image{}, errDisabled
	}

	content, err := io.ReadAll(io.LimitReader(file, MaxBytes+1))
	if err != nil {
		return Image{}, err
	}

	if len(content) > MaxBytes {
		return Image{}, huma.Error413RequestEntityTooLarge("the image is larger than 5 MB")
	}

	contentType := http.DetectContentType(content)
	extension, ok := extensions[contentType]
	if !ok {
		return Image{}, huma.Error422UnprocessableEntity("the file is not a PNG, JPEG, GIF or WebP image")
	}

	key := "images/" + strings.ToLower(rand.Text()) + extension
	err = b.put(ctx, password, object{
		key:          key,
		contentType:  contentType,
		cacheControl: "public, max-age=31536000, immutable",
		content:      content,
	})
	if err != nil {
		return Image{}, err
	}

	row, err := s.q.CreateImage(ctx, db.CreateImageParams{
		Key:         key,
		Filename:    path.Base(filename),
		ContentType: contentType,
		Size:        int64(len(content)),
	})
	return b.image(row), err
}

func (s *Service) Store(ctx context.Context, key string, content []byte) error {
	b, password, err := s.connection(ctx)
	if err != nil {
		return err
	}

	if b.Name == "" {
		return errDisabled
	}

	return b.put(ctx, password, object{
		key:          key,
		contentType:  "application/octet-stream",
		cacheControl: "private, no-store",
		content:      content,
	})
}

func (s *Service) Load(ctx context.Context, key string) ([]byte, error) {
	b, password, err := s.connection(ctx)
	if err != nil {
		return nil, err
	}

	client, err := b.client(ctx, password)
	if err != nil {
		return nil, err
	}

	out, err := client.GetObject(ctx, &s3.GetObjectInput{Bucket: &b.Name, Key: &key})
	if err != nil {
		return nil, err
	}

	defer func() { _ = out.Body.Close() }()

	return io.ReadAll(out.Body)
}

func (s *Service) Remove(ctx context.Context, key string) error {
	b, password, err := s.connection(ctx)
	if err != nil {
		return err
	}

	client, err := b.client(ctx, password)
	if err != nil {
		return err
	}

	_, err = client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &b.Name, Key: &key})
	return err
}

func (s *Service) List(ctx context.Context, search, after string, limit int32) (db.Page[Image], error) {
	b, err := s.Bucket(ctx)
	if err != nil {
		return db.Page[Image]{}, err
	}

	if b.Name == "" {
		return db.Page[Image]{}, errDisabled
	}

	rows, err := s.q.ListImages(ctx, db.ListImagesParams{Search: db.Optional(search), After: db.Optional(after), Lim: limit + 1})
	return db.NewPage(rows, err, limit, func(r db.Image) (Image, error) { return b.image(r), nil })
}

func (b Bucket) image(r db.Image) Image {
	return Image{
		ID:          r.ID,
		URL:         b.link(r.Key),
		Filename:    r.Filename,
		ContentType: r.ContentType,
		Size:        r.Size,
		CreatedAt:   r.CreatedAt,
	}
}
