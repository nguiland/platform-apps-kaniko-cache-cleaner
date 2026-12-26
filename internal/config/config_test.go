package config

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nguiland/go-libs-commons/stringutils"
)

func TestNewConfig_RetentionIsInvalid_ReturnError(t *testing.T) {
	t.Setenv(EnvVarKanikoCacheRetention, "x")

	_, err := New()

	if err == nil {
		t.Fatalf("NewConfig() did not return an error, want error")
	}
}

func TestNewConfig_RetentionIsValid_ReturnConfig(t *testing.T) {
	registryBackend := "forgejo"

	t.Setenv(EnvVarRegistryBackend, registryBackend)
	t.Setenv(EnvVarKanikoCacheRetention, strconv.Itoa(MinRetentionDays))

	got, err := New()

	if err != nil {
		t.Fatalf("NewConfig() returned unexpected error: %q", err)
	}

	want := Config{
		RegistryBackend: registryBackend,
		Retention:       MinRetentionDays * 24 * time.Hour,
	}

	if got != want {
		t.Errorf("NewConfig() = %#v, want %#v", got, want)
	}

}

func TestRetention_EnvironmentVariableIsEmpty_ReturnDefaultDuration(t *testing.T) {
	t.Setenv(EnvVarKanikoCacheRetention, stringutils.Empty)

	got, err := retention()
	if err != nil {
		t.Fatalf("retention() returned unexpected error: %q", err)
	}

	want := DefaultRetentionDays * 24 * time.Hour

	if got != want {
		t.Errorf("retention() = %q, want %q", got, want)
	}
}

func TestRetention_EnvironmentVariableIsValid_ReturnDuration(t *testing.T) {
	days := 2

	t.Setenv(EnvVarKanikoCacheRetention, strconv.Itoa(days))

	got, err := retention()
	if err != nil {
		t.Fatalf("retention() returned unexpected error: %q", err)
	}

	want := time.Duration(days) * 24 * time.Hour

	if got != want {
		t.Errorf("retention() = %q, want %q", got, want)
	}
}

func TestRetention_EnvironmentVariableIsInvalid_ReturnError(t *testing.T) {
	t.Setenv(EnvVarKanikoCacheRetention, "x")

	_, err := retention()
	if err == nil {
		t.Fatalf("retention() did not return an error, want error")
	}

	if !strings.Contains(err.Error(), EnvVarKanikoCacheRetention) {
		t.Errorf("retention() error = %q, want error containing %q",
			err, EnvVarKanikoCacheRetention)
	}
}
