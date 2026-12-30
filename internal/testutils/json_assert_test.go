package testutils

import (
	"testing"
)

func TestAssertJSON_InputIsValidAndPredicatesEvaluateToTrue_ReturnWithoutFailure(t *testing.T) {
	input := `{"level":"INFO","msg":"application started"}`

	AssertJSON(
		t,
		input,
		NewJSONEqualArgs("level", "INFO"),
		NewJSONStringContainsArgs("msg", "started"),
	)
}

func TestNewJSONEqualArgs_ValuesAreEqual_ReturnTrue(t *testing.T) {
	args := NewJSONEqualArgs("level", "INFO")

	if !args.predicate("INFO") {
		t.Error("expected predicate to return true")
	}
}

func TestNewJSONEqualArgs_ValuesAreDifferent_ReturnFalse(t *testing.T) {
	args := NewJSONEqualArgs("level", "INFO")

	if args.predicate("ERROR") {
		t.Error("expected predicate to return false")
	}
}

func TestNewJSONEqualArgs_ValueIsDifferent_ReturnFailureMessage(t *testing.T) {
	args := NewJSONEqualArgs("level", "INFO")

	got := args.failureMessageFunc("ERROR")
	want := "got JSON[level]=ERROR, want INFO"

	if got != want {
		t.Errorf("got failure message %q, want %q", got, want)
	}
}

func TestNewJSONStringContainsArgs_StringContainsExpected_ReturnTrue(t *testing.T) {
	args := NewJSONStringContainsArgs("msg", "started")

	if !args.predicate("application started") {
		t.Error("expected predicate to return true")
	}
}

func TestNewJSONStringContainsArgs_StringDoesNotContainExpected_ReturnFalse(t *testing.T) {
	args := NewJSONStringContainsArgs("msg", "stopped")

	if args.predicate("application started") {
		t.Error("expected predicate to return false")
	}
}

func TestNewJSONStringContainsArgs_ValueIsNotString_ReturnFalse(t *testing.T) {
	args := NewJSONStringContainsArgs("msg", "started")

	if args.predicate(123) {
		t.Error("expected predicate to return false")
	}
}

func TestNewJSONStringContainsArgs_StringDoesNotContainExpected_ReturnFailureMessage(t *testing.T) {
	args := NewJSONStringContainsArgs("msg", "stopped")

	got := args.failureMessageFunc("application started")
	want := `got JSON[msg]=application started, want a string containing "stopped"`

	if got != want {
		t.Errorf("got failure message %q, want %q", got, want)
	}
}
