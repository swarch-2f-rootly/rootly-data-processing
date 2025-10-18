package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"rootly-data-management-backend/internal/adapters/logger"
	influxRepo "rootly-data-management-backend/internal/adapters/repositories"
	"rootly-data-management-backend/internal/core/config"
	"rootly-data-management-backend/internal/core/domain"
	"rootly-data-management-backend/internal/core/ports"
	measurementService "rootly-data-management-backend/internal/core/services"

	"github.com/joho/godotenv"
)

// Test controller IDs used for seeding - centralized to avoid duplication
var testControllerIDs = []string{"FARM-001", "FARM-002", "FARM-003", "GREENHOUSE-001", "IRRIGATION-001"}

func main() {
	log.Println("Starting data seeding process...")
	// Load environment variables
	if err := godotenv.Load("../.env"); err != nil {
		log.Printf("Warning: .env file not found, using system environment variables: %v", err)
	}

	// Initialize logger
	appLogger := logger.NewStandardLogger("seed_data")

	// Load application configuration
	appConfig, err := config.NewAppConfig(appLogger)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	appLogger.Info("Starting data seeding process...")

	// Initialize InfluxDB repository (data warehouse)
	appLogger.Info("Connecting to InfluxDB data warehouse...")
	influxRepository, err := influxRepo.NewInfluxRepository(
		appConfig.InfluxDB.URL,
		appConfig.InfluxDB.Token,
		appConfig.InfluxDB.Bucket,
		appConfig.InfluxDB.Org,
	)
	if err != nil {
		log.Fatalf("Failed to initialize InfluxDB repository: %v", err)
	}
	defer func() {
		if closer, ok := influxRepository.(interface{ Close() }); ok {
			closer.Close()
		}
	}()

	// Initialize MinIO repository (data lake)
	appLogger.Info("Connecting to MinIO data lake...")
	minioRepository, err := influxRepo.NewMinIORepository(
		appConfig.MinIO.Endpoint,
		appConfig.MinIO.AccessKey,
		appConfig.MinIO.SecretKey,
		appConfig.MinIO.Bucket,
		appConfig.MinIO.UseSSL,
	)
	if err != nil {
		log.Fatalf("Failed to initialize MinIO repository: %v", err)
	}
	defer func() {
		if closer, ok := minioRepository.(interface{ Close() error }); ok {
			closer.Close()
		}
	}()

	// Initialize data processor
	dataProcessor := measurementService.NewDataProcessor(appLogger)

	// Initialize measurement service
	svc := measurementService.NewMeasurementService(
		minioRepository,
		dataProcessor,
		influxRepository,
		appLogger,
	)
	defer func() {
		if stopper, ok := svc.(interface{ Stop() }); ok {
			stopper.Stop()
		}
	}()

	// Check if test data already exists
	appLogger.Info("Checking for existing test data...")
	if dataExists, err := checkExistingData(influxRepository); err != nil {
		appLogger.Warn("Failed to check existing data, proceeding with seeding: %v", err)
	} else if dataExists {
		appLogger.Info("Test data already exists (found data from test controllers), skipping seeding")
		return
	}

	// Seed data
	appLogger.Info("No existing test data found, starting seeding process...")
	if err := seedData(svc, appLogger); err != nil {
		log.Fatalf("Failed to seed data: %v", err)
	}

	appLogger.Info("Data seeding completed successfully!")
}

// checkExistingData verifies if any test data already exists by checking for specific test controllers
func checkExistingData(repo interface{}) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Use the global test controller IDs

	// Query for measurements from the last 30 days to catch all seeded data
	params := &domain.QueryParams{
		StartTime: &[]time.Time{time.Now().Add(-30 * 24 * time.Hour)}[0],
		Limit:     &[]int{10}[0], // Get a few measurements to check controller IDs
	}

	// Type assert to call Query method
	if queryable, ok := repo.(interface {
		Query(ctx context.Context, params *domain.QueryParams) ([]*domain.Measurement, error)
	}); ok {
		measurements, err := queryable.Query(ctx, params)
		if err != nil {
			log.Printf("Warning: Failed to query existing data: %v", err)
			// If query fails, assume no data exists and proceed with seeding
			return false, nil
		}

		// Check if any measurement belongs to our test controllers
		for _, measurement := range measurements {
			for _, testController := range testControllerIDs {
				if measurement.ControllerID == testController {
					log.Printf("Found existing test data from controller: %s", testController)
					return true, nil
				}
			}
		}

		log.Printf("Found %d existing measurements, but none from test controllers", len(measurements))
		return false, nil
	}

	log.Printf("Warning: Repository does not implement Query method, proceeding with seeding")
	return false, nil
}

