package logger

import (
	"sync"

	"go.uber.org/zap"
)

var (
	logInstance *zap.Logger
	once        sync.Once
)

// InitLogger menginisialisasi logger sekali, bisa dipanggil di main
func InitLogger(mode string) error {
	var err error
	once.Do(func() {
		if mode == "development" {
			logInstance, err = zap.NewDevelopment() // readable + warna
		} else {
			logInstance, err = zap.NewProduction() // JSON structured
		}
	})
	return err
}

// GetLogger mengembalikan instance logger, pastikan sudah dipanggil InitLogger sebelumnya
func GetLogger() *zap.Logger {
	return logInstance
}

// LogMessage helper untuk log dengan contest, scope, message
func LogMessage(contest, scope, message, level string) {
	logger := GetLogger()
	if logger == nil {
		panic("Logger not initialized. Call InitLogger first.")
	}

	switch level {
	case "info":
		logger.Info(message,
			zap.String("contest", contest),
			zap.String("scope", scope),
		)
	case "warn":
		logger.Warn(message,
			zap.String("contest", contest),
			zap.String("scope", scope),
		)
	case "error":
		logger.Error(message,
			zap.String("contest", contest),
			zap.String("scope", scope),
		)
	default:
		logger.Info(message,
			zap.String("contest", contest),
			zap.String("scope", scope),
		)
	}
}
