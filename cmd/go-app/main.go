package main

import (
	"context"
	"os"
	"os/signal"
	"rootly-data-management-backend/internal/adapters/consumers"
	"rootly-data-management-backend/internal/adapters/logger"
	"rootly-data-management-backend/internal/adapters/repositories"
	"rootly-data-management-backend/internal/core/config"
	"rootly-data-management-backend/internal/core/services"
	"rootly-data-management-backend/internal/core/util"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	// Initialize logger
	appLogger := logger.NewDefaultLogger()

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		appLogger.Warn(".env file not found, using system environment variables")
	}

	// Load application configuration
	appConfig, err := config.NewAppConfig(appLogger)
	if err != nil {
		appLogger.Error("failed_to_load_configuration error=%v", err)
		os.Exit(1)
	}

	// Show consumer information
	appLogger.Info("=========================================")
	appLogger.Info("data_management_backend_starting")
	appLogger.Info("=========================================")
	appLogger.Info("kafka_consumer_will_consume_from:")
	appLogger.Info("  brokers: %v", appConfig.Kafka.Brokers)
	appLogger.Info("  topic: %s", appConfig.Kafka.Topic)
	appLogger.Info("  group_id: %s", appConfig.Kafka.GroupID)
	appLogger.Info("=========================================")

	// Initialize InfluxDB repository (data warehouse)
	appLogger.Info("connecting_to_influxdb_data_warehouse")
	influxRepository, err := repositories.NewInfluxRepository(
		appConfig.InfluxDB.URL,
		appConfig.InfluxDB.Token,
		appConfig.InfluxDB.Bucket,
		appConfig.InfluxDB.Org,
	)
	if err != nil {
		appLogger.Error("failed_to_initialize_influxdb_repository error=%v", err)
		os.Exit(1)
	}

	// Initialize MinIO repository (data lake)
	appLogger.Info("connecting_to_minio_data_lake")
	minioRepository, err := repositories.NewMinIORepository(
		appConfig.MinIO.Endpoint,
		appConfig.MinIO.AccessKey,
		appConfig.MinIO.SecretKey,
		appConfig.MinIO.Bucket,
		appConfig.MinIO.UseSSL,
	)
	if err != nil {
		appLogger.Error("failed_to_initialize_minio_repository error=%v", err)
		os.Exit(1)
	}

	// Initialize data processor
	appLogger.Info("initializing_data_processor")
	dataProcessor := services.NewDataProcessor(appLogger)

	// Initialize measurement service with all dependencies
	appLogger.Info("initializing_measurement_service")
	measurementSvc := services.NewMeasurementService(
		minioRepository,
		dataProcessor,
		influxRepository,
		appLogger,
	)

	// Execute data seeding if needed
	appLogger.Info("starting_data_seeding_process")
	seedingResult := util.RunDataSeeding(appLogger)
	appLogger.Info("data_seeding_process_completed result=%t", seedingResult)

	// Initialize Kafka consumer
	appLogger.Info("initializing_kafka_consumer")
	kafkaConsumer := consumers.NewKafkaConsumer(
		appConfig.Kafka.Brokers,
		appConfig.Kafka.Topic,
		appConfig.Kafka.GroupID,
		measurementSvc,
		appLogger,
	)

	// Start Kafka consumer
	if err := kafkaConsumer.Start(context.Background()); err != nil {
		appLogger.Error("failed_to_start_kafka_consumer error=%v", err)
		os.Exit(1)
	}

	appLogger.Info("agriculture_monitoring_system_started_successfully")
	appLogger.Info("kafka_consumer_started_and_listening")

	// Wait for interrupt signal to gracefully shutdown the consumer
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("shutting_down_consumer")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), config.GracefulShutdownTimeout)
	defer cancel()

	// Stop Kafka consumer
	if err := kafkaConsumer.Stop(); err != nil {
		appLogger.Warn("consumer_forced_to_shutdown error=%v", err)
	}

	// Wait for graceful shutdown timeout
	<-ctx.Done()

	// Stop measurement service async processor
	if closer, ok := measurementSvc.(interface{ Stop() }); ok {
		closer.Stop()
	}

	// Close data warehouse connection
	if closer, ok := influxRepository.(interface{ Close() }); ok {
		closer.Close()
	}

	// Close data lake connection - call Close method directly since DataLakeRepository defines it
	minioRepository.Close()

	appLogger.Info("consumer_shutdown_complete")
}
