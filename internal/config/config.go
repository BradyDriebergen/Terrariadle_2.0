package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"terrariadle-backend/internal/domain"
	"time"
)

type Config struct {
	MongoURI      string
	Port          string
	DBName        string
	LogLevel      slog.Level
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
		LogLevel:      slog.LevelInfo,
		ResetSchedule: domain.DailyAtMidnight,
	}

	if rawLevel := os.Getenv("LOG_LEVEL"); rawLevel != "" {
		var lvl slog.Level
		if err := lvl.UnmarshalText([]byte(rawLevel)); err != nil {
			errs = append(errs, fmt.Errorf("LOG_LEVEL invalid (got %q): want DEBUG, INFO, WARN, or ERROR", rawLevel))
		} else {
			cfg.LogLevel = lvl
		}
	}

	if Dev {
		if rawInterval := required("REFRESH_INTERVAL"); rawInterval != "" {
			interval, err := time.ParseDuration(rawInterval)
			switch {
			case err != nil:
				errs = append(errs, fmt.Errorf("REFRESH_INTERVAL invalid (got %q): %w", rawInterval, err))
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
