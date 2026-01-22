package logging

import (
	"fmt"
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// ZapLogger implements Logger using zap
type ZapLogger struct {
	logger *zap.Logger
}

// NewZapLogger creates zap-based logger
func NewZapLogger(cfg *Config) (Logger, error) {
	cores := []zapcore.Core{}

	// Add stdout target
	if cfg.Target == StdoutTarget || cfg.Target == "" {
		cores = append(cores, createCore(zapcore.AddSync(os.Stdout), cfg))
	}

	// Add file target
	if cfg.Target == FileTarget && cfg.Filename != "" {

		if err := os.MkdirAll(filepath.Dir(cfg.Filename), 0755); err != nil {
			return nil, err
		}
		writer := &lumberjack.Logger{
			Filename:   cfg.Filename,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress,
			LocalTime:  cfg.LocalTime,
		}
		// Wrap lumberjack writer to implement WriteSyncer
		syncer := zapcore.AddSync(writer)
		cores = append(cores, createCore(syncer, cfg))
	}

	core := zapcore.NewTee(cores...)
	logger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(cfg.CallerSkip+1))

	return &ZapLogger{logger: logger}, nil
}

// createCore configures zap core
func createCore(writer zapcore.WriteSyncer, cfg *Config) zapcore.Core {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder

	var encoder zapcore.Encoder
	if cfg.Format == JSONFormat {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	level := zap.InfoLevel
	switch cfg.GetLogLevel() {
	case DebugLevel:
		level = zap.DebugLevel
	case WarnLevel:
		level = zap.WarnLevel
	case ErrorLevel:
		level = zap.ErrorLevel
	case PanicLevel:
		level = zap.PanicLevel
	case FatalLevel:
		level = zap.FatalLevel
	}

	return zapcore.NewCore(encoder, writer, level)
}

// Implement Logger interface
// Basic log interface.

func (l *ZapLogger) Debug(args ...any) {
	l.logger.Sugar().Debug(args...)
}

func (l *ZapLogger) Debugf(format string, args ...any) {
	l.logger.Sugar().Debugf(format, args...)
}

func (l *ZapLogger) Info(args ...any) {
	l.logger.Sugar().Info(args...)
}

func (l *ZapLogger) Infof(format string, args ...any) {
	l.logger.Sugar().Infof(format, args...)
}

func (l *ZapLogger) Warn(args ...any) {
	l.logger.Sugar().Warn(args...)
}

func (l *ZapLogger) Warnf(format string, args ...any) {
	l.logger.Sugar().Warnf(format, args...)
}

func (l *ZapLogger) Error(args ...any) {
	l.logger.Sugar().Error(args...)
}

func (l *ZapLogger) Errorf(format string, args ...any) {
	l.logger.Sugar().Errorf(format, args...)
}

func (l *ZapLogger) Panic(args ...any) {
	l.logger.Sugar().Panic(args...)
}

func (l *ZapLogger) Panicf(format string, args ...any) {
	l.logger.Sugar().Panicf(format, args...)
}

func (l *ZapLogger) Fatal(args ...any) {
	l.logger.Sugar().Fatal(args...)
}

func (l *ZapLogger) Fatalf(format string, args ...any) {
	l.logger.Sugar().Fatalf(format, args...)
}

// implement XXw interface like Debugw, Infow...

func (l *ZapLogger) Debugw(msg string, fields ...Field) {

	l.logger.Debug(msg, fields...)
}

func (l *ZapLogger) Infow(msg string, fields ...Field) {

	l.logger.Info(msg, fields...)
}

func (l *ZapLogger) Warnw(msg string, fields ...Field) {

	l.logger.Warn(msg, fields...)
}

func (l *ZapLogger) Errorw(msg string, fields ...Field) {

	l.logger.Error(msg, fields...)
}

func (l *ZapLogger) Panicw(msg string, fields ...Field) {

	l.logger.Panic(msg, fields...)
}

func (l *ZapLogger) Fatalw(msg string, fields ...Field) {

	l.logger.Fatal(msg, fields...)
}

func (l *ZapLogger) Close() error {
	return l.logger.Sync()
}

// With creates a new logger with additional context fields
func (l *ZapLogger) With(fields ...any) Logger {
	// Convert generic fields to zap fields
	zapFields := make([]zap.Field, 0, len(fields)/2)

	for i := 0; i < len(fields); i += 2 {
		if i+1 >= len(fields) {
			break
		}

		key, ok := fields[i].(string)
		if !ok {
			continue
		}

		value := fields[i+1]
		zapFields = append(zapFields, zap.Any(key, value))
	}

	return &ZapLogger{
		logger: l.logger.With(zapFields...),
	}
}

// WithFields creates a new logger with additional structured fields
// Use this when you have zap.Field types for type safety
// Example: logger.WithFields(String("trace_id", id), Int("count", 10))
func (l *ZapLogger) WithFields(fields ...Field) Logger {
	if len(fields) == 0 {
		return l
	}

	return &ZapLogger{
		logger: l.logger.With(fields...),
	}
}

func (l *ZapLogger) RawLog() any {
	return l.logger
}

// InitFromConfig initializes the global logger from a configuration file.
func InitFromConfig(path string) Logger {
	cfg := LoadConfig(path)

	logger, err := NewZapLogger(cfg)
	if err != nil {
		panic(fmt.Errorf("failed to create zap logger: %w", err))
	}

	return logger
}
