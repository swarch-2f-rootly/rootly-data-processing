package ports

// Logger defines the interface for logging operations
// This allows for technology-agnostic logging that can be easily replaced or mocked
type Logger interface {
	// Info logs an informational message
	Info(msg string, args ...interface{})

	// Error logs an error message
	Error(msg string, args ...interface{})

	// Warn logs a warning message
	Warn(msg string, args ...interface{})

	// Debug logs a debug message
	Debug(msg string, args ...interface{})
}
