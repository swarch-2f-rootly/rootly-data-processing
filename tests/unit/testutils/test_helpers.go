package testutils

import (
	"context"
	"rootly-data-management-backend/internal/core/domain"
	"time"
)

// TestMeasurementBuilder helps create test measurements
type TestMeasurementBuilder struct {
	measurement *domain.Measurement
}

func NewTestMeasurementBuilder() *TestMeasurementBuilder {
	return &TestMeasurementBuilder{
		measurement: &domain.Measurement{
			ControllerID: "test-controller-01",
			Timestamp:    time.Now().UTC(),
		},
	}
}

func (b *TestMeasurementBuilder) WithControllerID(id string) *TestMeasurementBuilder {
	b.measurement.ControllerID = id
	return b
}

func (b *TestMeasurementBuilder) WithSoilHumidity(value float64) *TestMeasurementBuilder {
	b.measurement.SoilHumidity = &value
	return b
}

func (b *TestMeasurementBuilder) WithAirHumidity(value float64) *TestMeasurementBuilder {
	b.measurement.AirHumidity = &value
	return b
}

func (b *TestMeasurementBuilder) WithTemperature(value float64) *TestMeasurementBuilder {
	b.measurement.Temperature = &value
	return b
}

func (b *TestMeasurementBuilder) WithLightIntensity(value float64) *TestMeasurementBuilder {
	b.measurement.LightIntensity = &value
	return b
}

func (b *TestMeasurementBuilder) WithTimestamp(ts time.Time) *TestMeasurementBuilder {
	b.measurement.Timestamp = ts
	return b
}

func (b *TestMeasurementBuilder) Build() *domain.Measurement {
	// Create a copy to avoid mutations
	copy := *b.measurement
	return &copy
}

// CreateValidMeasurement creates a measurement that passes all validation rules
func CreateValidMeasurement() *domain.Measurement {
	return NewTestMeasurementBuilder().
		WithControllerID("sensor-01").
		WithSoilHumidity(45.5).
		WithAirHumidity(65.2).
		WithTemperature(24.8).
		WithLightIntensity(850.0).
		Build()
}

// CreateInvalidMeasurement creates a measurement that fails validation
func CreateInvalidMeasurement() *domain.Measurement {
	return NewTestMeasurementBuilder().
		WithControllerID(""). // Empty controller ID - invalid
		WithSoilHumidity(45.5).
		Build()
}

// CreateMinimalValidMeasurement creates the minimal valid measurement (just controller ID)
func CreateMinimalValidMeasurement() *domain.Measurement {
	return NewTestMeasurementBuilder().
		WithControllerID("minimal-sensor").
		Build()
}

// TestContext returns a context for testing with timeout
func TestContext() context.Context {
	ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)
	return ctx
}
