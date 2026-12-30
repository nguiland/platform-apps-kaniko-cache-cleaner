package errorutils

import (
	"errors"
	"testing"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/testutils"
)

func TestWrap_FormatAndErrorAreGiven_ReturnWrappedError(t *testing.T) {
	sentinelErr := errors.New("internal server error")

	const message = "an unexpected error has occurred"

	err := Wrap(message, sentinelErr)

	testutils.AssertError(t, err)

	testutils.AssertTrue(t, errors.Is(err, sentinelErr))

	want := message + ": " + sentinelErr.Error()

	testutils.AssertEqual(t, err.Error(), want)
}
