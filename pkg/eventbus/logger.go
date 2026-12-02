package eventbus

import (
	"log/slog"
	"sync/atomic"
)

var configuredLogger atomic.Pointer[slog.Logger]

// SetLogger selects the package logger. Nil restores the default logger.
func SetLogger(logger *slog.Logger) { configuredLogger.Store(logger) }
func logger() *slog.Logger {
	if l := configuredLogger.Load(); l != nil {
		return l
	}
	return slog.Default()
}
