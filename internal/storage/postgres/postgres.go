package postgres

import (
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type Config struct {
	logger      gormlogger.Interface
	dsn         string
	autoMigrate []interface{}
}

type Option func(*Config)

func WithLogger(logger *slog.Logger, level string) Option {
	return func(config *Config) {
		gormLevel := mapLogLevel(level)
		config.logger = newGormLogger(logger).LogMode(gormLevel)
	}
}

func WithLogLevel(level string) Option {
	return func(config *Config) {
		config.logger = gormlogger.Default.LogMode(mapLogLevel(level))
	}
}

func WithDSN(dsn string) Option {
	return func(config *Config) {
		config.dsn = dsn
	}
}

func WithURI(uri string) Option {
	return func(config *Config) {
		parsedURL, err := url.Parse(uri)
		if err != nil {
			panic(fmt.Sprintf("invalid postgres uri: %s, %v", uri, err))
		}

		if parsedURL.Scheme != "postgres" && parsedURL.Scheme != "postgresql" {
			panic(fmt.Sprintf("invalid postgres uri: %s", uri))
		}

		var dsnParts []string

		// Handle host and port
		if host := parsedURL.Hostname(); host != "" {
			dsnParts = append(dsnParts, fmt.Sprintf("host=%s", host))
		}
		if port := parsedURL.Port(); port != "" {
			dsnParts = append(dsnParts, fmt.Sprintf("port=%s", port))
		}

		// Handle user and password
		if user := parsedURL.User.Username(); user != "" {
			dsnParts = append(dsnParts, fmt.Sprintf("user=%s", user))
		}
		if pass, isSet := parsedURL.User.Password(); isSet {
			dsnParts = append(dsnParts, fmt.Sprintf("password=%s", pass))
		}

		// Handle database name
		if dbname := strings.TrimPrefix(parsedURL.Path, "/"); dbname != "" {
			dsnParts = append(dsnParts, fmt.Sprintf("dbname=%s", dbname))
		}

		// Handle all other options from the query string
		for key, values := range parsedURL.Query() {
			// DSNs typically use the first value for a given key
			if len(values) > 0 {
				dsnParts = append(dsnParts, fmt.Sprintf("%s=%s", key, values[0]))
			}
		}
		config.dsn = strings.Join(dsnParts, " ")
	}
}

func WithAutoMigrate(autoMigrate []interface{}) Option {
	return func(config *Config) {
		config.autoMigrate = autoMigrate
	}
}

// New initializes and returns a new GORM database instance.
func New(opts ...Option) (*gorm.DB, error) {
	cfg := &Config{
		logger: gormlogger.Default.LogMode(gormlogger.Silent),
		dsn:    "host=localhost user=postgres password=postgres dbname=iam port=5432 sslmode=disable",
	}
	for _, opt := range opts {
		opt(cfg)
	}
	db, err := gorm.Open(postgres.Open(cfg.dsn), &gorm.Config{
		Logger: cfg.logger,
	})
	if err != nil {
		return nil, err
	}

	if cfg.autoMigrate != nil {
		err = db.AutoMigrate(cfg.autoMigrate...)
		if err != nil {
			return nil, err
		}
	}

	return db, nil
}

// --- utils ---
func mapLogLevel(level string) gormlogger.LogLevel {
	gormLevel := gormlogger.Silent
	switch level {
	case "debug":
		gormLevel = gormlogger.Info
	case "info":
		gormLevel = gormlogger.Info
	case "warn":
		gormLevel = gormlogger.Warn
	case "error":
		gormLevel = gormlogger.Error
	}
	return gormLevel
}
