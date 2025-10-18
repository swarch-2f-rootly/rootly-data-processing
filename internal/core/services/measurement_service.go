package services

import (
	"context"
	"fmt"
	"rootly-data-management-backend/internal/core/config"
	"rootly-data-management-backend/internal/core/domain"
	"rootly-data-management-backend/internal/core/ports"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

// measurementService implements the MeasurementService interface
type measurementService struct {
	dataLakeRepository ports.DataLakeRepository
	dataProcessor      ports.DataProcessorService
	dataWarehouseRepo  ports.MeasurementRepository
	logger             ports.Logger
	pendingWrites      chan *domain.Measurement
	stopChan           chan struct{}
	wg                 sync.WaitGroup
	isRunning          bool
	mu                 sync.RWMutex
}

// NewMeasurementService creates a new instance of the measurement service
func NewMeasurementService(
	dataLakeRepository ports.DataLakeRepository,
	dataProcessor ports.DataProcessorService,
	dataWarehouseRepo ports.MeasurementRepository,
	logger ports.Logger,
) ports.MeasurementService {
	service := &measurementService{
		dataLakeRepository: dataLakeRepository,
		dataProcessor:      dataProcessor,
		dataWarehouseRepo:  dataWarehouseRepo,
		logger:             logger,
		pendingWrites:      make(chan *domain.Measurement, config.AsyncProcessingBufferSize), // Buffer for async writes
		stopChan:           make(chan struct{}),
	}

	// Start background processor for async operations
	service.startAsyncProcessor()

	return service
}

// startAsyncProcessor starts the background goroutine for async operations
func (s *measurementService) startAsyncProcessor() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isRunning {
		return
	}

	s.isRunning = true
	s.wg.Add(1)

	go func() {
		defer s.wg.Done()
		defer func() {
			if rec := recover(); rec != nil {
				s.logger.Error("async_processor_panic_recovered error=%v", rec)
			}
		}()

		for {
			select {
			case measurement, ok := <-s.pendingWrites:
				if !ok {
					s.logger.Info("async_processor_channel_closed")
					return
				}

				// Process measurement through the data pipeline with independent timeout context
				processCtx, cancel := context.WithTimeout(context.Background(), config.OperationTimeout)

				// Step 1: Store raw data in data lake (MinIO)
				if err := s.storeRawData(processCtx, measurement); err != nil {
					s.logger.Error("store_raw_data_failed controller_id=%s error=%v", measurement.ControllerID, err)
					cancel()
					continue
				}

				// Step 2: Process/clean the data
				processedMeasurement, err := s.dataProcessor.ProcessMeasurement(processCtx, measurement)
				if err != nil {
					s.logger.Error("process_measurement_failed controller_id=%s error=%v", measurement.ControllerID, err)
					cancel()
					continue
				}

				// Step 3: Store processed data in data warehouse (InfluxDB)
				if err := s.storeProcessedData(processCtx, processedMeasurement); err != nil {
					s.logger.Error("store_processed_data_failed controller_id=%s error=%v", measurement.ControllerID, err)
				} else {
					s.logger.Info("measurement_processed_successfully controller_id=%s", measurement.ControllerID)
				}

				cancel()

			case <-s.stopChan:
				s.logger.Info("async_processor_stop_signal_received")
				return
			}
		}
	}()
}

// storeRawData stores raw measurement data in the data lake
func (s *measurementService) storeRawData(ctx context.Context, measurement *domain.Measurement) error {
	return s.dataLakeRepository.StoreRawMeasurement(ctx, measurement)
}

// storeProcessedData stores processed measurement data in the data warehouse
func (s *measurementService) storeProcessedData(ctx context.Context, measurement *domain.Measurement) error {
	storeDone := make(chan error, 1)
	defer close(storeDone)

	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				storeDone <- fmt.Errorf("store processed data panic: %v", rec)
			}
		}()
		storeDone <- s.dataWarehouseRepo.Store(ctx, measurement)
	}()

	select {
	case err := <-storeDone:
		return err
	case <-ctx.Done():
		return fmt.Errorf("store processed data operation timed out: %w", ctx.Err())
	}
}

// Stop gracefully stops the async processor and closes connections
func (s *measurementService) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.isRunning {
		return
	}

	close(s.stopChan)
	close(s.pendingWrites)
	s.wg.Wait()
	s.isRunning = false

	// Close data warehouse connection
	if closer, ok := s.dataWarehouseRepo.(interface{ Close() }); ok {
		closer.Close()
	}

	// Close data lake connection - call Close method directly since DataLakeRepository defines it
	s.dataLakeRepository.Close()

	s.logger.Info("measurement_service_stopped")
}

