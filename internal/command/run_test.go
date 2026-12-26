package command

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
)

type cleanFunc func(context.Context, time.Time) (int, error)

func (f cleanFunc) Clean(ctx context.Context, now time.Time) (int, error) {
	return f(ctx, now)
}

func (f cleanFunc) Scope() string {
	return "tenant"
}

type errorWriter struct{ err error }

func (w errorWriter) Write([]byte) (int, error) { return 0, w.err }

func TestRun_CleanupSucceeds_ReportDeletedVersions(t *testing.T) {
	now := time.Now().UTC()
	var output bytes.Buffer
	ctx := context.Background()
	calls := 0
	c := cleanFunc(func(gotCtx context.Context, got time.Time) (int, error) {
		calls++
		if gotCtx != ctx || !got.Equal(now) {
			t.Errorf("Unexpected cleanup arguments: %v, %v", gotCtx, got)
		}
		return 3, nil
	})

	err := Run(ctx, c, now, &output)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || output.String() != "Deleted 3 expired Kaniko cache versions for tenant\n" {
		t.Fatalf("Unexpected cleanup result: calls=%d, output=%q", calls, output.String())
	}
}

func TestRun_CleanupFails_ReturnError(t *testing.T) {
	want := errors.New("cleanup failed")
	var output bytes.Buffer
	c := cleanFunc(func(context.Context, time.Time) (int, error) {
		return 1, want
	})
	err := Run(context.Background(), c, time.Now(), &output)
	if !errors.Is(err, want) || output.Len() != 0 {
		t.Fatalf("Expected cleanup error and no output, got %v and %q", err, output.String())
	}
}

func TestRun_OutputFails_ReturnError(t *testing.T) {
	want := errors.New("output failed")
	c := cleanFunc(func(context.Context, time.Time) (int, error) {
		return 0, nil
	})
	err := Run(context.Background(), c, time.Now(), errorWriter{err: want})
	if !errors.Is(err, want) {
		t.Fatalf("Expected output error, got %v", err)
	}
}
