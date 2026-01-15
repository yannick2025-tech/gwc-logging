package main

import (
	"fmt"
	"log"
	"time"

	logging "github.com/yannick2025-tech/gwc-logging"
	"go.uber.org/zap"
)

func main() {
	// 1. Load configuration from a YAML file
	// The path is relative to the directory project root where go.mod is located
	config := logging.LoadConfig("example/log.yaml")

	// 2. Create a new logger instance using the loaded configuration
	logger, err := logging.NewZapLogger(config)
	if err != nil {
		log.Fatalf("Error creating logger: %v", err)
	}
	defer logger.Close() // Ensure the logger is synced before exiting

	// 3. Use the created logger instance for logging
	logger.Info("This is an info message", zap.String("key", "value"))
	logger.Debug("This is a debug message", zap.Int("number", 123))
	logger.Warn("This is a warning message", zap.Duration("duration", 5*time.Second))
	logger.Error("This is an error message", zap.Error(fmt.Errorf("something went wrong")))

	// You can also create a new logger instance with specific options
	customConfig := logging.DefaultConfig()
	customConfig.LevelStr = "info"
	customConfig.Format = logging.JSONFormat
	customConfig.Target = logging.StdoutTarget

	customLogger, err := logging.NewZapLogger(customConfig)
	if err != nil {
		log.Fatalf("Error creating custom logger: %v", err)
	}
	defer customLogger.Close()
	customLogger.Infow("This is a custom logger message", zap.String("source", "custom"))
}
