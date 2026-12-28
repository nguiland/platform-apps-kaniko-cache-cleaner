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
		RegistryBackend: os.Getenv(EnvVarRegistryBackend),
		Retention:       retention,
	}, nil
}

func retention() (time.Duration, error) {
	days := DefaultRetentionDays

	retentiondays := os.Getenv(EnvVarKanikoCacheRetentionDays)
	if stringutils.IsNotBlank(retentiondays) {
		parsedDays, err := strconvutils.ParseNumberInClosedInterval(
			retentiondays,
			MinRetentionDays,
			MaxRetentionDays,
		)
		if err != nil {
			return 0, fmt.Errorf("%s is invalid: %w", EnvVarKanikoCacheRetentionDays, err)
		}
		days = parsedDays
	}

	return time.Duration(days) * 24 * time.Hour, nil
}
