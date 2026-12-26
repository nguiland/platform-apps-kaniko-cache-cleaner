package main

import (
	"fmt"
	"os"
	"time"

	"github.com/nguiland/go-libs-commons/strconvutils"
	"github.com/nguiland/go-libs-commons/stringutils"
)

func retention() (time.Duration, error) {
	days := defaultRetentionDays

	cacheRetention := os.Getenv(envVarKanikoCacheRetention)
	if stringutils.IsNotBlank(cacheRetention) {
		parsedDays, err := strconvutils.ParseNumberInClosedInterval(
			cacheRetention,
			minRetentionDays,
			maxRetentionDays,
		)
		if err != nil {
			return 0, fmt.Errorf("%s is invalid: %w", envVarKanikoCacheRetention, err)
		}
		days = parsedDays
	}

	return time.Duration(days) * 24 * time.Hour, nil
}
