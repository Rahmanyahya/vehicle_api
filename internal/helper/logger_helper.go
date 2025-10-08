package helper

import (
	"go.uber.org/zap"
)
func LogMessage(logger *zap.Logger, contest, scope, message, level string) {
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