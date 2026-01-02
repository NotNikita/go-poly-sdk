// Package logger provides convenient configuration for zerolog.
//
// This package simplifies zerolog setup with common configurations
// while exposing zerolog.Logger directly for full API access.
//
// # Basic Usage
//
// Create a logger with default settings:
//
//	import "github.com/NotNikita/go-poly-sdk/pkg/logger"
//
//	log := logger.New()
//	log.Info().Msg("application started")
//
// # Configuration
//
// Configure the logger with options:
//
//	log := logger.New(
//	    logger.WithLevel(zerolog.DebugLevel),
//	    logger.WithCaller(true),
//	    logger.WithField("service", "go-poly-sdk"),
//	)
//
// # Structured Logging
//
// Use zerolog's API directly:
//
//	log.Info().
//	    Str("order_id", "abc123").
//	    Float64("price", 0.52).
//	    Int("quantity", 100).
//	    Msg("order placed")
//
// # Context Loggers
//
// Create child loggers with additional context:
//
//	requestLog := log.With().Str("request_id", "xyz789").Logger()
//	requestLog.Info().Msg("processing request")
//
// # Error Logging
//
//	if err := placeOrder(); err != nil {
//	    log.Err(err).
//	        Str("order_id", "abc123").
//	        Msg("failed to place order")
//	}
//
// # Development vs Production
//
// For development (human-readable output):
//
//	log := logger.New(
//	    logger.WithPretty(true),
//	    logger.WithLevel(zerolog.DebugLevel),
//	)
//
// For production (JSON output):
//
//	log := logger.New(
//	    logger.WithLevel(zerolog.InfoLevel),
//	)
//
// # Performance
//
// This package uses zerolog which provides zero-allocation logging.
// See https://github.com/rs/zerolog for full documentation.
package logger
