package logging

import (
	"fmt"
	"os"
	"time"

	"github.com/goccy/go-yaml"
	projectroot "github.com/yannick2025-tech/gwc-projectroot"
)

// OutputFormat defines log output formats
type OutputFormat string

const (
	JSONFormat OutputFormat = "json"
	TextFormat OutputFormat = "text"
)

// OutputTarget defines log output destinations
type OutputTarget string

const (
	StdoutTarget OutputTarget = "stdout"
	FileTarget   OutputTarget = "file"
)

// Config contains logging configuration
type Config struct {
	LevelStr      string        `yaml:"level"`          // Log level string representation
	Format        OutputFormat  `yaml:"format"`         // Output format
	Target        OutputTarget  `yaml:"target"`         // Output destination
	Filename      string        `yaml:"filename"`       // Log file name
	MaxSize       int           `yaml:"max_size"`       // Max file size in MB
	MaxBackups    int           `yaml:"max_backups"`    // Max number of old log files
	MaxAge        int           `yaml:"max_age"`        // Max days to retain old files
	Compress      bool          `yaml:"compress"`       // Compress old log files
	LocalTime     bool          `yaml:"local_time"`     // Use local time
	CallerSkip    int           `yaml:"caller_skip"`    // Caller skip count
	FlushInterval time.Duration `yaml:"flush_interval"` // Buffer flush interval
}

// GetLogLevel returns parsed LogLevel
func (c *Config) GetLogLevel() LogLevel {
	return ParseLogLevel(c.LevelStr)
}

// configInternal handles TOML decoding
type configInternal struct {
	LevelStr      string        `yaml:"level"`
	Format        OutputFormat  `yaml:"format"`
	Target        OutputTarget  `yaml:"target"`
	Filename      string        `yaml:"filename"`
	MaxSize       int           `yaml:"max_size"`
	MaxBackups    int           `yaml:"max_backups"`
	MaxAge        int           `yaml:"max_age"`
	Compress      bool          `yaml:"compress"`
	LocalTime     bool          `yaml:"local_time"`
	CallerSkip    int           `yaml:"caller_skip"`
	FlushInterval time.Duration `yaml:"flush_interval"`
}

// DefaultConfig returns default configuration
func DefaultConfig() *Config {
	return &Config{
		LevelStr:      "info",
		Format:        TextFormat,
		Target:        StdoutTarget,
		Filename:      "logs/app-default.log",
		MaxSize:       200,
		MaxBackups:    20,
		MaxAge:        20,
		Compress:      true,
		LocalTime:     true,
		CallerSkip:    0,
		FlushInterval: 5 * time.Second,
	}
}

// LoadConfig loads configuration from file
func LoadConfig(path string) *Config {
	absPath := projectroot.ResolvePath(path)
	fmt.Println("absPath = ", absPath)

	// 加载默认配置
	cfg := DefaultConfig()

	// 检查文件是否存在
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		// 如果文件不存在，不再 panic，而是直接返回默认配置（取决于业务逻辑，这里按 TOML 版本的逻辑保持不变）
		panic(fmt.Sprintf("Config file does not exist: %s", path))
	}

	// 读取文件内容
	data, err := os.ReadFile(absPath)
	if err != nil {
		panic(fmt.Sprintf("Failed to read config file: %v", err))
	}

	// 使用 yaml.Unmarshal 直接将文件内容解码到 cfg 结构体
	// 这将覆盖 cfg 中的默认值。
	if err := yaml.Unmarshal(data, cfg); err != nil {
		// 关键：如果配置文件格式不正确 (例如，仍然是等号=而不是冒号:)，这里会报错。
		panic(fmt.Sprintf("Failed to decode config file (YAML parsing error): %v", err))
	}

	return cfg
}
