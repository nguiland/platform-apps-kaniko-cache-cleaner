package config

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nguiland/go-libs-commons/stringutils"
)

func TestNewConfig_RetentionIsInvalid_ReturnError(t *testing.T) {
	t.Setenv(EnvVarKanikoCacheRetentionDays, "x")

	_, err := New()

	if err == nil {
		t.Fatalf("NewConfig() returned no error, want error")
	}
}

func TestNewConfig_RetentionIsValid_ReturnConfig(t *testing.T) {
	t.Setenv(EnvVarRegistryBackend, BackendForgejo)
	t.Setenv(EnvVarKanikoCacheRetentionDays, strconv.Itoa(MinRetentionDays))

	got, err := New()

	if err != nil {
		t.Fatalf("NewConfig() returned unexpected error: %v", err)
	}

	want := Config{
		RegistryBackend: BackendForgejo,
		Retention:       MinRetentionDays * 24 * time.Hour,
	}

	if got != want {
		t.Errorf("NewConfig() = %#v, want %#v", got, want)
	}

}

func TestRetention_EnvironmentVariableIsEmpty_ReturnDefaultDuration(t *testing.T) {
	t.Setenv(EnvVarKanikoCacheRetentionDays, stringutils.Empty)

	got, err := retention()
	if err != nil {
		t.Fatalf("retention() returned unexpected error: %v", err)
	}

	want := DefaultRetentionDays * 24 * time.Hour

	if got != want {
		t.Errorf("retention() = %v, want %v", got, want)
	}
}

func TestRetention_EnvironmentVariableIsValid_ReturnDuration(t *testing.T) {
	days := 2

	t.Setenv(EnvVarKanikoCacheRetentionDays, strconv.Itoa(days))

	got, err := retention()
	if err != nil {
		t.Fatalf("retention() returned unexpected error: %v", err)
	}

	want := time.Duration(days) * 24 * time.Hour

	if got != want {
		t.Errorf("retention() = %v, want %v", got, want)
	}
}

func TestRetention_EnvironmentVariableIsInvalid_ReturnError(t *testing.T) {
	t.Setenv(EnvVarKanikoCacheRetentionDays, "x")

	_, err := retention()
	if err == nil {
		t.Fatalf("retention() returned no error, want error")
	}

	if !strings.Contains(err.Error(), EnvVarKanikoCacheRetentionDays) {
		t.Errorf("retention() error = %v, want error containing %s",
			err, EnvVarKanikoCacheRetentionDays)
	}
}
