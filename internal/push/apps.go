package push

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/templates"
)

var (
	ErrNotFound  = huma.Error404NotFound("push app not found")
	reservedKeys = regexp.MustCompile(`^(from|message_type|google\..*|gcm\..*)?$`)
)

type PushAppInput struct {
	ServiceAccount string            `json:"service_account,omitempty" maxLength:"16384" doc:"The JSON key of a Firebase service account. The saved one is kept without it"`
	Sound          string            `json:"sound,omitempty" maxLength:"100" example:"chime.wav" doc:"The name of a sound file in your app. Without it, the default sound of the device is played"`
	Data           map[string]string `json:"data,omitempty" maxProperties:"50" doc:"Sent with every notification, for the code of your app. Liquid can be used with 'title', 'body', 'image', 'link' and 'message_id', and an empty value is left out"`
}

type PushApp struct {
	ID        int64             `json:"id"`
	ProjectID string            `json:"project_id" doc:"The ID of the Firebase project"`
	Sound     string            `json:"sound" doc:"The name of a sound file in your app"`
	Data      map[string]string `json:"data"`
	Devices   int64             `json:"devices"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func (s *Service) Apps(ctx context.Context) ([]PushApp, error) {
	rows, err := s.q.PushApps(ctx)
	return db.Try(rows, err, appView)
}

func (s *Service) Create(ctx context.Context, input PushAppInput) error {
	project, data, err := s.checkApp(ctx, input)
	if err != nil {
		return err
	}

	_, err = s.q.CreatePushApp(ctx, db.CreatePushAppParams{
		ProjectID:   project,
		Credentials: s.box.Seal(input.ServiceAccount),
		Sound:       input.Sound,
		Data:        data,
	})
	return appError(err)
}

func (s *Service) Update(ctx context.Context, id int64, input PushAppInput) error {
	row, err := s.q.PushApp(ctx, id)
	if err != nil {
		return db.NoRows(err, ErrNotFound)
	}

	if input.ServiceAccount == "" {
		input.ServiceAccount, err = s.box.Open(row.Credentials)
		if err != nil {
			return err
		}
	}

	project, data, err := s.checkApp(ctx, input)
	if err != nil {
		return err
	}

	if project != row.ProjectID {
		return huma.Error422UnprocessableEntity("the key is for the project " + project + " and the app is " + row.ProjectID)
	}

	_, err = s.q.UpdatePushApp(ctx, db.UpdatePushAppParams{
		ID:          id,
		Credentials: s.box.Seal(input.ServiceAccount),
		Sound:       input.Sound,
		Data:        data,
	})
	return db.NoRows(err, ErrNotFound)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	n, err := s.q.DeletePushApp(ctx, id)
	return db.Found(n, appError(err), ErrNotFound)
}

func (s *Service) checkApp(ctx context.Context, input PushAppInput) (project string, data json.RawMessage, err error) {
	if input.Data == nil {
		input.Data = map[string]string{}
	}

	if err := s.parseData(input.Data); err != nil {
		return "", nil, err
	}

	client, project, err := connect(s.firebaseURL, input.ServiceAccount)
	if err != nil {
		return "", nil, err
	}

	if err := client.Check(ctx); err != nil {
		return "", nil, huma.Error422UnprocessableEntity(err.Error())
	}

	data, err = json.Marshal(input.Data)
	return project, data, err
}

func (s *Service) parseData(data map[string]string) error {
	if err := CheckData(data); err != nil {
		return err
	}

	for key, value := range data {
		if err := s.templates.Parse(templates.Content{Text: value}); err != nil {
			return huma.Error422UnprocessableEntity("the Liquid of " + key + " is not valid")
		}
	}

	return nil
}

func CheckData(data map[string]string) error {
	for key := range data {
		if reservedKeys.MatchString(key) {
			return huma.Error422UnprocessableEntity("the data key \"" + key + "\" is empty or reserved")
		}
	}

	return nil
}

func (s *Service) app(ctx context.Context, marketing bool) (db.PushApp, error) {
	app, err := s.q.PushAppFor(ctx, marketing)
	if errors.Is(err, pgx.ErrNoRows) {
		return app, huma.Error422UnprocessableEntity("no push app is selected in the settings")
	}

	return app, err
}

func appError(err error) error {
	return db.Conflict(err, "this Firebase project is already added", "the push app is used in the settings")
}

func appView(row db.PushAppsRow) (PushApp, error) {
	app := PushApp{
		ID:        row.ID,
		ProjectID: row.ProjectID,
		Sound:     row.Sound,
		Devices:   row.Devices,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
	err := json.Unmarshal(row.Data, &app.Data)
	return app, err
}
