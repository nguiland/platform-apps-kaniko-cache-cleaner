package config

import (
	"strconv"
	"testing"
	"time"

	"github.com/nguiland/go-libs-commons/stringutils"
	"github.com/nguiland/platform-apps-kaniko-cache-cleaner/internal/testutils"
)

func TestNewConfig_RetentionIsInvalid_ReturnError(t *testing.T) {
	t.Setenv(EnvVarKanikoCacheRetentionDays, "x")

	_, err := New()

	testutils.AssertError(t, err)
}

func TestNewConfig_RetentionIsValid_ReturnConfig(t *testing.T) {
	t.Setenv(EnvVarRegistryBackend, BackendForgejo)
	t.Setenv(EnvVarKanikoCacheRetentionDays, strconv.Itoa(MinRetentionDays))

	got, err := New()

	testutils.AssertNoError(t, err)

	want := Config{
		RegistryBackend: BackendForgejo,
		Retention:       MinRetentionDays * 24 * time.Hour,
	}

	testutils.AssertEqual(t, got, want)
}

func TestRetention_EnvironmentVariableIsEmpty_ReturnDefaultDuration(t *testing.T) {
	t.Setenv(EnvVarKanikoCacheRetentionDays, stringutils.Empty)

	got, err := retention()

	testutils.AssertNoError(t, err)

	want := DefaultRetentionDays * 24 * time.Hour

	testutils.AssertEqual(t, got, want)
}

func TestRetention_EnvironmentVariableIsValid_ReturnDuration(t *testing.T) {
	days := 2

	t.Setenv(EnvVarKanikoCacheRetentionDays, strconv.Itoa(days))

	got, err := retention()

	testutils.AssertNoError(t, err)

	want := time.Duration(days) * 24 * time.Hour

	testutils.AssertEqual(t, got, want)
}

func TestRetention_EnvironmentVariableIsInvalid_ReturnError(t *testing.T) {
	t.Setenv(EnvVarKanikoCacheRetentionDays, "x")

	_, err := retention()

	testutils.AssertError(t, err)
	testutils.AssertContains(t, err.Error(), EnvVarKanikoCacheRetentionDays)
}
