package testutils

type fakeTestingT struct {
	failed bool
}

func (t *fakeTestingT) Helper() {
	// no-op
}

func (t *fakeTestingT) Error(...any) {
	t.fail()
}

func (t *fakeTestingT) Errorf(string, ...any) {
	t.fail()
}

func (t *fakeTestingT) Fatal(...any) {
	t.fail()
}

func (t *fakeTestingT) Fatalf(string, ...any) {
	t.fail()
}

func (t *fakeTestingT) fail() {
	t.failed = true
}
