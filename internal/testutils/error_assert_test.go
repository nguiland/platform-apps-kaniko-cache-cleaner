package testutils

import (
	"errors"
	"testing"
)

func TestAssertNoError_ErrorIsNil_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertNoError(fakeT, nil)

	if fakeT.failed {
		t.Error("AssertNoError() failed, want no failure")
	}
}

func TestAssertNoError_ErrorIsNotNil_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertNoError(fakeT, errors.New("test error"))

	if !fakeT.failed {
		t.Error("AssertNoError() did not fail, want failure")
	}
}

func TestAssertError_ErrorIsNotNil_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertError(fakeT, errors.New("test error"))

	if fakeT.failed {
		t.Error("AssertError() failed, want no failure")
	}
}

func TestAssertError_ErrorIsNil_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertError(fakeT, nil)

	if !fakeT.failed {
		t.Error("AssertError() did not fail, want failure")
	}
}