// seedData inserts sample agricultural sensor measurements
func seedData(service interface{}, logger ports.Logger) error {
	ctx := context.Background()

	// Sample data for different controllers and time periods
	sampleMeasurements := generateSampleMeasurements()

	logger.Info("Inserting %d sample measurements...", len(sampleMeasurements))

	// Type assert to call StoreMeasurement method
	if storable, ok := service.(interface {
		StoreMeasurement(ctx context.Context, measurement *domain.Measurement) error
	}); ok {
		for i, measurement := range sampleMeasurements {
			if err := storable.StoreMeasurement(ctx, measurement); err != nil {
				return fmt.Errorf("failed to store measurement %d: %w", i+1, err)
			}

			// Small delay to avoid overwhelming the system
			time.Sleep(100 * time.Millisecond)
		}
	} else {
		return fmt.Errorf("service does not implement StoreMeasurement method")
	}

	logger.Info("All sample measurements inserted successfully")
	return nil
}

// generateSampleMeasurements creates realistic sample data for agricultural monitoring
func generateSampleMeasurements() []*domain.Measurement {
	var measurements []*domain.Measurement

	// Generate measurements for the last 7 days, every 30 minutes
	baseTime := time.Now().Add(-7 * 24 * time.Hour)
	endTime := time.Now()

	for currentTime := baseTime; currentTime.Before(endTime); currentTime = currentTime.Add(30 * time.Minute) {
		for _, controllerID := range testControllerIDs {
			measurement := createSampleMeasurement(controllerID, currentTime)
			measurements = append(measurements, measurement)
		}
	}

	return measurements
}

// createSampleMeasurement generates a realistic measurement for a given controller and time
func createSampleMeasurement(controllerID string, timestamp time.Time) *domain.Measurement {
	// Use controller ID as seed for consistent but varied data
	var soilHumidity, airHumidity, temperature, lightIntensity *float64

	// Base values vary by controller type
	// Use modulo to simulate daily variation (0-23 hours)
	hourVariation := float64(timestamp.Hour() % 24)

	switch {
	case controllerID == "FARM-001":
		soilHumidity = &[]float64{65.0 + hourVariation*0.8}[0]     // 65-84%
		airHumidity = &[]float64{55.0 + hourVariation*0.8}[0]      // 55-73%
		temperature = &[]float64{22.0 + hourVariation*0.3}[0]      // 22-29°C
		lightIntensity = &[]float64{20000 + hourVariation*2000}[0] // 20k-66k lux
	case controllerID == "FARM-002":
		soilHumidity = &[]float64{70.0 + hourVariation*0.7}[0]     // 70-86%
		airHumidity = &[]float64{60.0 + hourVariation*0.5}[0]      // 60-72%
		temperature = &[]float64{20.0 + hourVariation*0.3}[0]      // 20-27°C
		lightIntensity = &[]float64{15000 + hourVariation*1800}[0] // 15k-56k lux
	case controllerID == "FARM-003":
		soilHumidity = &[]float64{60.0 + hourVariation*0.9}[0]     // 60-81%
		airHumidity = &[]float64{50.0 + hourVariation*0.7}[0]      // 50-66%
		temperature = &[]float64{25.0 + hourVariation*0.3}[0]      // 25-32°C
		lightIntensity = &[]float64{25000 + hourVariation*2000}[0] // 25k-71k lux
	case controllerID == "GREENHOUSE-001":
		soilHumidity = &[]float64{75.0 + hourVariation*0.6}[0]     // 75-89%
		airHumidity = &[]float64{70.0 + hourVariation*0.4}[0]      // 70-79%
		temperature = &[]float64{28.0 + hourVariation*0.2}[0]      // 28-33°C
		lightIntensity = &[]float64{30000 + hourVariation*2500}[0] // 30k-87k lux
	case controllerID == "IRRIGATION-001":
		soilHumidity = &[]float64{55.0 + hourVariation*1.0}[0]     // 55-78%
		airHumidity = &[]float64{45.0 + hourVariation*0.8}[0]      // 45-64%
		temperature = &[]float64{18.0 + hourVariation*0.3}[0]      // 18-25°C
		lightIntensity = &[]float64{10000 + hourVariation*1500}[0] // 10k-44k lux
	}

	// Ensure values stay within valid ranges
	if soilHumidity != nil {
		if *soilHumidity < 0 {
			*soilHumidity = 0
		} else if *soilHumidity > 100 {
			*soilHumidity = 100
		}
	}
	if airHumidity != nil {
		if *airHumidity < 0 {
			*airHumidity = 0
		} else if *airHumidity > 100 {
			*airHumidity = 100
		}
	}
	if temperature != nil {
		if *temperature < -50 {
			*temperature = -50
		} else if *temperature > 60 {
			*temperature = 60
		}
	}
	if lightIntensity != nil && *lightIntensity < 0 {
		*lightIntensity = 0
	}

	// Create measurement with custom timestamp
	measurement, err := domain.NewMeasurement(controllerID, soilHumidity, airHumidity, temperature, lightIntensity)
	if err != nil {
		// This shouldn't happen with our controlled data, but handle it gracefully
		log.Printf("Failed to create measurement for controller %s: %v", controllerID, err)
		// Return a measurement with at least the controller ID and timestamp
		return &domain.Measurement{
			ControllerID: controllerID,
			Timestamp:    timestamp.UTC(),
		}
	}
	measurement.Timestamp = timestamp.UTC() // Override automatic timestamp

	return measurement
}
