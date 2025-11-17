package logger

import (
	"os"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var log *zap.Logger

func init() {
	var err error
	config := zap.NewProductionConfig()
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	if os.Getenv("ENVIRONMENT") == "dev" {
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	log, err = config.Build()
	if err != nil {
		panic(err)
	}
}

type CorrelationIdOption func(*zap.Logger) *zap.Logger

func WithCorrelationId(c *gin.Context) CorrelationIdOption {
	return func(logger *zap.Logger) *zap.Logger {
		correlationId := c.Writer.Header().Get("correlationId")
		if correlationId != "" {
			return logger.With(zap.String("correlationId", correlationId))
		}
		return logger
	}
}

func Logger(options ...CorrelationIdOption) *zap.Logger {
	logger := log
	for _, opt := range options {
		logger = opt(logger)
	}
	return logger
}

func Info(msg string, fields ...zap.Field) {
	log.Info(msg, fields...)
}

func Error(msg string, fields ...zap.Field) {
	log.Error(msg, fields...)
}

func Debug(msg string, fields ...zap.Field) {
	log.Debug(msg, fields...)
}

func Warn(msg string, fields ...zap.Field) {
	log.Warn(msg, fields...)
}

func Fatal(msg string, fields ...zap.Field) {
	log.Fatal(msg, fields...)
}
