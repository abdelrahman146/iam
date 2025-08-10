package shared

import (
	"log/slog"
	"os"
)

type LoggerConfig struct {
	Level string
	Env   string
}

type LoggerOption func(*LoggerConfig)

func WithEnv(env string) LoggerOption {
	return func(cfg *LoggerConfig) {
		if env != "" {
			cfg.Env = env
		}
	}
}

func WithLogLevel(level string) LoggerOption {
	return func(cfg *LoggerConfig) {
		if level != "" {
			cfg.Level = level
		}
	}
}

// NewLogger initializes and returns a new slog.Logger instance.
func NewLogger(opts ...LoggerOption) *slog.Logger {
	cfg := &LoggerConfig{
		Level: "info",
		Env:   "dev",
	}
	for _, opt := range opts {
		opt(cfg)
	}

	var logLvl slog.Level
	switch cfg.Level {
	case "debug":
		logLvl = slog.LevelDebug
	case "info":
		logLvl = slog.LevelInfo
	case "warn":
		logLvl = slog.LevelWarn
	case "error":
		logLvl = slog.LevelError
	default:
		logLvl = slog.LevelInfo
	}

	var handler slog.Handler
	if cfg.Env == "prod" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLvl})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLvl})
	}
	l := slog.New(handler)
	return l
}
