package forgejo

import "testing"

func TestEscape_ValueContainsReservedCharacters_EscapeValue(t *testing.T) {
	const value = "tenant name"

	got := escape(value)

	want := "tenant%20name"

	if got != want {
		t.Errorf("escape() = %q, want %q", got, want)
	}
}
