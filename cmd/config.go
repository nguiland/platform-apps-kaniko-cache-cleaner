package main

import (
	"fmt"
	"os"
	"time"

	"github.com/nguiland/go-libs-commons/strconvutils"
	"github.com/nguiland/go-libs-commons/stringutils"
)

type config struct {
	registryBackend string
	retention       time.Duration
}

func newConfig() (config, error) {
	retention, err := retention()
	if err != nil {
		return config{}, err
	}
	return config{
		registryBackend: os.Getenv(envVarRegistryBackend),
		retention:       retention,
	}, nil
}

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
