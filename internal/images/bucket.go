package images

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/amazon"
	"github.com/azuradara/notorgo/internal/db"
)

const checkTimeout = 20 * time.Second

type Bucket struct {
	Name        string `json:"name" minLength:"1" maxLength:"255" doc:"Empty when no bucket is connected"`
	Region      string `json:"region" minLength:"1" maxLength:"32" pattern:"^[a-z0-9-]+$" patternDescription:"region such as eu-central-1"`
	Endpoint    string `json:"endpoint" maxLength:"2048" pattern:"^(https?://[^\\s?#]+)?$" patternDescription:"address such as https://s3.acme.test" doc:"For stores other than Amazon S3"`
	PathStyle   bool   `json:"path_style" doc:"The bucket name is put in the path, e.g. https://s3.acme.test/bucket. Otherwise it is put in the host, e.g. https://bucket.s3.acme.test"`
	AccessKeyID string `json:"access_key_id" maxLength:"128" doc:"The AWS environment of the server is used without it"`
	PublicURL   string `json:"public_url" maxLength:"2048" pattern:"^(https?://[^\\s?#]+)?$" patternDescription:"address such as https://cdn.acme.test" doc:"The address in image links, e.g. a CDN. Defaults to the address of the bucket"`
}

type BucketInput struct {
	Bucket
	Secret string `json:"secret,omitempty" maxLength:"1024" doc:"The secret access key. The saved one is kept without it, as long as the endpoint and the access key stay the same"`
}

func (s *Service) Bucket(ctx context.Context) (Bucket, error) {
	row, err := s.q.Settings(ctx)
	if err != nil {
		return Bucket{}, err
	}

	return decode(row)
}

func (s *Service) SetBucket(ctx context.Context, in BucketInput) (Bucket, error) {
	in.Endpoint = strings.TrimRight(in.Endpoint, "/")
	in.PublicURL = strings.TrimRight(in.PublicURL, "/")
	if in.Secret == "" && in.AccessKeyID != "" {
		saved, password, err := s.connection(ctx)
		if err != nil {
			return Bucket{}, err
		}

		if saved.Endpoint == in.Endpoint && saved.AccessKeyID == in.AccessKeyID {
			in.Secret = password
		}
	}

	if (in.AccessKeyID == "") != (in.Secret == "") {
		return Bucket{}, huma.Error422UnprocessableEntity("the access key and its secret are needed together")
	}

	if err := in.check(ctx); err != nil {
		return Bucket{}, err
	}

	raw, err := json.Marshal(in.Bucket)
	if err != nil {
		return Bucket{}, err
	}

	return in.Bucket, s.q.UpdateBucket(ctx, db.UpdateBucketParams{Bucket: raw, Secret: s.box.Seal(in.Secret)})
}

func (s *Service) connection(ctx context.Context) (Bucket, string, error) {
	row, err := s.q.Settings(ctx)
	if err != nil {
		return Bucket{}, "", err
	}

	b, err := decode(row)
	if err != nil {
		return b, "", err
	}

	password, err := s.box.Open(row.BucketSecret)
	return b, password, err
}

func decode(row db.Setting) (Bucket, error) {
	var b Bucket
	if row.Bucket == nil {
		return b, nil
	}

	err := json.Unmarshal(row.Bucket, &b)
	return b, err
}

func (in BucketInput) check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	test := object{
		key:          "images/" + strings.ToLower(rand.Text()) + ".txt",
		contentType:  "text/plain",
		cacheControl: "no-store",
		content:      []byte("notorgo"),
	}
	if err := in.put(ctx, in.Secret, test); err != nil {
		return huma.Error422UnprocessableEntity("the test file was not uploaded: " + amazon.Reason(err))
	}

	return checkLink(ctx, in.link(test.key))
}

func checkLink(ctx context.Context, link string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return huma.Error422UnprocessableEntity(err.Error())
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return huma.Error422UnprocessableEntity("the test file was uploaded but cannot be opened: " + err.Error())
	}

	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return huma.Error422UnprocessableEntity("the test file was uploaded but cannot be opened at " + link + ": " + res.Status)
	}

	return nil
}

type object struct {
	key          string
	contentType  string
	cacheControl string
	content      []byte
}

func (b Bucket) put(ctx context.Context, secret string, o object) error {
	client, err := b.client(ctx, secret)
	if err != nil {
		return err
	}

	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:       &b.Name,
		Key:          &o.key,
		Body:         bytes.NewReader(o.content),
		ContentType:  &o.contentType,
		CacheControl: &o.cacheControl,
	})
	return err
}

func (b Bucket) client(ctx context.Context, secret string) (*s3.Client, error) {
	cfg, err := amazon.Config(ctx, b.Region, b.AccessKeyID, secret)
	if err != nil {
		return nil, err
	}

	return s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = b.PathStyle
		if b.Endpoint != "" {
			o.BaseEndpoint = &b.Endpoint
		}
	}), nil
}

func (b Bucket) link(key string) string {
	if b.PublicURL != "" {
		return b.PublicURL + "/" + key
	}

	endpoint := cmp.Or(b.Endpoint, "https://s3."+b.Region+".amazonaws.com")
	if b.PathStyle {
		return endpoint + "/" + b.Name + "/" + key
	}

	return strings.Replace(endpoint, "://", "://"+b.Name+".", 1) + "/" + key
}
