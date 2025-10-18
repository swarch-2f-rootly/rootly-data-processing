package repositories

import (
	"context"
	"fmt"
	"log"
	"rootly-data-management-backend/internal/adapters/models"
	"rootly-data-management-backend/internal/core/domain"
	"rootly-data-management-backend/internal/core/ports"
	"strings"
	"sync"
	"time"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
	"golang.org/x/sync/errgroup"
)

// influxRepository implements the MeasurementRepository interface using InfluxDB
type influxRepository struct {
	client   influxdb2.Client
	writeAPI api.WriteAPIBlocking
	queryAPI api.QueryAPI
	bucket   string
	org      string
}

// NewInfluxRepository creates a new InfluxDB repository instance
func NewInfluxRepository(url, token, bucket, org string) (ports.MeasurementRepository, error) {
	if url == "" || token == "" || bucket == "" || org == "" {
		return nil, fmt.Errorf("InfluxDB configuration parameters cannot be empty")
	}

	client := influxdb2.NewClient(url, token)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	health, err := client.Health(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to InfluxDB: %w", err)
	}

	if health.Status != "pass" {
		message := ""
		if health.Message != nil {
			message = *health.Message
		}
		return nil, fmt.Errorf("InfluxDB health check failed: %s", message)
	}

	writeAPI := client.WriteAPIBlocking(org, bucket)
	queryAPI := client.QueryAPI(org)

	log.Printf("Successfully connected to InfluxDB at %s", url)

	return &influxRepository{
		client:   client,
		writeAPI: writeAPI,
		queryAPI: queryAPI,
		bucket:   bucket,
		org:      org,
	}, nil
}

// Store saves a measurement to InfluxDB
func (r *influxRepository) Store(ctx context.Context, measurement *domain.Measurement) error {
	point := models.ToInfluxPoint(measurement)

	// Direct synchronous write - InfluxDB client handles the async internally
	err := r.writeAPI.WritePoint(ctx, point)
	if err != nil {
		return fmt.Errorf("failed to write measurement to InfluxDB: %w", err)
	}

	log.Printf("Successfully stored measurement for controller %s at %s",
		measurement.ControllerID, measurement.Timestamp.Format(time.RFC3339))

	return nil
}

// Query retrieves measurements based on the provided parameters
func (r *influxRepository) Query(ctx context.Context, params *domain.QueryParams) ([]*domain.Measurement, error) {
	// Create errgroup for parallel operations
	g, gCtx := errgroup.WithContext(ctx)

	// Channel for collecting measurements
	measurementsChan := make(chan []*domain.Measurement, 1)
	defer close(measurementsChan)

	// Parallel query execution
	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("Query panic recovered: %v", rec)
			}
		}()

		flux := r.buildFluxQuery(params)
		log.Printf("Executing Flux query: %s", flux)

		result, err := r.queryAPI.Query(gCtx, flux)
		if err != nil {
			return fmt.Errorf("failed to execute query: %w", err)
		}
		defer result.Close()

		var measurements []*domain.Measurement

		// Process results concurrently if we have multiple records
		recordChan := make(chan map[string]interface{}, 100)
		processingDone := make(chan struct{})
		var mu sync.Mutex

		// Start record processor goroutine
		go func() {
			defer close(processingDone)
			for record := range recordChan {
				measurement := models.FromInfluxRecord(record)
				if measurement.ControllerID != "" {
					mu.Lock()
					measurements = append(measurements, measurement)
					mu.Unlock()
				}
			}
		}()

		// Read all records and send to processing channel
		for result.Next() {
			select {
			case recordChan <- result.Record().Values():
			case <-gCtx.Done():
				close(recordChan)
				return gCtx.Err()
			}
		}
		close(recordChan)

		// Wait for processing to complete
		select {
		case <-processingDone:
		case <-gCtx.Done():
			return gCtx.Err()
		}

		if result.Err() != nil {
			return fmt.Errorf("error reading query results: %w", result.Err())
		}

		// Send measurements to main channel
		select {
		case measurementsChan <- measurements:
		case <-gCtx.Done():
			return gCtx.Err()
		}

		return nil
	})

	// Wait for query completion
	if err := g.Wait(); err != nil {
		return nil, err
	}

	// Get results from channel
	var measurements []*domain.Measurement
	select {
	case measurements = <-measurementsChan:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	// Parallel merge operation
	var mergedMeasurements []*domain.Measurement
	mergeDone := make(chan []*domain.Measurement, 1)
	defer close(mergeDone)

	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("Merge panic recovered: %v", rec)
				mergeDone <- measurements // Return original measurements if merge fails
			}
		}()

		merged := models.MergeMeasurements(measurements)
		mergeDone <- merged
	}()

	// Wait for merge completion
	select {
	case mergedMeasurements = <-mergeDone:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	log.Printf("Retrieved %d measurements (merged from %d records)",
		len(mergedMeasurements), len(measurements))

	return mergedMeasurements, nil
}

// HealthCheck verifies the connection to InfluxDB
func (r *influxRepository) HealthCheck(ctx context.Context) error {
	health, err := r.client.Health(ctx)
	if err != nil {
		return fmt.Errorf("InfluxDB health check failed: %w", err)
	}

	if health.Status != "pass" {
		message := ""
		if health.Message != nil {
			message = *health.Message
		}
		return fmt.Errorf("InfluxDB is not healthy: %s", message)
	}

	return nil
}

// Close closes the InfluxDB client connection
func (r *influxRepository) Close() {
	r.client.Close()
	log.Println("InfluxDB client connection closed")
}

// buildFluxQuery constructs a Flux query based on the provided parameters
func (r *influxRepository) buildFluxQuery(params *domain.QueryParams) string {
	var queryParts []string

	// Base query
	queryParts = append(queryParts, fmt.Sprintf(`from(bucket: "%s")`, r.bucket))

	// Time range
	timeRange := "|> range(start: -30d)" // Default: last 30 days
	if params.StartTime != nil {
		if params.EndTime != nil {
			timeRange = fmt.Sprintf("|> range(start: %s, stop: %s)",
				params.StartTime.Format(time.RFC3339),
				params.EndTime.Format(time.RFC3339))
		} else {
			timeRange = fmt.Sprintf("|> range(start: %s)",
				params.StartTime.Format(time.RFC3339))
		}
	} else if params.EndTime != nil {
		timeRange = fmt.Sprintf("|> range(start: -30d, stop: %s)",
			params.EndTime.Format(time.RFC3339))
	}
	queryParts = append(queryParts, timeRange)

	// Filter by measurement name
	queryParts = append(queryParts, fmt.Sprintf(`|> filter(fn: (r) => r["_measurement"] == "%s")`,
		models.MeasurementName))

	// Filter by controller ID if specified
	if params.ControllerID != nil {
		queryParts = append(queryParts, fmt.Sprintf(`|> filter(fn: (r) => r["controller_id"] == "%s")`,
			*params.ControllerID))
	}

	// Add aggregation if interval is specified
	if params.Interval != nil {
		queryParts = append(queryParts, fmt.Sprintf(`|> aggregateWindow(every: %s, fn: mean, createEmpty: false)`,
			*params.Interval))
	}

	// Sort by time
	queryParts = append(queryParts, "|> sort(columns: [\"_time\"])")

	// Limit results if specified
	if params.Limit != nil {
		queryParts = append(queryParts, fmt.Sprintf("|> limit(n: %d)", *params.Limit))
	}

	return strings.Join(queryParts, " ")
}
