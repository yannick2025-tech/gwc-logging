// Package logging implements a high performance logger using zaplog as underlying log.
package logging

// Logger defines the common logging any
type Logger interface {
	Debug(args ...any)
	Debugf(format string, args ...any)
	Info(args ...any)
	Infof(format string, args ...any)
	Warn(args ...any)
	Warnf(format string, args ...any)
	Error(args ...any)
	Errorf(format string, args ...any)
	Panic(args ...any)
	Panicf(format string, args ...any)
	Fatal(args ...any)
	Fatalf(format string, args ...any)

	// Structured logging with typed fields
	Debugw(msg string, fields ...Field)
	Infow(msg string, fields ...Field)
	Warnw(msg string, fields ...Field)
	Errorw(msg string, fields ...Field)
	Panicw(msg string, fields ...Field)
	Fatalw(msg string, fields ...Field)

	// With creates a new logger with additional key-value context fields
	With(fields ...any) Logger
	// WithFields creates a new logger with additional typed fields
	WithFields(fields ...Field) Logger

	// Direct would use the under logger directly.
	RawLog() any

	// Close releases logging resources
	Close() error
}
