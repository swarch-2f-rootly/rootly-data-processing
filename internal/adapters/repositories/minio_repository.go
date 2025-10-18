package repositories

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"rootly-data-management-backend/internal/core/domain"
	"rootly-data-management-backend/internal/core/ports"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// minioRepository implements the DataLakeRepository interface using MinIO
type minioRepository struct {
	client     *minio.Client
	bucketName string
}

// DailyMeasurements represents a collection of measurements for a single day
type DailyMeasurements struct {
	Date         string                `json:"date"` // YYYY-MM-DD format
	ControllerID string                `json:"controller_id"`
	Measurements []*domain.Measurement `json:"measurements"`
}

// NewMinIORepository creates a new MinIO repository instance
func NewMinIORepository(endpoint, accessKeyID, secretAccessKey, bucketName string, useSSL bool) (ports.DataLakeRepository, error) {
	// Initialize MinIO client
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize MinIO client: %w", err)
	}

	repository := &minioRepository{
		client:     client,
		bucketName: bucketName,
	}

	// Ensure bucket exists
	err = repository.ensureBucketExists(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to ensure bucket exists: %w", err)
	}

	return repository, nil
}

// ensureBucketExists creates the bucket if it doesn't exist
func (r *minioRepository) ensureBucketExists(ctx context.Context) error {
	exists, err := r.client.BucketExists(ctx, r.bucketName)
	if err != nil {
		return fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		err = r.client.MakeBucket(ctx, r.bucketName, minio.MakeBucketOptions{})
		if err != nil {
			return fmt.Errorf("failed to create bucket: %w", err)
		}
		log.Printf("Created MinIO bucket: %s", r.bucketName)
	}

	return nil
}

// StoreRawMeasurement stores raw measurement data in MinIO, appending to daily files
func (r *minioRepository) StoreRawMeasurement(ctx context.Context, measurement *domain.Measurement) error {
	// Create object key: measurements/controller_id/year/month/day.json
	objectKey := r.generateObjectKey(measurement)

	// Try to read existing daily measurements file
	existingData, err := r.readExistingDailyMeasurements(ctx, objectKey)
	if err != nil {
		log.Printf("Creating new daily measurements file: %s", objectKey)
	}

	// Add the new measurement to the collection
	dailyMeasurements := r.addMeasurementToDailyCollection(measurement, existingData)

	// Convert to JSON
	jsonData, err := json.MarshalIndent(dailyMeasurements, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal daily measurements to JSON: %w", err)
	}

	// Upload to MinIO (this will overwrite the existing file with the updated collection)
	reader := bytes.NewReader(jsonData)
	_, err = r.client.PutObject(ctx, r.bucketName, objectKey, reader, int64(len(jsonData)), minio.PutObjectOptions{
		ContentType: "application/json",
	})
	if err != nil {
		return fmt.Errorf("failed to store measurement in MinIO: %w", err)
	}

	log.Printf("Stored raw measurement in MinIO daily file: %s (total measurements: %d)", objectKey, len(dailyMeasurements.Measurements))
	return nil
}

// generateObjectKey generates a structured object key for daily measurements
func (r *minioRepository) generateObjectKey(measurement *domain.Measurement) string {
	year, month, day := measurement.Timestamp.Date()

	return fmt.Sprintf("measurements/%s/%d/%02d/%02d.json",
		measurement.ControllerID,
		year,
		month,
		day)
}

// readExistingDailyMeasurements attempts to read existing daily measurements from MinIO
func (r *minioRepository) readExistingDailyMeasurements(ctx context.Context, objectKey string) (*DailyMeasurements, error) {
	// Try to get the object from MinIO
	obj, err := r.client.GetObject(ctx, r.bucketName, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get object: %w", err)
	}
	defer obj.Close()

	// Read all data
	data, err := io.ReadAll(obj)
	if err != nil {
		return nil, fmt.Errorf("failed to read object data: %w", err)
	}

	// If file is empty, return nil (will create new)
	if len(data) == 0 {
		return nil, fmt.Errorf("empty file")
	}

	// Unmarshal JSON
	var dailyMeasurements DailyMeasurements
	if err := json.Unmarshal(data, &dailyMeasurements); err != nil {
		return nil, fmt.Errorf("failed to unmarshal daily measurements: %w", err)
	}

	return &dailyMeasurements, nil
}

// addMeasurementToDailyCollection adds a measurement to a daily collection, creating it if necessary
func (r *minioRepository) addMeasurementToDailyCollection(measurement *domain.Measurement, existing *DailyMeasurements) *DailyMeasurements {
	if existing == nil {
		// Create new daily measurements collection
		year, month, day := measurement.Timestamp.Date()
		dateStr := fmt.Sprintf("%d-%02d-%02d", year, month, day)

		return &DailyMeasurements{
			Date:         dateStr,
			ControllerID: measurement.ControllerID,
			Measurements: []*domain.Measurement{measurement},
		}
	}

	// Add to existing collection
	existing.Measurements = append(existing.Measurements, measurement)
	return existing
}

// HealthCheck verifies the MinIO connection health
func (r *minioRepository) HealthCheck(ctx context.Context) error {
	// Try to check if bucket exists
	exists, err := r.client.BucketExists(ctx, r.bucketName)
	if err != nil {
		return fmt.Errorf("MinIO health check failed: %w", err)
	}

	if !exists {
		return fmt.Errorf("MinIO bucket %s does not exist", r.bucketName)
	}

	return nil
}

// Close closes the MinIO client connection
func (r *minioRepository) Close() error {
	// MinIO client doesn't have a Close method, but we can log the operation
	log.Println("MinIO repository connection closed")
	return nil
}
