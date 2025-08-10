package postgres

import (
	"context"
	"errors"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
	"log/slog"
	"time"
)

type slogGormLogger struct {
	slog          *slog.Logger
	level         gormlogger.LogLevel
	slowThreshold time.Duration
}

func newGormLogger(slog *slog.Logger) *slogGormLogger {
	return &slogGormLogger{
		slog:          slog,
		level:         gormlogger.Info, // set default
		slowThreshold: 200 * time.Millisecond,
	}
}

func (l *slogGormLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	newLogger := *l
	newLogger.level = level
	return &newLogger
}

func (l *slogGormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	if l.level >= gormlogger.Info {
		l.slog.InfoContext(ctx, msg, data...)
	}
}

func (l *slogGormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if l.level >= gormlogger.Warn {
		l.slog.WarnContext(ctx, msg, data...)
	}
}

func (l *slogGormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	if l.level >= gormlogger.Error {
		l.slog.ErrorContext(ctx, msg, data...)
	}
}

func (l *slogGormLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	if l.level <= gormlogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()

	switch {
	case err != nil && l.level >= gormlogger.Error && !errors.Is(err, gorm.ErrRecordNotFound):
		l.slog.ErrorContext(ctx, "GORM query error",
			"sql", sql,
			"latency", elapsed,
			"rows", rows,
			"error", err)
	case elapsed > l.slowThreshold && l.slowThreshold != 0 && l.level >= gormlogger.Warn:
		l.slog.WarnContext(ctx, "GORM slow query",
			"sql", sql,
			"latency", elapsed,
			"rows", rows,
			"threshold", l.slowThreshold)
	case l.level >= gormlogger.Info:
		l.slog.InfoContext(ctx, "GORM query",
			"sql", sql,
			"latency", elapsed,
			"rows", rows)
	}
}
