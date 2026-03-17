package logger

import (
	"log/slog"
	"os"
)

type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Fatal(msg string, args ...interface{})
}
type slogLogger struct {
	logger *slog.Logger
}

func New(level, format string) Logger {
	var handler slog.Handler
	var logLevel slog.Level
	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}
	opts := &slog.HandlerOptions{
		Level: logLevel,
	}
	switch format {
	case "json":
		handler = slog.NewJSONHandler(os.Stdout, opts)
	case "text":
		handler = slog.NewTextHandler(os.Stdout, opts)
	default:
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}
	logger := slog.New(handler)
	return &slogLogger{logger: logger}
}
func (l *slogLogger) Debug(msg string, args ...interface{}) {
	l.logger.Debug(msg, args...)
}
func (l *slogLogger) Info(msg string, args ...interface{}) {
	l.logger.Info(msg, args...)
}
func (l *slogLogger) Warn(msg string, args ...interface{}) {
	l.logger.Warn(msg, args...)
}
func (l *slogLogger) Error(msg string, args ...interface{}) {
	l.logger.Error(msg, args...)
}
func (l *slogLogger) Fatal(msg string, args ...interface{}) {
	l.logger.Error("FATAL: "+msg, args...)
	os.Exit(1)
}
