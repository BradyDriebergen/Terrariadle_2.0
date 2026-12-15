package config

import (
	"errors"
	"fmt"
	"os"
	"terrariadle-backend/internal/domain"
	"time"
)

type Config struct {
	MongoURI      string
	Port          string
	DBName        string
	ResetSchedule domain.NextResetFunc
}

func Load() (Config, error) {
	var errs []error

	required := func(key string) string {
		v := os.Getenv(key)
		if v == "" {
			errs = append(errs, fmt.Errorf("%s not set", key))
		}
		return v
	}

	cfg := Config{
		MongoURI:      required("MONGODB_URI"),
		Port:          required("SERVER_PORT"),
		DBName:        required("DB_NAME"),
		ResetSchedule: domain.DailyAtMidnight,
	}

	if Dev {
		if raw := required("REFRESH_INTERVAL"); raw != "" {
			interval, err := time.ParseDuration(raw)
			switch {
			case err != nil:
				errs = append(errs, fmt.Errorf("REFRESH_INTERVAL invalid (got %q): %w", raw, err))
			case interval < 30*time.Second:
				errs = append(errs, fmt.Errorf("REFRESH_INTERVAL too small: %s (min 30s)", interval))
			default:
				cfg.ResetSchedule = domain.Every(interval)
			}
		}
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
