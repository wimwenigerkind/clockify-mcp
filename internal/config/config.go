package config

import (
	"errors"
	"log/slog"
	"os"
)

type Config struct {
	APIKey         string
	APIBaseURL     string
	ReportsBaseURL string
	LogLevel       string
}

// Load reads the configuration from the environment only. A stdio server is
// started by its MCP client in an arbitrary working directory, so a config
// file there would be picked up by accident.
func Load() (Config, error) {
	cfg := Config{
		APIKey:         os.Getenv("CLOCKIFY_API_KEY"),
		APIBaseURL:     env("CLOCKIFY_API_BASE_URL", "https://api.clockify.me/api/v1"),
		ReportsBaseURL: env("CLOCKIFY_REPORTS_BASE_URL", "https://reports.api.clockify.me/v1"),
		LogLevel:       os.Getenv("LOG_LEVEL"),
	}
	if cfg.APIKey == "" {
		return cfg, errors.New("CLOCKIFY_API_KEY is required")
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Logger writes JSON to stderr: stdout carries the MCP protocol.
func Logger(level string) *slog.Logger {
	var l slog.Level
	if err := l.UnmarshalText([]byte(level)); err != nil {
		l = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: l}))
}
