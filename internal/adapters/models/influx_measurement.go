package models

import (
	"context"
	"rootly-data-management-backend/internal/core/domain"
	"sync"
	"time"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api/write"
	"golang.org/x/sync/errgroup"
)

const (
	MeasurementName = "agricultural_sensors"
)

// ToInfluxPoint converts a domain measurement to an InfluxDB point
func ToInfluxPoint(measurement *domain.Measurement) *write.Point {
	point := influxdb2.NewPointWithMeasurement(MeasurementName).
		AddTag("controller_id", measurement.ControllerID).
		SetTime(measurement.Timestamp)

	// Add fields only if they have values
	if measurement.SoilHumidity != nil {
		point = point.AddField("soil_humidity", *measurement.SoilHumidity)
	}

	if measurement.AirHumidity != nil {
		point = point.AddField("air_humidity", *measurement.AirHumidity)
	}

	if measurement.Temperature != nil {
		point = point.AddField("temperature", *measurement.Temperature)
	}

	if measurement.LightIntensity != nil {
		point = point.AddField("light_intensity", *measurement.LightIntensity)
	}

	return point
}

// FromInfluxRecord converts an InfluxDB query result record to a domain measurement
func FromInfluxRecord(record map[string]interface{}) *domain.Measurement {
	measurement := &domain.Measurement{}

	// Extract controller ID from tags
	if controllerID, ok := record["controller_id"].(string); ok {
		measurement.ControllerID = controllerID
	}

	// Extract timestamp
	if timeVal, ok := record["_time"].(time.Time); ok {
		measurement.Timestamp = timeVal
	}

	// Extract field values
	if field, ok := record["_field"].(string); ok {
		if value, ok := record["_value"].(float64); ok {
			switch field {
			case "soil_humidity":
				measurement.SoilHumidity = &value
			case "air_humidity":
				measurement.AirHumidity = &value
			case "temperature":
				measurement.Temperature = &value
			case "light_intensity":
				measurement.LightIntensity = &value
			}
		}
	}

	return measurement
}

// MergeMeasurements combines multiple records with the same timestamp and controller ID
// Uses errgroup for parallel processing when dealing with large datasets
func MergeMeasurements(measurements []*domain.Measurement) []*domain.Measurement {
	if len(measurements) == 0 {
		return measurements
	}

	// For small datasets, use simple sequential processing
	if len(measurements) < 100 {
		return mergeMeasurementsSequential(measurements)
	}

	// For larger datasets, use parallel processing with errgroup
	return mergeMeasurementsParallel(measurements)
}

// mergeMeasurementsSequential handles small datasets sequentially
func mergeMeasurementsSequential(measurements []*domain.Measurement) []*domain.Measurement {
	measurementMap := make(map[string]*domain.Measurement)

	for _, m := range measurements {
		key := m.ControllerID + "_" + m.Timestamp.Format(time.RFC3339Nano)

		if existing, exists := measurementMap[key]; exists {
			mergeFields(existing, m)
		} else {
			measurementMap[key] = m
		}
	}

	// Convert map back to slice
	result := make([]*domain.Measurement, 0, len(measurementMap))
	for _, m := range measurementMap {
		result = append(result, m)
	}

	return result
}

// mergeMeasurementsParallel handles large datasets using errgroup for parallel processing
func mergeMeasurementsParallel(measurements []*domain.Measurement) []*domain.Measurement {
	ctx := context.Background()
	g, gCtx := errgroup.WithContext(ctx)

	// Split measurements into chunks for parallel processing
	chunkSize := len(measurements) / 4 // Use 4 goroutines
	if chunkSize < 25 {
		chunkSize = 25 // Minimum chunk size
	}

	var chunks [][]*domain.Measurement
	for i := 0; i < len(measurements); i += chunkSize {
		end := i + chunkSize
		if end > len(measurements) {
			end = len(measurements)
		}
		chunks = append(chunks, measurements[i:end])
	}

	// Channel to collect results from each chunk
	resultChan := make(chan map[string]*domain.Measurement, len(chunks))
	defer close(resultChan)

	// Process each chunk in parallel
	for _, chunk := range chunks {
		chunk := chunk // Capture loop variable
		g.Go(func() error {
			defer func() {
				if rec := recover(); rec != nil {
					// Handle panic gracefully
					return
				}
			}()

			chunkMap := make(map[string]*domain.Measurement)

			for _, m := range chunk {
				select {
				case <-gCtx.Done():
					return gCtx.Err()
				default:
					key := m.ControllerID + "_" + m.Timestamp.Format(time.RFC3339Nano)

					if existing, exists := chunkMap[key]; exists {
						mergeFields(existing, m)
					} else {
						chunkMap[key] = m
					}
				}
			}

			// Send result to channel
			select {
			case resultChan <- chunkMap:
			case <-gCtx.Done():
				return gCtx.Err()
			}

			return nil
		})
	}

	// Wait for all chunks to complete
	if err := g.Wait(); err != nil {
		// Fallback to sequential processing if parallel fails
		return mergeMeasurementsSequential(measurements)
	}

	// Merge results from all chunks
	finalMap := make(map[string]*domain.Measurement)
	var mu sync.Mutex

	// Collect results from channel
	for i := 0; i < len(chunks); i++ {
		select {
		case chunkResult := <-resultChan:
			mu.Lock()
			for key, measurement := range chunkResult {
				if existing, exists := finalMap[key]; exists {
					mergeFields(existing, measurement)
				} else {
					finalMap[key] = measurement
				}
			}
			mu.Unlock()
		case <-ctx.Done():
			// Timeout, return what we have so far
			goto collectResults
		}
	}

collectResults:
	// Convert final map to slice
	result := make([]*domain.Measurement, 0, len(finalMap))
	for _, m := range finalMap {
		result = append(result, m)
	}

	return result
}

// mergeFields merges the fields from source into target measurement
func mergeFields(target, source *domain.Measurement) {
	if source.SoilHumidity != nil {
		target.SoilHumidity = source.SoilHumidity
	}
	if source.AirHumidity != nil {
		target.AirHumidity = source.AirHumidity
	}
	if source.Temperature != nil {
		target.Temperature = source.Temperature
	}
	if source.LightIntensity != nil {
		target.LightIntensity = source.LightIntensity
	}
}

// BatchProcessMeasurements processes multiple measurements in parallel using errgroup
func BatchProcessMeasurements(measurements []*domain.Measurement, processor func(*domain.Measurement) error) error {
	if len(measurements) == 0 {
		return nil
	}

	ctx := context.Background()
	g, gCtx := errgroup.WithContext(ctx)

	// Limit concurrent goroutines to avoid overwhelming the system
	semaphore := make(chan struct{}, 10)
	defer close(semaphore)

	for _, measurement := range measurements {
		measurement := measurement // Capture loop variable

		g.Go(func() error {
			// Acquire semaphore
			select {
			case semaphore <- struct{}{}:
			case <-gCtx.Done():
				return gCtx.Err()
			}

			defer func() {
				// Release semaphore
				<-semaphore
				if rec := recover(); rec != nil {
					// Handle panic gracefully
				}
			}()

			// Process measurement
			select {
			case <-gCtx.Done():
				return gCtx.Err()
			default:
				return processor(measurement)
			}
		})
	}

	return g.Wait()
}
