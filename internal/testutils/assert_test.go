package testutils

import "testing"

func TestAssertEqual_ValuesAreEqual_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertEqual(fakeT, 5, 5)

	if fakeT.failed {
		t.Error("AssertEqual() failed, want no failure")
	}
}

func TestAssertEqual_ValuesAreNotEqual_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertEqual(fakeT, 5, 10)

	if !fakeT.failed {
		t.Error("AssertEqual() did not fail, want failure")
	}
}

func TestAssertNotEqual_ValuesAreNotEqual_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertNotEqual(fakeT, "actual", "expected")

	if fakeT.failed {
		t.Error("AssertNotEqual() failed, want no failure")
	}
}

func TestAssertNotEqual_ValuesAreEqual_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertNotEqual(fakeT, "same", "same")

	if !fakeT.failed {
		t.Error("AssertNotEqual() did not fail, want failure")
	}
}

func TestAssertContains_SubstringIsPresent_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertContains(fakeT, "unexpected error", "error")

	if fakeT.failed {
		t.Error("AssertContains() failed, want no failure")
	}
}

func TestAssertContains_SubstringIsNotPresent_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertContains(fakeT, "unexpected error", "success")

	if !fakeT.failed {
		t.Error("AssertContains() did not fail, want failure")
	}
}

func TestAssertNotContains_SubstringIsNotPresent_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertNotContains(fakeT, "hello world", "goodbye")

	if fakeT.failed {
		t.Error("AssertNotContains() failed, want no failure")
	}
}

func TestAssertNotContains_SubstringIsPresent_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertNotContains(fakeT, "hello world", "world")

	if !fakeT.failed {
		t.Error("AssertNotContains() did not fail, want failure")
	}
}

func TestAssertTrue_ValueIsTrue_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertTrue(fakeT, true)

	if fakeT.failed {
		t.Error("AssertTrue() failed, want no failure")
	}
}

func TestAssertTrue_ValueIsFalse_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertTrue(fakeT, false)

	if !fakeT.failed {
		t.Error("AssertTrue() did not fail, want failure")
	}
}

func TestAssertFalse_ValueIsFalse_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertFalse(fakeT, false)

	if fakeT.failed {
		t.Error("AssertFalse() failed, want no failure")
	}
}

func TestAssertFalse_ValueIsTrue_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertFalse(fakeT, true)

	if !fakeT.failed {
		t.Error("AssertFalse() did not fail, want failure")
	}
}

func TestAssertNil_ValueIsNil_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertNil(fakeT, nil)

	if fakeT.failed {
		t.Error("AssertNil() failed, want no failure")
	}
}

func TestAssertNil_ValueIsTypedNil_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}
	var got *int

	AssertNil(fakeT, got)

	if fakeT.failed {
		t.Error("AssertNil() failed, want no failure")
	}
}

func TestAssertNil_ValueIsNotNil_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertNil(fakeT, 123)

	if !fakeT.failed {
		t.Error("AssertNil() did not fail, want failure")
	}
}

func TestAssertNotNil_ValueIsNotNil_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertNotNil(fakeT, 123)

	if fakeT.failed {
		t.Error("AssertNotNil() failed, want no failure")
	}
}

func TestAssertNotNil_ValueIsNil_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertNotNil(fakeT, nil)

	if !fakeT.failed {
		t.Error("AssertNotNil() did not fail, want failure")
	}
}

func TestAssertNotNil_ValueIsTypedNil_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}
	var got *int

	AssertNotNil(fakeT, got)

	if !fakeT.failed {
		t.Error("AssertNotNil() did not fail, want failure")
	}
}

func TestAssertEmpty_StringIsEmpty_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertEmpty(fakeT, "")

	if fakeT.failed {
		t.Error("AssertEmpty() failed, want no failure")
	}
}

func TestAssertEmpty_StringIsNotEmpty_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertEmpty(fakeT, "hello")

	if !fakeT.failed {
		t.Error("AssertEmpty() did not fail, want failure")
	}
}

func TestAssertNotEmpty_StringIsNotEmpty_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertNotEmpty(fakeT, "hello")

	if fakeT.failed {
		t.Error("AssertNotEmpty() failed, want no failure")
	}
}

func TestAssertNotEmpty_StringIsEmpty_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertNotEmpty(fakeT, "")

	if !fakeT.failed {
		t.Error("AssertNotEmpty() did not fail, want failure")
	}
}

func TestAssertBlank_StringIsBlank_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertBlank(fakeT, " \t\n")

	if fakeT.failed {
		t.Error("AssertBlank() failed, want no failure")
	}
}

func TestAssertBlank_StringIsNotBlank_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertBlank(fakeT, "hello")

	if !fakeT.failed {
		t.Error("AssertBlank() did not fail, want failure")
	}
}

func TestAssertNotBlank_StringIsNotBlank_Pass(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertNotBlank(fakeT, "hello")

	if fakeT.failed {
		t.Error("AssertNotBlank() failed, want no failure")
	}
}

func TestAssertNotBlank_StringIsBlank_Fail(t *testing.T) {
	fakeT := &fakeTestingT{}

	AssertNotBlank(fakeT, " \t\n")

	if !fakeT.failed {
		t.Error("AssertNotBlank() did not fail, want failure")
	}
}
