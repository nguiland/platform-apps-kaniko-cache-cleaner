package command

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
)

type cleanFunc func(context.Context, string, time.Time) (int, error)

func (f cleanFunc) Clean(ctx context.Context, scope string, now time.Time) (int, error) {
	return f(ctx, scope, now)
}

type errorWriter struct{ err error }

func (w errorWriter) Write([]byte) (int, error) { return 0, w.err }

func TestRun_CleanupSucceeds_ReportDeletedVersions(t *testing.T) {
	now := time.Now().UTC()
	var output bytes.Buffer
	ctx := context.Background()
	calls := 0
	c := cleanFunc(func(gotCtx context.Context, scope string, got time.Time) (int, error) {
		calls++
		if gotCtx != ctx || scope != "tenant" || !got.Equal(now) {
			t.Errorf("Unexpected cleanup arguments: %v, %q, %v", gotCtx, scope, got)
		}
		return 3, nil
	})

	err := Run(ctx, c, "tenant", now, &output)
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
	c := cleanFunc(func(context.Context, string, time.Time) (int, error) {
		return 1, want
	})
	err := Run(context.Background(), c, "tenant", time.Now(), &output)
	if !errors.Is(err, want) || output.Len() != 0 {
		t.Fatalf("Expected cleanup error and no output, got %v and %q", err, output.String())
	}
}

func TestRun_OutputFails_ReturnError(t *testing.T) {
	want := errors.New("output failed")
	c := cleanFunc(func(context.Context, string, time.Time) (int, error) {
		return 0, nil
	})
	err := Run(context.Background(), c, "tenant", time.Now(), errorWriter{err: want})
	if !errors.Is(err, want) {
		t.Fatalf("Expected output error, got %v", err)
	}
}