// StoreMeasurement processes and stores a new measurement
func (s *measurementService) StoreMeasurement(ctx context.Context, measurement *domain.Measurement) error {
	// First, validate synchronously to catch errors early
	if err := measurement.Validate(); err != nil {
		return fmt.Errorf("measurement validation failed: %w", err)
	}

	// Try async submission first, with fallback to sync
	s.mu.RLock()
	canAsync := s.isRunning
	s.mu.RUnlock()

	if canAsync {
		select {
		case s.pendingWrites <- measurement:
			// Successfully queued for async processing
			s.logger.Info("measurement_queued_for_async_processing controller_id=%s", measurement.ControllerID)
			return nil
		default:
			// Channel is full, fallback to synchronous processing
			s.logger.Warn("async_queue_full_fallback_to_sync controller_id=%s", measurement.ControllerID)
		}
	}

	// Synchronous processing fallback (only for data warehouse, raw data already stored)
	_, err := s.dataProcessor.ProcessMeasurement(ctx, measurement)
	if err != nil {
		return fmt.Errorf("failed to process measurement: %w", err)
	}
	return s.storeProcessedData(ctx, measurement)
}

// QueryMeasurements retrieves measurements based on query parameters
func (s *measurementService) QueryMeasurements(ctx context.Context, params *domain.QueryParams) ([]*domain.Measurement, error) {
	// Use errgroup for parallel validation and querying
	g, gCtx := errgroup.WithContext(ctx)

	var validationErr error
	var measurements []*domain.Measurement
	var queryErr error

	// Parallel validation
	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				s.logger.Error("query_measurements_validation_panic_recovered error=%v", rec)
			}
		}()

		if err := params.Validate(); err != nil {
			validationErr = fmt.Errorf("query parameters validation failed: %w", err)
			return validationErr
		}
		return nil
	})

	// Parallel query (starts after validation)
	g.Go(func() error {
		// Wait a bit for validation to potentially complete first
		select {
		case <-gCtx.Done():
			return gCtx.Err()
		case <-time.After(1 * time.Millisecond):
			// Continue with query
		}

		if validationErr != nil {
			return validationErr
		}

		defer func() {
			if rec := recover(); rec != nil {
				s.logger.Error("query_measurements_query_panic_recovered error=%v", rec)
			}
		}()

		result, err := s.dataWarehouseRepo.Query(gCtx, params)
		if err != nil {
			queryErr = fmt.Errorf("failed to query measurements: %w", err)
			return queryErr
		}

		measurements = result
		return nil
	})

	// Wait for all operations to complete
	if err := g.Wait(); err != nil {
		return nil, err
	}

	return measurements, nil
}

// HealthCheck verifies the service health
func (s *measurementService) HealthCheck(ctx context.Context) error {
	// Use errgroup for parallel health checks
	g, gCtx := errgroup.WithContext(ctx)

	var dataLakeHealthErr error
	var dataWarehouseHealthErr error
	var serviceHealthErr error

	// Check data lake health
	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				s.logger.Error("data_lake_health_check_panic_recovered error=%v", rec)
			}
		}()

		if err := s.dataLakeRepository.HealthCheck(gCtx); err != nil {
			dataLakeHealthErr = fmt.Errorf("data lake health check failed: %w", err)
			return dataLakeHealthErr
		}
		return nil
	})

	// Check data warehouse health
	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				s.logger.Error("data_warehouse_health_check_panic_recovered error=%v", rec)
			}
		}()

		if err := s.dataWarehouseRepo.HealthCheck(gCtx); err != nil {
			dataWarehouseHealthErr = fmt.Errorf("data warehouse health check failed: %w", err)
			return dataWarehouseHealthErr
		}
		return nil
	})

	// Check service internal health
	g.Go(func() error {
		defer func() {
			if rec := recover(); rec != nil {
				s.logger.Error("service_health_check_panic_recovered error=%v", rec)
			}
		}()

		s.mu.RLock()
		isRunning := s.isRunning
		s.mu.RUnlock()

		if !isRunning {
			serviceHealthErr = fmt.Errorf("async processor is not running")
			s.logger.Warn("async_processor_not_running")
		}

		return serviceHealthErr
	})

	// Wait for all health checks
	if err := g.Wait(); err != nil {
		return err
	}

	return nil
}
