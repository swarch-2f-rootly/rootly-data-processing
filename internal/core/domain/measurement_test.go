package domain

import (
	"testing"
)

func TestNewMeasurement(t *testing.T) {
	tests := []struct {
		name           string
		controllerID   string
		soilHumidity   *float64
		airHumidity    *float64
		temperature    *float64
		lightIntensity *float64
		expectError    bool
	}{
		{
			name:           "valid measurement with all fields",
			controllerID:   "device-01",
			soilHumidity:   floatPtr(45.5),
			airHumidity:    floatPtr(65.2),
			temperature:    floatPtr(24.8),
			lightIntensity: floatPtr(850.0),
			expectError:    false,
		},
		{
			name:         "valid measurement with partial fields",
			controllerID: "device-02",
			soilHumidity: floatPtr(30.0),
			temperature:  floatPtr(22.0),
			expectError:  false,
		},
		{
			name:         "missing controller ID",
			controllerID: "",
			soilHumidity: floatPtr(45.5),
			expectError:  true,
		},
		{
			name:         "no measurement values",
			controllerID: "device-03",
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			measurement, err := NewMeasurement(
				tt.controllerID,
				tt.soilHumidity,
				tt.airHumidity,
				tt.temperature,
				tt.lightIntensity,
			)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if measurement == nil {
					t.Errorf("Expected measurement but got nil")
				}
			}
		})
	}
}

func TestMeasurementValidate(t *testing.T) {
	tests := []struct {
		name        string
		measurement *Measurement
		expectError bool
	}{
		{
			name: "valid measurement",
			measurement: &Measurement{
				ControllerID:   "device-01",
				SoilHumidity:   floatPtr(45.5),
				AirHumidity:    floatPtr(65.2),
				Temperature:    floatPtr(24.8),
				LightIntensity: floatPtr(850.0),
			},
			expectError: false,
		},
		{
			name: "invalid soil humidity (negative)",
			measurement: &Measurement{
				ControllerID: "device-01",
				SoilHumidity: floatPtr(-5.0),
			},
			expectError: true,
		},
		{
			name: "invalid soil humidity (over 100)",
			measurement: &Measurement{
				ControllerID: "device-01",
				SoilHumidity: floatPtr(105.0),
			},
			expectError: true,
		},
		{
			name: "invalid temperature (too low)",
			measurement: &Measurement{
				ControllerID: "device-01",
				Temperature:  floatPtr(-60.0),
			},
			expectError: true,
		},
		{
			name: "invalid temperature (too high)",
			measurement: &Measurement{
				ControllerID: "device-01",
				Temperature:  floatPtr(70.0),
			},
			expectError: true,
		},
		{
			name: "invalid light intensity (negative)",
			measurement: &Measurement{
				ControllerID:   "device-01",
				LightIntensity: floatPtr(-100.0),
			},
			expectError: true,
		},
		{
			name: "empty controller ID",
			measurement: &Measurement{
				ControllerID: "",
				Temperature:  floatPtr(25.0),
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.measurement.Validate()

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

// Helper function to create float64 pointers
func floatPtr(f float64) *float64 {
	return &f
}

