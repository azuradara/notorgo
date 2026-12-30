package whatsapp

import (
	"context"
	"io"
	"net/http"
	"path"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/db"
)

const MaxMediaBytes = 16 << 20

var mediaTypes = []string{"image/jpeg", "image/png", "video/mp4", "application/pdf"}

type WhatsAppExample struct {
	Handle string `json:"handle" doc:"Goes in the 'handle' of the header"`
}

func (s *Service) Upload(ctx context.Context, marketing bool, filename string, file io.Reader) (WhatsAppExample, error) {
	number, g, err := s.connect(ctx, marketing)
	if err != nil {
		return WhatsAppExample{}, err
	}

	handle, err := upload(ctx, g, number, path.Base(filename), file)
	return WhatsAppExample{Handle: handle}, err
}

func upload(ctx context.Context, g graph, number db.WhatsappNumber, filename string, file io.Reader) (string, error) {
	if number.AppID == "" {
		return "", huma.Error422UnprocessableEntity("the WhatsApp number " + number.Name + " has no app ID in the settings")
	}

	b, err := io.ReadAll(io.LimitReader(file, MaxMediaBytes+1))
	if err != nil {
		return "", err
	}

	if len(b) > MaxMediaBytes {
		return "", huma.Error413RequestEntityTooLarge("the file is larger than 16 MB")
	}

	mediaType := http.DetectContentType(b)
	if !slices.Contains(mediaTypes, mediaType) {
		return "", huma.Error422UnprocessableEntity("the file is not a JPEG, PNG, MP4 or PDF")
	}

	handle, err := g.upload(ctx, number.AppID, filename, mediaType, b)
	if err != nil {
		return "", unprocessable(err)
	}

	return handle, nil
}

func headerHandle(ctx context.Context, g graph, number db.WhatsappNumber, header WhatsAppHeader, saved []db.WhatsappTemplate) (string, error) {
	if header.Handle != "" {
		return header.Handle, nil
	}

	link := exampleURL(saved, header.Type)
	if link == "" {
		return "", huma.Error422UnprocessableEntity("the example file of the header is missing")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return "", err
	}

	res, err := client.Do(req)
	if err != nil {
		return "", err
	}

	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return "", huma.Error422UnprocessableEntity("the example file of the header has to be uploaded again")
	}

	return upload(ctx, g, number, "example", res.Body)
}

func exampleURL(saved []db.WhatsappTemplate, headerType string) string {
	for _, t := range saved {
		content, err := parseContent(t)
		if err != nil || content.Header == nil || content.Header.Type != headerType {
			continue
		}

		if content.Header.URL != "" {
			return content.Header.URL
		}
	}

	return ""
}
