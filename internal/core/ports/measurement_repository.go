package ports

import (
	"context"
	"rootly-data-management-backend/internal/core/domain"
)

// MeasurementRepository defines the contract for measurement data access
type MeasurementRepository interface {
	// Store saves a measurement to the database
	Store(ctx context.Context, measurement *domain.Measurement) error

	// Query retrieves measurements based on the provided parameters
	Query(ctx context.Context, params *domain.QueryParams) ([]*domain.Measurement, error)

	// HealthCheck verifies the connection to the database
	HealthCheck(ctx context.Context) error
}
