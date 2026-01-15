package logging

// LogLevel represents log levels using uint8 for better performance and extensibility
type LogLevel uint8

// Supported log levels
const (
	DebugLevel LogLevel = iota
	InfoLevel
	WarnLevel
	ErrorLevel
	PanicLevel
	FatalLevel
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case DebugLevel:
		return "Debug"
	case InfoLevel:
		return "Info"
	case WarnLevel:
		return "Warn"
	case ErrorLevel:
		return "Error"
	case PanicLevel:
		return "Panic"
	case FatalLevel:
		return "Fatal"
	default:
		return "unknown"
	}
}

// ParseLogLevel converts string to LogLevel
func ParseLogLevel(level string) LogLevel {
	switch level {
	case "Debug":
		return DebugLevel
	case "Info":
		return InfoLevel
	case "Warn":
		return WarnLevel
	case "Error":
		return ErrorLevel
	case "Panic":
		return PanicLevel
	case "Fatal":
		return FatalLevel
	default:
		return InfoLevel // Default level
	}
}
