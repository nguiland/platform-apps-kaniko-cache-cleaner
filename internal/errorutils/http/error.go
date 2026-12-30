package errorutils

import (
	"errors"
	"fmt"
)

type Error struct {
	StatusCode int
	Message    string
}

var _ error = (*Error)(nil)

func New(statusCode int, message string) *Error {
	return &Error{
		StatusCode: statusCode,
		Message:    message,
	}
}

func (e *Error) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Message)
}

func IsStatus(err error, status int) bool {
	var httpErr *Error
	return errors.As(err, &httpErr) && httpErr.StatusCode == status
}
