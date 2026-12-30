package testutils

import (
	"reflect"
	"strings"

	"github.com/nguiland/go-libs-commons/stringutils"
)

func AssertEqual[T comparable](t TestingT, got, want T) {
	t.Helper()

	if got != want {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

func AssertNotEqual[T comparable](t TestingT, got, want T) {
	t.Helper()

	if got == want {
		t.Errorf("got %#v, want a different value", got)
	}
}

func AssertContains(t TestingT, got, want string) {
	t.Helper()

	if !strings.Contains(got, want) {
		t.Errorf("expected %q to contain %q", got, want)
	}
}

func AssertNotContains(t TestingT, got, want string) {
	t.Helper()

	if strings.Contains(got, want) {
		t.Errorf("expected %q not to contain %q", got, want)
	}
}

func AssertTrue(t TestingT, got bool) {
	t.Helper()

	if !got {
		t.Error("got false, want true")
	}
}

func AssertFalse(t TestingT, got bool) {
	t.Helper()

	if got {
		t.Error("got true, want false")
	}
}

func AssertNil(t TestingT, got any) {
	t.Helper()

	if !isNil(got) {
		t.Errorf("got %#v, want nil", got)
	}
}

func AssertNotNil(t TestingT, got any) {
	t.Helper()

	if isNil(got) {
		t.Error("got nil, want non-nil")
	}
}

func AssertEmpty(t TestingT, got string) {
	t.Helper()

	if !stringutils.IsEmpty(got) {
		t.Errorf("got %q, want empty string", got)
	}
}

func AssertNotEmpty(t TestingT, got string) {
	t.Helper()

	if !stringutils.IsNotEmpty(got) {
		t.Error("got empty string, want non-empty string")
	}
}

func AssertBlank(t TestingT, got string) {
	t.Helper()

	if !stringutils.IsBlank(got) {
		t.Errorf("got %q, want blank string", got)
	}
}

func AssertNotBlank(t TestingT, got string) {
	t.Helper()

	if !stringutils.IsNotBlank(got) {
		t.Error("got blank string, want non-blank string")
	}
}

func isNil(value any) bool {
	if value == nil {
		return true
	}

	v := reflect.ValueOf(value)

	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return v.IsNil()
	default:
		return false
	}
}
