package logger

import (
	"fmt"
	"log"
	"os"
	"rootly-data-management-backend/internal/core/ports"
)

// standardLogger implements the Logger interface using Go's standard log package
// Format: timestamp level component operation details
// Example: 2024/01/15 10:30:45 INFO measurement_service store_measurement controller_id=sensor-01 success=true
type standardLogger struct {
	logger    *log.Logger
	component string
}

// NewStandardLogger creates a new standard logger instance
func NewStandardLogger(component string) ports.Logger {
	return &standardLogger{
		logger:    log.New(os.Stdout, "", log.LstdFlags),
		component: component,
	}
}

// NewDefaultLogger creates a logger with default component name
func NewDefaultLogger() ports.Logger {
	return NewStandardLogger("rootly")
}

// Info logs an informational message
func (l *standardLogger) Info(msg string, args ...interface{}) {
	if len(args) > 0 {
		l.logger.Printf("INFO %s %s", l.component, fmt.Sprintf(msg, args...))
	} else {
		l.logger.Printf("INFO %s %s", l.component, msg)
	}
}

// Error logs an error message
func (l *standardLogger) Error(msg string, args ...interface{}) {
	if len(args) > 0 {
		l.logger.Printf("ERROR %s %s", l.component, fmt.Sprintf(msg, args...))
	} else {
		l.logger.Printf("ERROR %s %s", l.component, msg)
	}
}

// Warn logs a warning message
func (l *standardLogger) Warn(msg string, args ...interface{}) {
	if len(args) > 0 {
		l.logger.Printf("WARN %s %s", l.component, fmt.Sprintf(msg, args...))
	} else {
		l.logger.Printf("WARN %s %s", l.component, msg)
	}
}

// Debug logs a debug message
func (l *standardLogger) Debug(msg string, args ...interface{}) {
	if len(args) > 0 {
		l.logger.Printf("DEBUG %s %s", l.component, fmt.Sprintf(msg, args...))
	} else {
		l.logger.Printf("DEBUG %s %s", l.component, msg)
	}
}
