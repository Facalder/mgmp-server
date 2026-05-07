package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"
)

var Log zerolog.Logger

func init() {
	zerolog.TimeFieldFormat = "02:01:2006 | 15:04:05"

	env := GetEnv("APP_ENV", "development")

	logDir := "logs"
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		_ = os.MkdirAll(logDir, 0755)
	}

	logFileName := "dev-logs.txt"
	if env == "production" {
		logFileName = "prod-logs.txt"
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	} else {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}

	logFile, err := os.OpenFile(filepath.Join(logDir, logFileName), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		Log = zerolog.New(os.Stderr).With().Timestamp().Logger()
		Log.Error().Err(err).Msg("failed to open log file, falling back to stderr")
		return
	}

	loggerCtx := zerolog.New(logFile).With().
		Timestamp().
		Caller().
		Str("env", env)

	if env == "development" {
		Log = zerolog.New(zerolog.MultiLevelWriter(
			zerolog.ConsoleWriter{
				Out:        os.Stdout,
				TimeFormat: "02:01:2006 | 15:04:05",
				NoColor:    false,
			},
			logFile,
		)).With().
			Timestamp().
			Caller().
			Str("env", env).
			Logger()
	} else {
		Log = loggerCtx.Logger()
	}
}

func RequestLogger() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()

		latency := time.Since(start)
		status := c.Response().StatusCode()

		var event *zerolog.Event
		switch {
		case status >= 400:
			event = Log.Error()
		case err != nil:
			event = Log.Warn()
		default:
			event = Log.Info()
		}

		if err != nil {
			event.Err(err)
		}

		event.
			Str("ip", c.IP()).
			Str("method", c.Method()).
			Str("path", c.Path()).
			Int("status", status).
			Dur("latency", latency).
			Str("ua", c.Get("User-Agent")).
			Msg("API_REQUEST")

		if err != nil {
			return fmt.Errorf("request handler error: %w", err)
		}

		return nil
	}
}
