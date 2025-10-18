package ports

import (
	"context"
	"rootly-data-management-backend/internal/core/domain"
)

// DataLakeRepository defines the interface for storing raw measurement data.
// This interface represents the data lake port in the Hexagonal Architecture.
// The data lake stores unprocessed, raw sensor data for archival and future analysis.
type DataLakeRepository interface {
	// StoreRawMeasurement stores raw measurement data in the data lake.
	// Data is stored in a structured format (JSON) with organized paths by date and controller.
	// This operation should be fast and reliable for high-throughput ingestion.
	StoreRawMeasurement(ctx context.Context, measurement *domain.Measurement) error

	// HealthCheck verifies the data lake connection and accessibility.
	// Performs connectivity tests and ensures the storage backend is operational.
	HealthCheck(ctx context.Context) error

	// Close closes the data lake connection and releases resources.
	// Should be called during application shutdown for proper cleanup.
	Close() error
}
