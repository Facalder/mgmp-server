package utils

import (
	"os"

	"github.com/joho/godotenv"
)

func init() {
	LoadEnv()
}

func LoadEnv() {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	envFiles := []string{".env"}
	if env == "production" {
		envFiles = append([]string{".env.production"}, envFiles...)
	} else {
		envFiles = append([]string{".env.development"}, envFiles...)
	}

	for _, file := range envFiles {
		if _, err := os.Stat(file); err == nil {
			err := godotenv.Load(file)
			if err != nil {
				Log.Error().Err(err).Str("file", file).Msg("Error loading env file")
			} else {
				Log.Info().Str("file", file).Msg("Environment variables loaded successfully")
				return
			}
		}
	}

	Log.Warn().Msg("No matching .env file found, using system environment variables")
}

func GetEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
