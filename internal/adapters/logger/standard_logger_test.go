package logger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"rootly-data-management-backend/internal/adapters/logger"
)

func TestStandardLogger_Info(t *testing.T) {
	// Given
	logger := logger.NewStandardLogger("test_component")

	// When - capture output (this is a simple test, in real scenarios you'd use a buffer)
	// For now, just verify no panics occur
	assert.NotPanics(t, func() {
		logger.Info("test message key1=value1 key2=value2")
	})
}

func TestStandardLogger_Error(t *testing.T) {
	// Given
	logger := logger.NewStandardLogger("test_component")

	// When
	assert.NotPanics(t, func() {
		logger.Error("test error message key1=value1", "additional_error_details")
	})
}

func TestStandardLogger_Warn(t *testing.T) {
	// Given
	logger := logger.NewStandardLogger("test_component")

	// When
	assert.NotPanics(t, func() {
		logger.Warn("test warning message key1=value1")
	})
}

func TestStandardLogger_Debug(t *testing.T) {
	// Given
	logger := logger.NewStandardLogger("test_component")

	// When
	assert.NotPanics(t, func() {
		logger.Debug("test debug message key1=value1")
	})
}

func TestStandardLogger_WithArguments(t *testing.T) {
	// Given
	logger := logger.NewStandardLogger("test_component")

	// When - test with formatted arguments
	assert.NotPanics(t, func() {
		logger.Info("user logged in user_id=%s action=%s", "user123", "login")
		logger.Error("database error operation=%s table=%s", "insert", "measurements")
	})
}

func TestNewDefaultLogger(t *testing.T) {
	// Given & When
	logger := logger.NewDefaultLogger()

	// Then
	assert.NotNil(t, logger)

	// When - test basic functionality
	assert.NotPanics(t, func() {
		logger.Info("default logger test")
	})
}

func TestLoggerFormatConsistency(t *testing.T) {
	// This test verifies that the logger format is consistent
	// In a real implementation, you'd capture the output and verify the format

	logger := logger.NewStandardLogger("test_service")

	// Test that all logging methods work with the same format
	assert.NotPanics(t, func() {
		logger.Info("operation_completed operation=store_measurement status=success")
		logger.Error("operation_failed operation=query_measurements error=timeout")
		logger.Warn("resource_warning resource=memory usage=85%")
		logger.Debug("debug_info trace_id=abc123 user_id=user456")
	})
}

// TestLoggerLevels tests that different log levels work appropriately
func TestLoggerLevels(t *testing.T) {
	logger := logger.NewStandardLogger("test_levels")

	// All levels should work without panicking
	t.Run("InfoLevel", func(t *testing.T) {
		assert.NotPanics(t, func() {
			logger.Info("info level test")
		})
	})

	t.Run("ErrorLevel", func(t *testing.T) {
		assert.NotPanics(t, func() {
			logger.Error("error level test")
		})
	})

	t.Run("WarnLevel", func(t *testing.T) {
		assert.NotPanics(t, func() {
			logger.Warn("warn level test")
		})
	})

	t.Run("DebugLevel", func(t *testing.T) {
		assert.NotPanics(t, func() {
			logger.Debug("debug level test")
		})
	})
}
