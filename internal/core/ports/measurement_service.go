package ports

import (
	"context"
	"rootly-data-management-backend/internal/core/domain"
)

// MeasurementService defines the contract for measurement business logic.
// This interface follows the Hexagonal Architecture pattern, defining the ports
// that the core business logic exposes to external adapters.
type MeasurementService interface {
	// StoreMeasurement processes and stores a new measurement through the data pipeline.
	// The pipeline includes: raw data storage in data lake, data processing/cleaning,
	// and processed data storage in data warehouse. This method is asynchronous.
	StoreMeasurement(ctx context.Context, measurement *domain.Measurement) error

	// QueryMeasurements retrieves measurements based on query parameters.
	// This method queries the data warehouse for processed, cleaned data.
	QueryMeasurements(ctx context.Context, params *domain.QueryParams) ([]*domain.Measurement, error)

	// HealthCheck verifies the health of all service dependencies.
	// Checks connectivity to data lake, data warehouse, and internal service status.
	HealthCheck(ctx context.Context) error
}
