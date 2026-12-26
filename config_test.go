package main

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nguiland/go-libs-commons/stringutils"
)

func TestRetention_EnvironmentVariableIsEmpty_ReturnDefaultDuration(t *testing.T) {
	t.Setenv(envVarKanikoCacheRetention, stringutils.Empty)

	got, err := retention()
	if err != nil {
		t.Fatalf("retention() returned unexpected error: %q", err)
	}

	want := defaultRetentionDays * 24 * time.Hour

	if got != want {
		t.Errorf("retention() = %q, want %q", got, want)
	}
}

func TestRetention_EnvironmentVariableIsValid_ReturnDuration(t *testing.T) {
	days := 2

	t.Setenv(envVarKanikoCacheRetention, strconv.Itoa(days))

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
	t.Setenv(envVarKanikoCacheRetention, "x")

	_, err := retention()
	if err == nil {
		t.Fatalf("retention() did not return an error, want error")
	}

	if !strings.Contains(err.Error(), envVarKanikoCacheRetention) {
		t.Errorf("retention() error = %q, want error containing %q",
			err, envVarKanikoCacheRetention)
	}
}
