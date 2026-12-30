package push

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/azuradara/notorgo/internal/db"
)

type DeviceFields struct {
	ContactID  string     `json:"contact_id" minLength:"1" maxLength:"255" doc:"The person who is logged in. The contact is created when the ID is new" example:"usr_1042"`
	Platform   string     `json:"platform" enum:"android,ios" example:"android"`
	AppVersion string     `json:"app_version,omitempty" maxLength:"50" example:"4.2.0"`
	ProjectID  string     `json:"project_id,omitempty" maxLength:"100" doc:"The Firebase project of the app. Defaults to the one for transactional messages" example:"acme-mobile"`
	SeenAt     *time.Time `json:"seen_at,omitempty" doc:"The last time the app was opened. Defaults to now, and older values than the saved one are ignored" example:"2026-01-31T09:00:00Z"`
}

type DeviceInput struct {
	Token string `json:"token" minLength:"1" maxLength:"4096" doc:"The registration token or the installation ID from Firebase" example:"dGhpcyBpcyBhIHRva2Vu"`
	DeviceFields
}

type Device struct {
	Token      string    `json:"token" example:"dGhpcyBpcyBhIHRva2Vu"`
	ProjectID  string    `json:"project_id" example:"acme-mobile"`
	Platform   string    `json:"platform" example:"android"`
	AppVersion string    `json:"app_version" example:"4.2.0"`
	SeenAt     time.Time `json:"seen_at"`
	CreatedAt  time.Time `json:"created_at"`
}

func (s *Service) Register(ctx context.Context, devices ...DeviceInput) error {
	apps, err := s.q.PushApps(ctx)
	if err != nil {
		return err
	}

	appIDs := map[string]int64{}
	for _, app := range apps {
		appIDs[app.ProjectID] = app.ID
	}

	var params db.SaveDevicesParams
	for _, d := range devices {
		if d.ProjectID == "" && appIDs[""] == 0 {
			app, err := s.app(ctx, false)
			if err != nil {
				return err
			}

			appIDs[""] = app.ID
		}

		appID, ok := appIDs[d.ProjectID]
		if !ok {
			return huma.Error422UnprocessableEntity("unknown Firebase project " + d.ProjectID)
		}

		seenAt := time.Now()
		if d.SeenAt != nil {
			seenAt = *d.SeenAt
		}

		params.Tokens = append(params.Tokens, d.Token)
		params.Contacts = append(params.Contacts, d.ContactID)
		params.Apps = append(params.Apps, appID)
		params.Platforms = append(params.Platforms, d.Platform)
		params.Versions = append(params.Versions, d.AppVersion)
		params.Seen = append(params.Seen, seenAt)
	}

	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.AddContacts(ctx, params.Contacts); err != nil {
			return err
		}

		return q.SaveDevices(ctx, params)
	})
}

func (s *Service) Devices(ctx context.Context, contact int64) ([]Device, error) {
	rows, err := s.q.ContactDevices(ctx, contact)
	return db.Map(rows, err, func(row db.ContactDevicesRow) Device {
		return Device{
			Token:      row.Token,
			ProjectID:  row.ProjectID,
			Platform:   row.Platform,
			AppVersion: row.AppVersion,
			SeenAt:     row.SeenAt,
			CreatedAt:  row.CreatedAt,
		}
	})
}

func (s *Service) Forget(ctx context.Context, token string) error {
	n, err := s.q.DeleteDevice(ctx, token)
	return db.Found(n, err, huma.Error404NotFound("device not found"))
}
