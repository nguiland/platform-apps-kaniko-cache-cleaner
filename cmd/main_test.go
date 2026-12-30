package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/cleaner"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/config"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/forgejo"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/testutils"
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

	_, _, got := run(configSupplier, cleanerSupplier)

	testutils.AssertEqual(t, got, err)
	testutils.AssertEqual(t, calls, 0)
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

	_, _, got := run(configSupplier, cleanerSupplier)

	testutils.AssertEqual(t, got, err)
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

	scope, deleted, err := run(configSupplier, cleanerSupplier)

	testutils.AssertEqual(t, scope, fakeCleanerScope)
	testutils.AssertEqual(t, deleted, 2)
	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, calls, 1)
}

func TestMain_ConfigurationIsValid_RunCleanup(t *testing.T) {
	var requests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		username, password, ok := r.BasicAuth()

		testutils.AssertEqual(t, username, "bot")
		testutils.AssertEqual(t, password, "token")
		testutils.AssertTrue(t, ok)

		fmt.Fprint(w, "[]")
	}))
	defer server.Close()

	setForgejoEnvironment(t, server.URL)

	stdout, stderr, err := runMain(t)

	testutils.AssertNoError(t, err)
	testutils.AssertEqual(t, requests.Load(), 1)
	testutils.AssertEmpty(t, stderr)
	testutils.AssertJSON(
		t,
		stdout,
		testutils.NewJSONEqualArgs(slog.MessageKey, fmt.Sprintf(messageFormatCleanupComplete, 0)),
		testutils.NewJSONEqualArgs(slog.LevelKey, slog.LevelInfo.String()),
		testutils.NewJSONEqualArgs(logEntryKeyScope, fakeCleanerScope),
	)
}

func TestMain_RegistryReturnsError_ExitWithError(t *testing.T) {
	var requests atomic.Int32

	const registryErrorMessage = "internal server error"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		http.Error(w, registryErrorMessage, http.StatusInternalServerError)
	}))
	defer server.Close()

	setForgejoEnvironment(t, server.URL)

	stdout, stderr, err := runMain(t)

	exitErr, ok := err.(*exec.ExitError)

	testutils.AssertError(t, exitErr)
	testutils.AssertEqual(t, exitErr.ExitCode(), 1)
	testutils.AssertTrue(t, ok)
	testutils.AssertEqual(t, requests.Load(), 1)
	testutils.AssertEmpty(t, stdout)
	testutils.AssertJSON(
		t,
		stderr,
		testutils.NewJSONEqualArgs(slog.MessageKey, messageErrorHasOccurred),
		testutils.NewJSONEqualArgs(slog.LevelKey, slog.LevelError.String()),
		testutils.NewJSONStringContainsArgs(logEntryKeyError, registryErrorMessage),
	)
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
