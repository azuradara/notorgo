package locale

import (
	"time"

	"github.com/danielgtaylor/huma/v2"
	"golang.org/x/text/language"
)

func Check(tag string) error {
	if t, err := language.Raw.Parse(tag); err != nil || t.String() != tag || len(tag) > 35 {
		return huma.Error422UnprocessableEntity("locale " + tag + " is not a BCP 47 language tag, e.g. fr or fr-MA")
	}

	return nil
}

func CheckAll[T any](all map[string]T, required string) error {
	if _, ok := all[required]; !ok {
		return huma.Error422UnprocessableEntity("locale " + required + " is missing")
	}

	for tag := range all {
		if err := Check(tag); err != nil {
			return err
		}
	}

	return nil
}

func CheckTimezone(name string) error {
	if _, err := time.LoadLocation(name); err != nil || name == "Local" {
		return huma.Error422UnprocessableEntity("unknown timezone " + name)
	}

	return nil
}
