package logger

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

// Config holds configuration for creating a logger.
type Config struct {
	Level      zerolog.Level
	Output     io.Writer
	Pretty     bool
	Caller     bool
	TimeFormat string
	Fields     map[string]interface{}
}

// Option is a function that modifies Config.
type Option func(*Config)

// WithLevel sets the logging level.
func WithLevel(level zerolog.Level) Option {
	return func(c *Config) {
		c.Level = level
	}
}

// WithOutput sets the output writer.
func WithOutput(w io.Writer) Option {
	return func(c *Config) {
		c.Output = w
	}
}

// WithPretty enables pretty printing (human-readable output).
func WithPretty(pretty bool) Option {
	return func(c *Config) {
		c.Pretty = pretty
	}
}

// WithCaller enables caller information in logs.
func WithCaller(caller bool) Option {
	return func(c *Config) {
		c.Caller = caller
	}
}

// WithTimeFormat sets the time format for timestamps.
func WithTimeFormat(format string) Option {
	return func(c *Config) {
		c.TimeFormat = format
	}
}

// WithField adds a default field to all log messages.
func WithField(key string, value interface{}) Option {
	return func(c *Config) {
		if c.Fields == nil {
			c.Fields = make(map[string]interface{})
		}
		c.Fields[key] = value
	}
}

// WithFields adds multiple default fields to all log messages.
func WithFields(fields map[string]interface{}) Option {
	return func(c *Config) {
		if c.Fields == nil {
			c.Fields = make(map[string]interface{})
		}
		for k, v := range fields {
			c.Fields[k] = v
		}
	}
}

// New creates a new zerolog.Logger with the given options.
func New(opts ...Option) zerolog.Logger {
	// Default configuration
	cfg := &Config{
		Level:      zerolog.InfoLevel,
		Output:     os.Stdout,
		Pretty:     false,
		Caller:     false,
		TimeFormat: time.RFC3339,
	}

	// Apply options
	for _, opt := range opts {
		opt(cfg)
	}

	// Configure zerolog
	zerolog.TimeFieldFormat = cfg.TimeFormat

	// Create output writer
	output := cfg.Output
	if cfg.Pretty {
		output = zerolog.ConsoleWriter{
			Out:        cfg.Output,
			TimeFormat: cfg.TimeFormat,
		}
	}

	// Create logger
	zlog := zerolog.New(output).
		Level(cfg.Level).
		With().
		Timestamp()

	// Add caller if enabled
	if cfg.Caller {
		zlog = zlog.Caller()
	}

	// Add default fields
	for key, value := range cfg.Fields {
		zlog = zlog.Interface(key, value)
	}

	return zlog.Logger()
}

// Noop creates a no-op logger that discards all log messages.
func Noop() zerolog.Logger {
	return zerolog.Nop()
}
