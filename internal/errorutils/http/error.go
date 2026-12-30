package errorutils

import (
	"errors"
	"fmt"
)

type Error struct {
	StatusCode int
	Message    string
}

func (e *Error) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Message)
}

func IsStatus(err error, status int) bool {
	var httpErr *Error
	return errors.As(err, &httpErr) && httpErr.StatusCode == status
}
