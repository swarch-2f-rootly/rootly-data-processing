package ports

import (
	"context"
	"rootly-data-management-backend/internal/core/domain"
)

// DataProcessor defines the interface for processing raw measurement data.
// This interface represents the data processing port in the Hexagonal Architecture.
// Responsible for cleaning, validating, and transforming raw sensor data before
// storage in the data warehouse.
type DataProcessorService interface {
	// ProcessMeasurement processes raw measurement data and returns cleaned/transformed data.
	// Applies business rules for data cleaning, normalization, and validation.
	// Returns a new measurement instance with processed data, leaving the original unchanged.
	ProcessMeasurement(ctx context.Context, rawMeasurement *domain.Measurement) (*domain.Measurement, error)

	// ValidateMeasurement validates the measurement data integrity.
	// Performs domain-specific validation rules and business constraints.
	// Returns an error if the measurement data violates any business rules.
	ValidateMeasurement(measurement *domain.Measurement) error
}
