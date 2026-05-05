package utils

import (
	"os"
	"path/filepath"

	"github.com/rs/zerolog"
)

var Log zerolog.Logger

func init() {
	zerolog.TimeFieldFormat = "02:01:2006 | 15:04:05"

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	logDir := "logs"
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		_ = os.MkdirAll(logDir, 0755)
	}

	logFileName := "dev-logs.txt"
	if env == "production" {
		logFileName = "prod-logs.txt"
	}

	logFile, err := os.OpenFile(filepath.Join(logDir, logFileName), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		Log = zerolog.New(os.Stderr).With().Timestamp().Logger()
		Log.Error().Err(err).Msg("failed to open log file, falling back to stderr")
		return
	}

	Log = zerolog.New(logFile).With().Timestamp().Logger()
}
