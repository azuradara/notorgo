package objects

import (
	"context"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/db"
)

var (
	ErrNoType = huma.Error404NotFound("object type not found")

	reserved = []string{
		"and", "blank", "contact", "empty", "event", "false", "forloop", "nil", "null", "object", "or", "organization",
		"preferences_url", "relationship", "tablerowloop", "trigger", "true", "unsubscribe_url", "value",
	}
)

type Type struct {
	Name string `json:"name" minLength:"1" maxLength:"50" pattern:"^[a-z][a-z0-9_]*$" example:"company"`
	TypeFields
}

type TypeFields struct {
	Label string `json:"label" minLength:"1" maxLength:"50" doc:"The plural name in the dashboard" example:"Companies"`
	Icon  string `json:"icon,omitempty" enum:"box,building-2,store,package,briefcase,folder,users,graduation-cap,book-open,house,map-pin,globe,car,truck,calendar,ticket,credit-card,file-text,laptop,server,heart,star,utensils,paw-print" doc:"The icon in the dashboard. The saved one is kept when it is left out, and a new type gets 'box'" example:"building-2"`
}

type TypeDetail struct {
	Type
	Attributes             []string `json:"attributes" doc:"The attribute names of its 1,000 newest objects" example:"[\"name\",\"plan\"]"`
	RelationshipAttributes []string `json:"relationship_attributes" doc:"The attribute names of the relationships of these objects" example:"[\"role\"]"`
}

func (s *Service) SaveType(ctx context.Context, in Type) (Type, error) {
	if slices.Contains(reserved, in.Name) {
		return in, huma.Error422UnprocessableEntity(in.Name + " is a reserved name")
	}

	t, err := s.q.SaveObjectType(ctx, db.SaveObjectTypeParams{Name: in.Name, Label: in.Label, Icon: db.Optional(in.Icon)})
	return Type{Name: t.Name, Label: t.Label, Icon: t.Icon}, err
}

func (s *Service) Types(ctx context.Context) ([]TypeDetail, error) {
	rows, err := s.q.ListObjectTypes(ctx)
	return db.Map(rows, err, func(r db.ListObjectTypesRow) TypeDetail {
		return TypeDetail{
			Type:                   Type{Name: r.Name, Label: r.Label, Icon: r.Icon},
			Attributes:             r.Attributes,
			RelationshipAttributes: r.RelationshipAttributes,
		}
	})
}

func (s *Service) DeleteType(ctx context.Context, name string) error {
	n, err := s.q.DeleteObjectType(ctx, name)
	return db.Found(n, db.Conflict(err, "", "the type still has objects"), ErrNoType)
}
