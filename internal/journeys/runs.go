package journeys

import (
	"context"
	"encoding/json"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db"
)

var errRunNotFound = huma.Error404NotFound("run not found")

type Run struct {
	ID          string              `json:"id" example:"019b1c1e-7d2a-7c1e-9b51-2f6f0c9d3a10"`
	JourneyID   string              `json:"journey_id" example:"019b1c1e-7d2a-7c1e-9b51-2f6f0c9d3a10"`
	Version     int32               `json:"version" example:"1"`
	ContactID   string              `json:"contact_id" example:"usr_1042"`
	Email       *string             `json:"email" doc:"The current email address of the contact" example:"ada@example.com"`
	Object      *contacts.ObjectRef `json:"object" doc:"The object of the run in a journey with 'object'. Null after the object is deleted"`
	ObjectName  string              `json:"object_name" doc:"The attribute 'name' of the object" example:""`
	Status      string              `json:"status" enum:"active,completed,exited,cancelled"`
	Step        *string             `json:"step" doc:"Null once the run is finished" example:"wait_2_days"`
	WakeAt      *time.Time          `json:"wake_at" doc:"When the wait ends" example:"2026-02-02T09:00:00Z"`
	EnteredAt   time.Time           `json:"entered_at"`
	ConvertedAt *time.Time          `json:"converted_at" doc:"When the contact reached the goal"`
	FinishedAt  *time.Time          `json:"finished_at"`
	ExitReason  *string             `json:"exit_reason" enum:"conditions,relationship" doc:"Why the run is 'exited'. 'conditions' for the exit conditions and 'relationship' when the contact is no longer related to the object"`
}

type RunDetail struct {
	Run
	Event map[string]any `json:"event" doc:"The data of the event that started the run. Empty for another trigger" example:"{\"source\":\"website\"}"`
	Steps []RunStep      `json:"steps"`
}

type RunStep struct {
	Step          string     `json:"step" example:"welcome"`
	Name          string     `json:"name" example:"Welcome email"`
	EnteredAt     time.Time  `json:"entered_at"`
	LeftAt        *time.Time `json:"left_at" example:"2026-01-31T09:00:01Z"`
	Error         *string    `json:"error" doc:"Why the step failed"`
	Outcome       *string    `json:"outcome" doc:"The ID of the path that was taken, or 'skipped'"`
	MessageID     *string    `json:"message_id" example:"019b1c1e-7d2a-7c1e-9b51-2f6f0c9d3a10"`
	MessageStatus *string    `json:"message_status" example:"delivered"`
}

type ContactRun struct {
	Run
	JourneyName string `json:"journey_name" example:"Welcome"`
	StepName    string `json:"step_name" doc:"Empty when the step has no name or the run is finished" example:"Wait 2 days"`
}

type RunFilter struct {
	Contact string `query:"contact" json:"contact,omitempty" maxLength:"255" doc:"Contact ID or email address"`
	Status  string `query:"status" json:"status,omitempty" enum:"active,completed,exited,cancelled"`
	After   string `query:"after" json:"after,omitempty" pattern:"^[0-9a-f-]{36}$" doc:"The ID of the last run of the previous page"`
	Limit   int32  `query:"limit" json:"limit,omitempty" minimum:"1" maximum:"100" default:"50"`
}

func (s *Service) Runs(ctx context.Context, id string, filter RunFilter) (db.Page[Run], error) {
	if _, err := s.q.Journey(ctx, id); err != nil {
		return db.Page[Run]{}, db.NoRows(err, ErrNotFound)
	}

	rows, err := s.q.ListRuns(ctx, db.ListRunsParams{
		JourneyID: id,
		Contact:   db.Optional(filter.Contact),
		Status:    db.Optional(filter.Status),
		After:     db.Optional(filter.After),
		Lim:       filter.Limit + 1,
	})
	return db.NewPage(rows, err, filter.Limit, func(row db.ListRunsRow) (Run, error) {
		return runFromRow(row), nil
	})
}

