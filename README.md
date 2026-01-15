# gwc-logging

`gwc-logging` is a flexible and configurable logging module for Go applications, built on top of `zap`.

## Features

- **Multiple Log Levels:** Supports standard log levels (Debug, Info, Warn, Error, etc.).
- **Configurable Output:** Log to the console, a file, or both.
- **JSON and Console Encoders:** Choose between structured JSON logging and human-readable console output.
- **Log Rotation:** Automatically rotate log files based on size, age, and number of backups.
- **Contextual Logging:** Easily add contextual fields to your logs.

## Installation

```bash
go get github.com/yannick2025-tech/gwc-logging
```

## Usage

### Basic Configuration

Refer to the `example/log.yaml` for a sample configuration.

### Initializing the Logger

See `example/main.go` for a full usage example.

```go
// Snippet for basic usage
import (
	"log"
	"github.com/yannick2025-tech/gwc-logging"
	"go.uber.org/zap"
)

func main() {
	err := logging.InitFromConfig("./log.yaml")
	if err != nil {
		log.Fatalf("Error initializing logger: %v\n", err)
	}
	logging.Info("This is an info message", zap.String("key", "value"))
}
```

## License

This project is licensed under the Apache 2.0 License. See the [LICENSE](LICENSE) file for details.

```