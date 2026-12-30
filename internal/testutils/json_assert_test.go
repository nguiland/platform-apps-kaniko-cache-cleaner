package testutils

import "testing"

func TestAssertJSON_InputIsValidAndPredicatesEvaluateToTrue_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	input := `{"level":"INFO","msg":"application started"}`

	AssertJSON(
		fakeT,
		input,
		NewJSONEqualArgs("level", "INFO"),
		NewJSONStringContainsArgs("msg", "started"),
	)

	if fakeT.failed {
		t.Error("AssertJSON() failed, want no failure")
	}
}

func TestAssertJSON_InputIsInvalid_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertJSON(fakeT, `{"level":`)

	if !fakeT.failed {
		t.Error("AssertJSON() did not fail, want failure")
	}
}

func TestAssertJSON_ArgumentsAreEmpty_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertJSON(fakeT, `{"level":"INFO"}`)

	if fakeT.failed {
		t.Error("AssertJSON() failed, want no failure")
	}
}

func TestAssertJSON_KeyDoesNotExist_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertJSON(
		fakeT,
		`{"level":"INFO"}`,
		NewJSONEqualArgs("missing", "INFO"),
	)

	if !fakeT.failed {
		t.Error("AssertJSON() did not fail, want failure")
	}
}

func TestAssertJSON_PredicateEvaluatesToFalse_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertJSON(
		fakeT,
		`{"level":"ERROR"}`,
		NewJSONEqualArgs("level", "INFO"),
	)

	if !fakeT.failed {
		t.Error("AssertJSON() did not fail, want failure")
	}
}

func TestAssertJSON_OnePredicateFails_EvaluateRemainingPredicates(t *testing.T) {
	fakeT := &fakeTestingT{}
	var secondPredicateEvaluated bool

	AssertJSON(
		fakeT,
		`{"level":"ERROR","msg":"application started"}`,
		NewJSONEqualArgs("level", "INFO"),
		JSONAssertArgs{
			key: "msg",
			predicate: func(value any) bool {
				secondPredicateEvaluated = true
				return true
			},
			failureMessageFunc: func(any) string {
				return "unexpected failure"
			},
		},
	)

	if !fakeT.failed {
		t.Error("AssertJSON() did not fail, want failure")
	}

	if !secondPredicateEvaluated {
		t.Error("AssertJSON() did not evaluate the remaining predicate")
	}
}

func TestNewJSONEqualArgs_ValuesAreEqual_ReturnTrue(t *testing.T) {
	args := NewJSONEqualArgs("level", "INFO")

	if !args.predicate("INFO") {
		t.Error("predicate returned false, want true")
	}
}

func TestNewJSONEqualArgs_ValuesAreDifferent_ReturnFalse(t *testing.T) {
	args := NewJSONEqualArgs("level", "INFO")

	if args.predicate("ERROR") {
		t.Error("predicate returned true, want false")
	}
}

func TestNewJSONEqualArgs_ValuesHaveDifferentTypes_ReturnFalse(t *testing.T) {
	args := NewJSONEqualArgs("level", "INFO")

	if args.predicate(123) {
		t.Error("predicate returned true, want false")
	}
}

func TestNewJSONEqualArgs_ValueIsUncomparable_ReturnFalse(t *testing.T) {
	args := NewJSONEqualArgs("level", "INFO")

	if args.predicate(map[string]any{"level": "INFO"}) {
		t.Error("predicate returned true, want false")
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
		t.Error("predicate returned false, want true")
	}
}

func TestNewJSONStringContainsArgs_StringDoesNotContainExpected_ReturnFalse(t *testing.T) {
	args := NewJSONStringContainsArgs("msg", "stopped")

	if args.predicate("application started") {
		t.Error("predicate returned true, want false")
	}
}

func TestNewJSONStringContainsArgs_ValueIsNotString_ReturnFalse(t *testing.T) {
	args := NewJSONStringContainsArgs("msg", "started")

	if args.predicate(123) {
		t.Error("predicate returned true, want false")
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
