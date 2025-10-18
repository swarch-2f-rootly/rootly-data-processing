package services

import (
	"context"
	"fmt"
	"math"
	"rootly-data-management-backend/internal/core/domain"
	"rootly-data-management-backend/internal/core/ports"
)

// dataProcessor implements the DataProcessor interface
type dataProcessorService struct {
	logger ports.Logger
}

// NewDataProcessor creates a new data processor instance
func NewDataProcessor(logger ports.Logger) ports.DataProcessorService {
	return &dataProcessorService{
		logger: logger,
	}
}

// ProcessMeasurement processes raw measurement data and returns cleaned/transformed data
func (dp *dataProcessorService) ProcessMeasurement(ctx context.Context, rawMeasurement *domain.Measurement) (*domain.Measurement, error) {
	// Create a copy of the measurement for processing
	processed := *rawMeasurement

	// Apply data cleaning and transformation rules
	if err := dp.cleanMeasurementData(&processed); err != nil {
		return nil, fmt.Errorf("failed to clean measurement data: %w", err)
	}

	// Apply data validation rules
	if err := dp.ValidateMeasurement(&processed); err != nil {
		return nil, fmt.Errorf("measurement validation failed after processing: %w", err)
	}

	dp.logger.Info("measurement_processed_successfully controller_id=%s", processed.ControllerID)
	return &processed, nil
}

// cleanMeasurementData applies cleaning and transformation rules to measurement data
func (dp *dataProcessorService) cleanMeasurementData(measurement *domain.Measurement) error {
	// Clean soil humidity data
	if measurement.SoilHumidity != nil {
		cleaned := dp.cleanHumidityValue(*measurement.SoilHumidity)
		measurement.SoilHumidity = &cleaned
	}

	// Clean air humidity data
	if measurement.AirHumidity != nil {
		cleaned := dp.cleanHumidityValue(*measurement.AirHumidity)
		measurement.AirHumidity = &cleaned
	}

	// Clean temperature data
	if measurement.Temperature != nil {
		cleaned := dp.cleanTemperatureValue(*measurement.Temperature)
		measurement.Temperature = &cleaned
	}

	// Clean light intensity data
	if measurement.LightIntensity != nil {
		cleaned := dp.cleanLightIntensityValue(*measurement.LightIntensity)
		measurement.LightIntensity = &cleaned
	}

	return nil
}

// cleanHumidityValue cleans humidity values by applying reasonable bounds and rounding
func (dp *dataProcessorService) cleanHumidityValue(value float64) float64 {
	// Ensure humidity is within 0-100% range
	if value < 0 {
		dp.logger.Warn("humidity_value_corrected original_value=%.2f corrected_value=0", value)
		value = 0
	}
	if value > 100 {
		dp.logger.Warn("humidity_value_corrected original_value=%.2f corrected_value=100", value)
		value = 100
	}

	// Round to 2 decimal places
	return math.Round(value*100) / 100
}

// cleanTemperatureValue cleans temperature values
func (dp *dataProcessorService) cleanTemperatureValue(value float64) float64 {
	// Check for extreme values that might be sensor errors
	if value < -50 || value > 60 {
		dp.logger.Warn("temperature_value_outside_agricultural_range value=%.2f", value)
		// Keep the value but log the warning - domain validation will catch invalid ranges
	}

	// Round to 1 decimal place
	return math.Round(value*10) / 10
}

// cleanLightIntensityValue cleans light intensity values
func (dp *dataProcessorService) cleanLightIntensityValue(value float64) float64 {
	// Ensure non-negative values
	if value < 0 {
		dp.logger.Warn("light_intensity_value_corrected original_value=%.2f corrected_value=0", value)
		value = 0
	}

	// Cap at reasonable maximum for agricultural applications (domain limit)
	if value > 100000 {
		dp.logger.Warn("light_intensity_value_capped original_value=%.2f capped_value=100000", value)
		value = 100000
	}

	// Round to nearest integer
	return math.Round(value)
}

// ValidateMeasurement validates the measurement data integrity
func (dp *dataProcessorService) ValidateMeasurement(measurement *domain.Measurement) error {
	// Use the domain validation
	return measurement.Validate()
}
