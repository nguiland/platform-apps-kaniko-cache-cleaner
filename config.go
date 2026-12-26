package main

import (
	"fmt"
	"os"
	"time"

	"github.com/nguiland/go-libs-commons/strconvutils"
	"github.com/nguiland/go-libs-commons/stringutils"
)

const (
	defaultRetention = 30 * 24 * time.Hour
	minRetentionDays = 1
	maxRetentionDays = 365
)

const envVarKanikoCacheRetention = "KANIKO_CACHE_RETENTION"

func retention() (time.Duration, error) {
	cacheRetention := os.Getenv(envVarKanikoCacheRetention)

	if stringutils.IsBlank(cacheRetention) {
		return defaultRetention, nil
	}

	days, err := strconvutils.ParseNumberInClosedInterval(
		cacheRetention,
		minRetentionDays,
		maxRetentionDays,
	)
	if err != nil {
		return 0, fmt.Errorf("%s is invalid: %w", envVarKanikoCacheRetention, err)
	}

	return time.Duration(days) * 24 * time.Hour, nil
}
