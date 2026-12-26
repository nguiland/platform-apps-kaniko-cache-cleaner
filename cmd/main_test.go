package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
)

func TestMain_ConfigurationIsValid_QueryConfiguredOwner(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/api/v1/packages/tenant" || r.URL.Query().Get("q") != "kaniko-cache" {
			t.Errorf("Unexpected request: %s", r.URL.String())
		}
		username, password, ok := r.BasicAuth()
		if !ok || username != "bot" || password != "token" {
			t.Error("Missing Forgejo credentials")
		}
		fmt.Fprint(w, `[]`)
	}))
	defer server.Close()
	t.Setenv("FORGEJO_URL", server.URL)
	t.Setenv("FORGEJO_OWNER", "tenant")
	t.Setenv("FORGEJO_USERNAME", "bot")
	t.Setenv("FORGEJO_PASSWORD", "token")
	t.Setenv("REGISTRY_BACKEND", "")

	output, err := exec.Command("go", "run", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("Expected successful execution, got %v: %s", err, output)
	}
	if requests.Load() != 1 || string(output) != "Deleted 0 expired Kaniko cache versions for tenant\n" {
		t.Fatalf("Unexpected result: requests=%d, output=%q", requests.Load(), output)
	}
}

func TestMain_BackendIsUnsupported_ExitWithError(t *testing.T) {
	t.Setenv("REGISTRY_BACKEND", "unsupported")

	output, err := exec.Command("go", "run", ".").CombinedOutput()
	if err == nil || !strings.Contains(string(output), `Unsupported registry backend "unsupported"`) {
		t.Fatalf("Expected unsupported backend error, got %v: %s", err, output)
	}
}
