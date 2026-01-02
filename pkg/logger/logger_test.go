//go:build !integration

package logger

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name string
		opts []Option
		want func(zerolog.Logger) bool
	}{
		{
			name: "default logger",
			opts: nil,
			want: func(l zerolog.Logger) bool {
				return l.GetLevel() == zerolog.InfoLevel
			},
		},
		{
			name: "debug level",
			opts: []Option{WithLevel(zerolog.DebugLevel)},
			want: func(l zerolog.Logger) bool {
				return l.GetLevel() == zerolog.DebugLevel
			},
		},
		{
			name: "with caller",
			opts: []Option{WithCaller(true)},
			want: func(_ zerolog.Logger) bool {
				return true // Just verify it doesn't panic
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := New(tt.opts...)
			if !tt.want(logger) {
				t.Errorf("logger configuration doesn't match expectations")
			}
		})
	}
}

func TestLogger_Levels(t *testing.T) {
	var buf bytes.Buffer

	log := New(
		WithOutput(&buf),
		WithLevel(zerolog.DebugLevel),
	)

	tests := []struct {
		name     string
		logFunc  func()
		expected string
	}{
		{
			name: "debug message",
			logFunc: func() {
				log.Debug().Msg("debug message")
			},
			expected: "debug message",
		},
		{
			name: "info message",
			logFunc: func() {
				log.Info().Msg("info message")
			},
			expected: "info message",
		},
		{
			name: "warn message",
			logFunc: func() {
				log.Warn().Msg("warn message")
			},
			expected: "warn message",
		},
		{
			name: "error message",
			logFunc: func() {
				log.Error().Msg("error message")
			},
			expected: "error message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			tt.logFunc()

			output := buf.String()
			if !strings.Contains(output, tt.expected) {
				t.Errorf("expected log output to contain %q, got %q", tt.expected, output)
			}
		})
	}
}

func TestLogger_StructuredLogging(t *testing.T) {
	var buf bytes.Buffer

	log := New(
		WithOutput(&buf),
		WithLevel(zerolog.InfoLevel),
	)

	log.Info().
		Str("user_id", "123").
		Int("count", 42).
		Bool("active", true).
		Msg("structured log")

	output := buf.String()
	expectedFields := []string{
		"user_id",
		"123",
		"count",
		"42",
		"active",
		"true",
		"structured log",
	}

	for _, field := range expectedFields {
		if !strings.Contains(output, field) {
			t.Errorf("expected log output to contain %q, got %q", field, output)
		}
	}
}

func TestLogger_WithError(t *testing.T) {
	var buf bytes.Buffer

	log := New(
		WithOutput(&buf),
		WithLevel(zerolog.ErrorLevel),
	)

	testErr := errors.New("test error")
	log.Err(testErr).Msg("error occurred")

	output := buf.String()
	if !strings.Contains(output, "test error") {
		t.Errorf("expected log output to contain error, got %q", output)
	}
}

func TestLogger_WithContext(t *testing.T) {
	var buf bytes.Buffer

	log := New(
		WithOutput(&buf),
		WithLevel(zerolog.InfoLevel),
	)

	childLog := log.With().Str("request_id", "abc-123").Logger()
	childLog.Info().Msg("request processed")

	output := buf.String()
	if !strings.Contains(output, "request_id") || !strings.Contains(output, "abc-123") {
		t.Errorf("expected log output to contain context field, got %q", output)
	}
}

func TestLogger_WithFields(t *testing.T) {
	var buf bytes.Buffer

	log := New(
		WithOutput(&buf),
		WithLevel(zerolog.InfoLevel),
		WithFields(map[string]interface{}{
			"service": "test-service",
			"version": "1.0.0",
		}),
	)

	log.Info().Msg("test message")

	output := buf.String()
	if !strings.Contains(output, "test-service") || !strings.Contains(output, "1.0.0") {
		t.Errorf("expected log output to contain default fields, got %q", output)
	}
}

func TestNoop(_ *testing.T) {
	log := Noop()

	// Should not panic
	log.Info().Msg("this should be discarded")
	log.Debug().Msg("this should be discarded")
	log.Error().Msg("this should be discarded")
}

func BenchmarkLogger_Info(b *testing.B) {
	log := New(
		WithOutput(&bytes.Buffer{}),
		WithLevel(zerolog.InfoLevel),
	)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		log.Info().
			Str("user_id", "123").
			Int("count", 42).
			Msg("benchmark message")
	}
}

func BenchmarkLogger_Disabled(b *testing.B) {
	log := New(
		WithOutput(&bytes.Buffer{}),
		WithLevel(zerolog.WarnLevel),
	)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		log.Debug().
			Str("user_id", "123").
			Int("count", 42).
			Msg("benchmark message")
	}
}
