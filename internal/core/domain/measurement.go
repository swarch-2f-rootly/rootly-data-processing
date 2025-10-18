package domain

import (
	"errors"
	"time"
)

// Measurement represents a sensor measurement from a controller device.
// This is the core domain entity that encapsulates all sensor data collected
// from agricultural monitoring devices. All measurements are timestamped and
// associated with a specific controller device.
type Measurement struct {
	// ControllerID uniquely identifies the sensor controller device
	ControllerID string `json:"id_controller"`

	// SoilHumidity represents soil moisture percentage (0-100%)
	// Nil if not measured by this controller
	SoilHumidity *float64 `json:"soil_humidity,omitempty"`

	// AirHumidity represents air humidity percentage (0-100%)
	// Nil if not measured by this controller
	AirHumidity *float64 `json:"air_humidity,omitempty"`

	// Temperature represents air temperature in Celsius (-50°C to 60°C)
	// Nil if not measured by this controller
	Temperature *float64 `json:"temperature,omitempty"`

	// LightIntensity represents light intensity in lux (0-100,000+)
	// Nil if not measured by this controller
	LightIntensity *float64 `json:"light_intensity,omitempty"`

	// Timestamp indicates when the measurement was taken (UTC)
	Timestamp time.Time `json:"timestamp"`
}

// NewMeasurement creates a new measurement with validation.
// This constructor ensures that all measurements have required fields and valid data.
// The timestamp is automatically set to the current UTC time.
// Returns an error if validation fails.
func NewMeasurement(controllerID string, soilHumidity, airHumidity, temperature, lightIntensity *float64) (*Measurement, error) {
	if controllerID == "" {
		return nil, errors.New("controller ID is required")
	}

	// At least one measurement value should be provided
	if soilHumidity == nil && airHumidity == nil && temperature == nil && lightIntensity == nil {
		return nil, errors.New("at least one measurement value is required")
	}

	return &Measurement{
		ControllerID:   controllerID,
		SoilHumidity:   soilHumidity,
		AirHumidity:    airHumidity,
		Temperature:    temperature,
		LightIntensity: lightIntensity,
		Timestamp:      time.Now().UTC(),
	}, nil
}

// NewMeasurementWithTimestamp creates a new measurement with specified timestamp
func NewMeasurementWithTimestamp(
	controllerID string,
	soilHumidity, airHumidity, temperature, lightIntensity *float64,
	timestamp time.Time,
) (*Measurement, error) {
	if controllerID == "" {
		return nil, errors.New("controller ID is required")
	}

	// At least one measurement value should be provided
	if soilHumidity == nil && airHumidity == nil && temperature == nil && lightIntensity == nil {
		return nil, errors.New("at least one measurement value is required")
	}

	return &Measurement{
		ControllerID:   controllerID,
		SoilHumidity:   soilHumidity,
		AirHumidity:    airHumidity,
		Temperature:    temperature,
		LightIntensity: lightIntensity,
		Timestamp:      timestamp,
	}, nil
}

// Validate performs domain validation on the measurement.
// Checks all business rules and constraints for measurement data:
// - ControllerID must not be empty
// - SoilHumidity must be between 0-100%
// - AirHumidity must be between 0-100%
// - Temperature must be between -50°C and 60°C
// - LightIntensity must be non-negative
// Returns an error if any validation rule is violated.
func (m *Measurement) Validate() error {
	if m.ControllerID == "" {
		return errors.New("controller ID cannot be empty")
	}

	// Validate humidity ranges (0-100%)
	if m.SoilHumidity != nil && (*m.SoilHumidity < 0 || *m.SoilHumidity > 100) {
		return errors.New("soil humidity must be between 0 and 100")
	}

	if m.AirHumidity != nil && (*m.AirHumidity < 0 || *m.AirHumidity > 100) {
		return errors.New("air humidity must be between 0 and 100")
	}

	// Validate temperature range (-50°C to 60°C for agricultural use)
	if m.Temperature != nil && (*m.Temperature < -50 || *m.Temperature > 60) {
		return errors.New("temperature must be between -50 and 60 degrees Celsius")
	}

	// Validate light intensity (0-100000 lux)
	if m.LightIntensity != nil && (*m.LightIntensity < 0 || *m.LightIntensity > 100000) {
		return errors.New("light intensity must be between 0 and 100000 lux")
	}

	return nil
}
