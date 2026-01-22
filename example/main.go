package main

import (
	"fmt"
	"log"
	"time"

	logging "github.com/yannick2025-tech/gwc-logging"
)

func main() {
	// 1. Initialize the global logger from a YAML file
	logger := logging.InitFromConfig("./example/log.yaml")

	defer logger.Close() // Ensure the global logger is synced before exiting

	// 2. Use the package-level functions for logging
	logger.Info("This is an info message via global logger", logging.String("key", "value"))
	logger.Debug("This is a debug message via global logger", logging.Int("number", 123))
	logger.Warn("This is a warning message via global logger", logging.Duration("duration", 5*time.Second))
	logger.Error("This is an error message via global logger", logging.Error(fmt.Errorf("something went wrong")))

	// 3. You can still create and use a separate, non-global logger instance
	customConfig := logging.DefaultConfig()
	customConfig.LevelStr = "info"
	customConfig.Format = logging.JSONFormat
	customConfig.Target = logging.StdoutTarget
	customConfig.CallerSkip = 0 // Adjust caller skip for custom logger if needed

	customLogger, err := logging.NewZapLogger(customConfig)
	if err != nil {
		log.Fatalf("Error creating custom logger: %v", err)
	}
	defer customLogger.Close()
	customLogger.Infow("This is a custom logger message", logging.String("source", "custom"))
}
