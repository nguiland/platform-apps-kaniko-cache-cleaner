package testutils

func AssertNoError(t TestingT, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func AssertError(t TestingT, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}
