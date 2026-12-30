package consent

import (
	"context"
	"encoding/json"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/db"
	"github.com/azuradara/notorgo/internal/locale"
)

type Label struct {
	Title       string `json:"title" minLength:"1" maxLength:"50" example:"Newsletter"`
	Description string `json:"description,omitempty" maxLength:"200" example:"News and offers, once a month"`
}

type Topic struct {
	Name string `json:"name" maxLength:"100" pattern:"^[a-z0-9_]+$" example:"newsletter"`
	TopicFields
}

type TopicFields struct {
	Default string           `json:"default" enum:"subscribed,unsubscribed" doc:"State of a contact who made no choice. It cannot be changed later"`
	Locales map[string]Label `json:"locales" minProperties:"1" doc:"Title and description on the preferences page"`
}

func (s *Service) SaveTopic(ctx context.Context, t Topic) (Topic, error) {
	if err := locale.CheckAll(t.Locales, s.locale); err != nil {
		return t, err
	}

	locales, err := json.Marshal(t.Locales)
	if err != nil {
		return t, err
	}

	_, err = s.q.SaveTopic(ctx, db.SaveTopicParams{
		Name:       t.Name,
		Subscribed: t.Default == subscribed,
		Locales:    locales,
	})
	return t, db.NoRows(err, huma.Error409Conflict("the default of a topic cannot be changed"))
}

func (s *Service) Topics(ctx context.Context) ([]Topic, error) {
	rows, err := s.q.ListTopics(ctx)
	return db.Try(rows, err, topicFromRow)
}

func (s *Service) CheckTopic(ctx context.Context, name string) error {
	exists, err := s.q.TopicExists(ctx, name)
	if err != nil {
		return err
	}

	if !exists {
		return unknownTopic(name)
	}

	return nil
}

func topicFromRow(row db.Topic) (Topic, error) {
	t := Topic{Name: row.Name, TopicFields: TopicFields{Default: unsubscribed}}
	if row.Subscribed {
		t.Default = subscribed
	}

	err := json.Unmarshal(row.Locales, &t.Locales)
	return t, err
}

func unknownTopic(name string) error {
	return huma.Error422UnprocessableEntity("unknown topic " + name)
}
