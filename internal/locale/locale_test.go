package locale_test

import (
	"testing"

	"github.com/azuradara/notorgo/internal/locale"
)

func TestCheck(t *testing.T) {
	for _, tag := range []string{"fr", "fr-MA", "es-419", "zh-Hant-TW"} {
		if err := locale.Check(tag); err != nil {
			t.Error(err)
		}
	}

	for _, tag := range []string{"", "f", "FR", "fr_MA", "fr-ma", "fra", "french", "xx"} {
		if locale.Check(tag) == nil {
			t.Errorf("%q was accepted", tag)
		}
	}
}
