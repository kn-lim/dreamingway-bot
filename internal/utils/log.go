package utils

import (
	"go.uber.org/zap"
)

// Logger is the global logger.
// It is nil until main sets it.
var Logger *zap.SugaredLogger

// NewLogger returns a logger that logs only errors, or also information if verbose is true.
func NewLogger(verbose bool) (*zap.SugaredLogger, error) {
	config := zap.NewProductionConfig()
	if verbose {
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	} else {
		config.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	}
	logger, err := config.Build()
	if err != nil {
		return nil, err
	}
	// nolint:errcheck
	defer logger.Sync()

	return logger.Sugar(), nil
}
