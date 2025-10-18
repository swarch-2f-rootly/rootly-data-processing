package util

import (
	"rootly-data-management-backend/internal/core/ports"
	"rootly-data-management-backend/internal/core/services"
)

// ServiceFactory provides factory methods for creating service instances.
// This follows the Factory pattern to centralize service creation and dependency injection.
// It ensures consistent service initialization across the application.
type ServiceFactory struct{}

// NewServiceFactory creates a new service factory instance.
func NewServiceFactory() *ServiceFactory {
	return &ServiceFactory{}
}

// CreateMeasurementService creates a fully configured MeasurementService with all dependencies.
// This factory method encapsulates the complex dependency injection logic,
// making service creation consistent and testable.
//
// Dependencies created:
// - DataLakeRepository (MinIO)
// - DataProcessor
// - MeasurementRepository (InfluxDB)
// - Logger
//
// Returns a fully configured MeasurementService ready for use.
func (f *ServiceFactory) CreateMeasurementService(
	dataLakeRepo ports.DataLakeRepository,
	dataWarehouseRepo ports.MeasurementRepository,
	logger ports.Logger,
) ports.MeasurementService {
	// Create data processor with logger dependency
	dataProcessor := services.NewDataProcessor(logger)

	// Create measurement service with all dependencies
	return services.NewMeasurementService(
		dataLakeRepo,
		dataProcessor,
		dataWarehouseRepo,
		logger,
	)
}

// CreateDataProcessor creates a configured DataProcessor with logging capabilities.
// This is a simpler factory method for when only the data processor is needed.
func (f *ServiceFactory) CreateDataProcessor(logger ports.Logger) ports.DataProcessorService {
	return services.NewDataProcessor(logger)
}