func (s *Service) ContactRuns(ctx context.Context, contact, after string, limit int32) (db.Page[ContactRun], error) {
	c, err := s.q.ContactByExternalID(ctx, contact)
	if err != nil {
		return db.Page[ContactRun]{}, db.NoRows(err, contacts.ErrNotFound)
	}

	return s.runsOf(ctx, db.RunsOfParams{ContactID: &c.ID, After: db.Optional(after), Lim: limit + 1})
}

func (s *Service) ObjectRuns(
	ctx context.Context, ref contacts.ObjectRef, after string, limit int32,
) (db.Page[ContactRun], error) {
	o, err := s.q.Object(ctx, db.ObjectParams{Type: ref.Type, ExternalID: ref.ID})
	if err != nil {
		return db.Page[ContactRun]{}, db.NoRows(err, contacts.ErrNoObject)
	}

	return s.runsOf(ctx, db.RunsOfParams{ObjectID: &o.ID, After: db.Optional(after), Lim: limit + 1})
}

func (s *Service) runsOf(ctx context.Context, params db.RunsOfParams) (db.Page[ContactRun], error) {
	rows, err := s.q.RunsOf(ctx, params)
	return db.NewPage(rows, err, params.Lim-1, contactRunFromRow)
}

func (s *Service) Run(ctx context.Context, id string) (RunDetail, error) {
	row, err := s.q.Run(ctx, id)
	if err != nil {
		return RunDetail{}, db.NoRows(err, errRunNotFound)
	}

	steps, err := s.q.RunSteps(ctx, id)
	if err != nil {
		return RunDetail{}, err
	}

	d, err := parseDefinition(row.Definition)
	if err != nil {
		return RunDetail{}, err
	}

	out := RunDetail{
		Run: runFromRow(db.ListRunsRow{
			JourneyRun: row.JourneyRun,
			ExternalID: row.Contact.ExternalID,
			Email:      row.Contact.Email,
			ObjectType: row.ObjectType,
			Object:     row.Object,
			ObjectName: row.ObjectName,
		}),
		Steps: make([]RunStep, len(steps)),
	}
	if err := json.Unmarshal(row.EventData, &out.Event); err != nil {
		return RunDetail{}, err
	}

	nodes := d.nodes()
	for i, step := range steps {
		out.Steps[i] = RunStep{
			Step:          step.Step,
			Name:          nodes[step.Step].Name,
			EnteredAt:     step.EnteredAt,
			LeftAt:        step.LeftAt,
			Error:         step.Error,
			Outcome:       step.Outcome,
			MessageID:     step.MessageID,
			MessageStatus: step.MessageStatus,
		}
	}

	return out, nil
}

func contactRunFromRow(row db.RunsOfRow) (ContactRun, error) {
	d, err := parseDefinition(row.Definition)
	if err != nil {
		return ContactRun{}, err
	}

	out := ContactRun{
		Run: runFromRow(db.ListRunsRow{
			JourneyRun: row.JourneyRun,
			ExternalID: row.ExternalID,
			Email:      row.Email,
			ObjectType: row.ObjectType,
			Object:     row.Object,
			ObjectName: row.ObjectName,
		}),
		JourneyName: row.Journey,
	}
	if step := row.JourneyRun.Step; step != nil {
		out.StepName = d.nodes()[*step].Name
	}

	return out, nil
}

func runFromRow(row db.ListRunsRow) Run {
	out := Run{
		ID:          row.JourneyRun.ID,
		JourneyID:   row.JourneyRun.JourneyID,
		Version:     row.JourneyRun.Version,
		ContactID:   row.ExternalID,
		Email:       row.Email,
		ObjectName:  row.ObjectName,
		Status:      row.JourneyRun.Status,
		Step:        row.JourneyRun.Step,
		WakeAt:      row.JourneyRun.WakeAt,
		EnteredAt:   row.JourneyRun.EnteredAt,
		ConvertedAt: row.JourneyRun.ConvertedAt,
		FinishedAt:  row.JourneyRun.FinishedAt,
		ExitReason:  row.JourneyRun.ExitReason,
	}
	if row.Object != nil {
		out.Object = &contacts.ObjectRef{Type: *row.ObjectType, ID: *row.Object}
	}

	return out
}
