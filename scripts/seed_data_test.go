package main

import (
	"testing"
	"time"
)

func TestGenerateSampleMeasurements(t *testing.T) {
	measurements := generateSampleMeasurements()

	// Verify we have measurements
	if len(measurements) == 0 {
		t.Fatal("No measurements generated")
	}

	// Verify controller diversity
	controllerIDs := make(map[string]bool)
	for _, measurement := range measurements {
		controllerIDs[measurement.ControllerID] = true
	}

	expectedControllers := 5 // FARM-001, FARM-002, FARM-003, GREENHOUSE-001, IRRIGATION-001
	if len(controllerIDs) != expectedControllers {
		t.Fatalf("Expected %d controllers, got %d", expectedControllers, len(controllerIDs))
	}

	// Verify timestamps are in the past
	now := time.Now()
	for _, measurement := range measurements {
		if measurement.Timestamp.After(now) {
			t.Errorf("Measurement timestamp is in the future: %v", measurement.Timestamp)
		}
	}

	// Verify data ranges
	for _, measurement := range measurements {
		if measurement.SoilHumidity != nil {
			if *measurement.SoilHumidity < 0 || *measurement.SoilHumidity > 100 {
				t.Errorf("Soil humidity out of range: %f", *measurement.SoilHumidity)
			}
		}
		if measurement.AirHumidity != nil {
			if *measurement.AirHumidity < 0 || *measurement.AirHumidity > 100 {
				t.Errorf("Air humidity out of range: %f", *measurement.AirHumidity)
			}
		}
		if measurement.Temperature != nil {
			if *measurement.Temperature < -50 || *measurement.Temperature > 60 {
				t.Errorf("Temperature out of range: %f", *measurement.Temperature)
			}
		}
		if measurement.LightIntensity != nil && *measurement.LightIntensity < 0 {
			t.Errorf("Light intensity negative: %f", *measurement.LightIntensity)
		}
	}

	t.Logf("Generated %d sample measurements successfully", len(measurements))
}

func TestCreateSampleMeasurement(t *testing.T) {
	baseTime := time.Now().Add(-24 * time.Hour)
	controllerID := "FARM-001" // Use a valid controller ID

	measurement := createSampleMeasurement(controllerID, baseTime)

	// Verify controller ID
	if measurement.ControllerID != controllerID {
		t.Errorf("Expected controller ID %s, got %s", controllerID, measurement.ControllerID)
	}

	// Verify timestamp override worked (should be UTC)
	expectedTime := baseTime.UTC()
	if measurement.Timestamp != expectedTime {
		t.Errorf("Expected timestamp %v, got %v", expectedTime, measurement.Timestamp)
	}

	// Verify we have some measurements
	hasMeasurements := measurement.SoilHumidity != nil ||
		measurement.AirHumidity != nil ||
		measurement.Temperature != nil ||
		measurement.LightIntensity != nil

	if !hasMeasurements {
		t.Error("Measurement has no sensor data")
	}
}

func BenchmarkGenerateSampleMeasurements(b *testing.B) {
	for i := 0; i < b.N; i++ {
		measurements := generateSampleMeasurements()
		_ = measurements
	}
}
