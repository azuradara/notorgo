package contacts

import (
	"encoding/json"
	"maps"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/azuradara/notorgo/internal/locale"
)

const maxEmailLength = 254

var (
	errInvalidEmail = huma.Error422UnprocessableEntity("invalid email address")

	domain = regexp.MustCompile(`^([\p{L}\p{N}]([\p{L}\p{N}-]*[\p{L}\p{N}])?\.)+[\p{L}\p{N}-]*\p{L}[\p{L}\p{N}-]*$`)
	phone  = regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`)

	withoutNulls = strings.NewReplacer(`\\`, `\\`, `\u0000`, "")
)

type Fields struct {
	Email      *string        `json:"email,omitempty" maxLength:"254" example:"ada@example.com"`
	Phone      *string        `json:"phone,omitempty" doc:"Phone number in E.164 format, e.g. +212600000000"`
	Locale     *string        `json:"locale,omitempty" doc:"BCP 47 language tag, e.g. fr or fr-MA" example:"en"`
	CreatedAt  *time.Time     `json:"created_at,omitempty" doc:"When the user signed up in your own system. Defaults to the first time the contact is saved"`
	Attributes map[string]any `json:"attributes,omitempty" doc:"Attributes that are merged with the saved ones. An 'email', 'phone', 'locale' or 'created_at' in here is saved as the field with that name" example:"{\"name\":\"Ada\",\"plan\":\"pro\"}"`
}

func (f *Fields) Normalize() error {
	if err := f.moveAttributes(); err != nil {
		return err
	}

	if f.Email != nil {
		email, err := NormalizeEmail(*f.Email)
		if err != nil {
			return err
		}

		f.Email = &email
	}

	if f.Locale != nil {
		if err := locale.Check(*f.Locale); err != nil {
			return err
		}
	}

	if f.Phone != nil && !IsPhone(*f.Phone) {
		return huma.Error422UnprocessableEntity("phone is not in E.164 format, e.g. +212600000000")
	}

	return nil
}

func (f *Fields) moveAttributes() error {
	attributes := maps.Clone(f.Attributes)
	for name, field := range map[string]**string{"email": &f.Email, "phone": &f.Phone, "locale": &f.Locale} {
		value := attributes[name]
		delete(attributes, name)
		if value == nil {
			continue
		}

		text, ok := value.(string)
		if !ok {
			return huma.Error422UnprocessableEntity(name + " is not a string")
		}

		if *field == nil {
			*field = &text
		}
	}

	value := attributes["created_at"]
	delete(attributes, "created_at")
	if value != nil {
		text, _ := value.(string)
		createdAt, err := time.Parse(time.RFC3339, text)
		if err != nil {
			return huma.Error422UnprocessableEntity("created_at is not a time in ISO 8601, e.g. 2026-01-31T09:00:00Z")
		}

		if f.CreatedAt == nil {
			f.CreatedAt = &createdAt
		}
	}

	f.Attributes = attributes
	return nil
}

func NormalizeEmail(s string) (string, error) {
	parsed, err := mail.ParseAddress(s)
	if err != nil {
		return "", errInvalidEmail
	}

	address := parsed.Address
	if len(address) > maxEmailLength || address != strings.TrimSpace(s) {
		return "", errInvalidEmail
	}

	if !domain.MatchString(address[strings.LastIndex(address, "@")+1:]) {
		return "", errInvalidEmail
	}

	return strings.ToLower(address), nil
}

func IsPhone(s string) bool { return phone.MatchString(s) }

func EncodeAttributes(attributes map[string]any) (json.RawMessage, error) {
	if attributes == nil {
		return json.RawMessage("{}"), nil
	}

	raw, err := json.Marshal(attributes)
	if err != nil {
		return nil, err
	}

	return json.RawMessage(withoutNulls.Replace(string(raw))), nil
}
