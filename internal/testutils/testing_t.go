package testutils

import "testing"

type TestingT interface {
	Helper()
	Error(args ...any)
	Errorf(format string, args ...any)
	Fatal(args ...any)
	Fatalf(format string, args ...any)
}

var _ TestingT = (*testing.T)(nil)
