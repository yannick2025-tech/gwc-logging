package logging_test

import (
	"sync"
	"testing"
	"time"

	logging "github.com/yannick2025-tech/gwc-logging"
)

func TestLoggerWithContext(t *testing.T) {
	cfg := logging.DefaultConfig()
	logger, err := logging.NewZapLogger(cfg)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// Create logger with request context
	requestLogger := logger.With(
		"request_id", "req-12345",
		"user_id", "john_doe",
		"endpoint", "/api/user",
	)

	// Log with context
	requestLogger.Info("Request started")
	requestLogger.Debug("Processing data")
	requestLogger.Info("Request completed")
}

func TestConcurrentLoggingWithContext(t *testing.T) {
	cfg := logging.DefaultConfig()
	baseLogger, err := logging.NewZapLogger(cfg)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer baseLogger.Close()

	var wg sync.WaitGroup
	start := time.Now()

	// Simulate 100 concurrent requests
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(requestID int) {
			defer wg.Done()

			// Create request-specific logger
			reqLogger := baseLogger.With(
				"request_id", requestID,
				"start_time", time.Now().Format(time.RFC3339),
			)

			// Simulate request processing
			reqLogger.Info("Request started")
			time.Sleep(10 * time.Millisecond) // Simulate work

			// Add more context during processing
			userLogger := reqLogger.With("user_id", "user_"+string(rune(requestID)))
			userLogger.Info("Processing user data")

			// Complete request
			reqLogger.With("duration", time.Since(start)).Info("Request completed")
		}(i)
	}

	wg.Wait()
}

func TestNestedContext(t *testing.T) {
	cfg := logging.DefaultConfig()
	logger, err := logging.NewZapLogger(cfg)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	// Create nested context loggers
	serviceLogger := logger.With("service", "user-api", "version", "1.2.0")
	requestLogger := serviceLogger.With("request_id", "req-67890")
	userLogger := requestLogger.With("user_id", "jane_doe")

	// Log with different context levels
	serviceLogger.Info("Service started")
	requestLogger.Info("Request received")
	userLogger.Info("User authenticated")

	// Override context in specific log
	userLogger.With("action", "logout").Info("User logged out")
}

func TestPerformanceWithContext(t *testing.T) {
	cfg := logging.DefaultConfig()
	logger, err := logging.NewZapLogger(cfg)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Close()

	start := time.Now()
	const iterations = 10

	// Without context
	t.Run("WithoutContext", func(t *testing.T) {
		for i := 0; i < iterations; i++ {
			logger.Info("Processing data")
		}
	})

	// With context
	t.Run("WithContext", func(t *testing.T) {
		contextLogger := logger.With("request_id", "perf-test")
		for i := 0; i < iterations; i++ {
			contextLogger.Info("Processing data")
		}
	})

	// With dynamic context
	t.Run("WithDynamicContext", func(t *testing.T) {
		for i := 0; i < iterations; i++ {
			logger.With("iteration", i).Info("Processing data")
		}
	})

	t.Logf("Completed %d iterations in %v", iterations, time.Since(start))
}
