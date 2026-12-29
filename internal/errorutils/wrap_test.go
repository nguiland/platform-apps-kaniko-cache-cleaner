package errorutils

import (
	"errors"
	"testing"
)

func TestWrap_FormatAndErrorAreGiven_ReturnWrappedError(t *testing.T) {
	sentinelErr := errors.New("internal server error")

	const message = "an unexpected error has occurred"

	err := Wrap(message, sentinelErr)

	if err == nil {
		t.Fatal("wrapError() returned no error, want error")
	}

	if !errors.Is(err, sentinelErr) {
		t.Errorf("wrapError() returned error %v, want error wrapping %v", err, sentinelErr)
	}

	want := message + ": " + sentinelErr.Error()

	if got := err.Error(); got != want {
		t.Errorf("wrapError() returned unexpected error: got %q, want %q", got, want)
	}
}
