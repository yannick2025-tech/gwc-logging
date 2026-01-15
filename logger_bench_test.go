package logging_test

import (
	"testing"
	"time"

	logging "github.com/yannick2025-tech/gwc-logging"

	"go.uber.org/zap"
)

func BenchmarkLoggingMethods(b *testing.B) {
	cfg := logging.DefaultConfig()
	cfg.Target = "none"
	logger, _ := logging.NewZapLogger(cfg)
	defer logger.Close()

	// set timer, exclude the init time.
	b.ResetTimer()

	b.Run("InterfaceAny", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			logger.Info("Interface log",
				"traceId", int32(100000+i),
				"latency", 15*time.Millisecond,
			)
		}
	})

	b.Run("TypedFields", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			logger.Infow("Typed log",
				logging.Int32("traceId", int32(100000+i)),
				logging.Duration("latency", 15*time.Millisecond),
			)
		}
	})

	b.Run("DirectZap", func(b *testing.B) {
		// convert any interface to *zap.Logger
		direct, _ := logger.RawLog().(*zap.Logger)
		for i := 0; i < b.N; i++ {
			direct.Info("Direct zap log",
				zap.Int32("traceId", int32(100000+i)),
				zap.Duration("latency", 15*time.Millisecond),
			)
		}
	})
}
