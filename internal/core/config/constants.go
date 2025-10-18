package config

import "time"

// Service configuration constants
const (
	// AsyncProcessingBufferSize defines the buffer size for the async processing channel
	// This determines how many measurements can be queued for async processing
	AsyncProcessingBufferSize = 1000

	// OperationTimeout defines the timeout for individual operations
	// Used for database operations and external service calls
	OperationTimeout = 30 * time.Second

	// ValidationTimeout defines the timeout for validation operations
	// Used when validating measurements and parameters
	ValidationTimeout = 1 * time.Millisecond

	// SyncFallbackTimeout defines the timeout for synchronous fallback operations
	// When async processing fails, this is the grace period before abandoning the operation
	SyncFallbackTimeout = 1 * time.Second

	// ServerReadTimeout defines the maximum duration for reading the entire request
	ServerReadTimeout = 15 * time.Second

	// ServerWriteTimeout defines the maximum duration before timing out writes of the response
	ServerWriteTimeout = 15 * time.Second

	// ServerIdleTimeout defines the maximum amount of time to wait for the next request
	ServerIdleTimeout = 60 * time.Second

	// GracefulShutdownTimeout defines the timeout for graceful shutdown operations
	GracefulShutdownTimeout = 30 * time.Second
)
