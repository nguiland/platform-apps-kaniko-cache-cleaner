package urlutils

import (
	"testing"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/testutils"
)

func TestEscape_ValueContainsReservedCharacters_EscapeValue(t *testing.T) {
	const value = "tenant name"

	got := Escape(value)

	want := "tenant%20name"

	testutils.AssertEqual(t, got, want)
}
