package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nguiland/go-libs-commons/stringutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/forgejo"
)

type cleanFunc func(context.Context, time.Time) (int, error)

func (f cleanFunc) Clean(ctx context.Context, now time.Time) (int, error) {
	return f(ctx, now)
}

const fakeCleanerScope = "tenant"

func (f cleanFunc) Scope() string {
	return fakeCleanerScope
}

var _ cleaner.Cleaner = cleanFunc(nil)

func newFakeCleanerSupplier(
	f cleanFunc,
	err error,
) func(config.Config) (cleaner.Cleaner, error) {
	return func(config.Config) (cleaner.Cleaner, error) {
		return f, err
	}
}

func TestRun_ConfigSupplierReturnsError_ReturnError(t *testing.T) {
	err := errors.New("invalid configuration")

	configSupplier := func() (config.Config, error) {
		return config.Config{}, err
	}

	calls := 0

	cleanerSupplier := newFakeCleanerSupplier(
		func(ctx context.Context, now time.Time) (int, error) {
			calls++
			return 0, nil
		},
		nil,
	)

	var stdout bytes.Buffer

	if got := run(configSupplier, cleanerSupplier, &stdout); got != err {
		t.Errorf("run() error = %v, want %v", got, err)
	}

	if calls != 0 {
		t.Errorf("Clean() was called %d times, want 0", calls)
	}
}

func TestRun_CleanerSupplierReturnsError_ReturnError(t *testing.T) {
	cfg := config.Config{
		RegistryBackend: "fakeRegistryBackend",
	}

	configSupplier := func() (config.Config, error) {
		return cfg, nil
	}

	err := fmt.Errorf("unsupported registry backend: %s", cfg.RegistryBackend)

	cleanerSupplier := newFakeCleanerSupplier(
		func(ctx context.Context, now time.Time) (int, error) {
			return 1, nil
		},
		err,
	)

	var stdout bytes.Buffer

	if got := run(configSupplier, cleanerSupplier, &stdout); got != err {
		t.Errorf("run() error = %v, want %v", got, err)
	}
}

func TestRun_ConfigurationIsValid_RunCleanup(t *testing.T) {
	cfg := config.Config{}

	configSupplier := func() (config.Config, error) {
		return cfg, nil
	}

	calls := 0

	cleanerSupplier := newFakeCleanerSupplier(
		func(ctx context.Context, now time.Time) (int, error) {
			calls++
			return 2, nil
		},
		nil,
	)

	var stdout bytes.Buffer

	err := run(configSupplier, cleanerSupplier, &stdout)

	if err != nil {
		t.Fatalf("run() returned unexpected error: %v", err)
	}

	want := fmt.Sprintf("Deleted 2 expired Kaniko cache versions for %s\n", fakeCleanerScope)
	if got := stdout.String(); got != want {
		t.Errorf("run() stdout = %s, want %s", got, want)
	}

	if calls != 1 {
		t.Errorf("Clean() was called %d times, want 1", calls)
	}
}

func TestMain_ConfigurationIsValid_RunCleanup(t *testing.T) {
	var requests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		if r.URL.Path != "/api/v1/packages/tenant" {
			t.Errorf("request path = %s, want %s", r.URL.Path, "/api/v1/packages/tenant")
		}

		if got := r.URL.Query().Get("q"); got != "kaniko-cache" {
			t.Errorf("request query parameter q = %s, want %s", got, "kaniko-cache")
		}

		username, password, ok := r.BasicAuth()
		if !ok || username != "bot" || password != "token" {
			t.Error("missing Forgejo credentials")
		}

		fmt.Fprint(w, "[]")
	}))
	defer server.Close()

	setForgejoEnvironment(t, server.URL)

	stdout, stderr, err := runMain(t)
	if err != nil {
		t.Fatalf("main() returned error: %v, stderr: %s", err, stderr)
	}

	if got := requests.Load(); got != 1 {
		t.Fatalf("unexpected request count: got %d, want 1", got)
	}

	want := "Deleted 0 expired Kaniko cache versions for tenant\n"
	if stdout != want {
		t.Fatalf("main() stdout = %s, want %s", stdout, want)
	}

	if stringutils.IsNotEmpty(stderr) {
		t.Fatalf("main() stderr = %s, want empty", stderr)
	}
}

func TestMain_RegistryReturnsError_ExitWithError(t *testing.T) {
	var requests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		http.Error(w, "internal server error", http.StatusInternalServerError)
	}))
	defer server.Close()

	setForgejoEnvironment(t, server.URL)

	stdout, stderr, err := runMain(t)

	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 1 {
		t.Fatalf("main() exit error = %v, want exit status 1", err)
	}

	if got := requests.Load(); got != 1 {
		t.Fatalf("unexpected request count: got %d, want 1", got)
	}

	if stringutils.IsNotEmpty(stdout) {
		t.Fatalf("main() stdout = %s, want empty", stdout)
	}

	var logEntry map[string]any

	if err := json.Unmarshal([]byte(stderr), &logEntry); err != nil {
		t.Fatalf("main() stderr is not valid JSON: %v", err)
	}

	if got := logEntry["msg"]; got != errorMessage {
		t.Errorf("main() log message = %v, want %s", got, errorMessage)
	}

	if got := logEntry["level"]; got != "ERROR" {
		t.Errorf("main() log level = %v, want %s", got, "ERROR")
	}

	if got := logEntry[errorKey]; got == nil {
		t.Errorf("main() log entry is missing %s", errorKey)
	}
}

func setForgejoEnvironment(t *testing.T, serverURL string) {
	t.Helper()

	t.Setenv(forgejo.EnvVarURL, serverURL)
	t.Setenv(forgejo.EnvVarOwner, "tenant")
	t.Setenv(forgejo.EnvVarUsername, "bot")
	t.Setenv(forgejo.EnvVarPassword, "token")
	t.Setenv(config.EnvVarRegistryBackend, config.BackendForgejo)
}

func runMain(t *testing.T) (string, string, error) {
	t.Helper()

	cmd := exec.Command(os.Args[0], "-test.run=^TestMainHelperProcess$")
	cmd.Env = append(os.Environ(), "GO_WANT_HELPER_PROCESS=1")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	return stdout.String(), stderr.String(), err
}

func TestMainHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}

	main()
	os.Exit(0)
}
