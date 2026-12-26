package config

import (
	"fmt"
	"os"
	"time"

	"github.com/nguiland/go-libs-commons/strconvutils"
	"github.com/nguiland/go-libs-commons/stringutils"
)

type Config struct {
	RegistryBackend string
	Retention       time.Duration
}

func New() (Config, error) {
	retention, err := retention()
	if err != nil {
		return Config{}, err
	}
	return Config{
		RegistryBackend: os.Getenv(envVarRegistryBackend),
		Retention:       retention,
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
