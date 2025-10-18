package consumers

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"rootly-data-management-backend/internal/core/domain"
	"rootly-data-management-backend/internal/core/ports"

	"github.com/segmentio/kafka-go"
)

// KafkaConsumer represents a Kafka consumer for measurement data
type KafkaConsumer struct {
	reader         *kafka.Reader
	measurementSvc ports.MeasurementService
	logger         ports.Logger
	wg             sync.WaitGroup
	stopCh         chan struct{}
}

// NewKafkaConsumer creates a new Kafka consumer
func NewKafkaConsumer(
	brokers []string,
	topic string,
	groupID string,
	measurementSvc ports.MeasurementService,
	logger ports.Logger,
) *KafkaConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})

	return &KafkaConsumer{
		reader:         reader,
		measurementSvc: measurementSvc,
		logger:         logger,
		stopCh:         make(chan struct{}),
	}
}

// Start begins consuming messages from Kafka
func (kc *KafkaConsumer) Start(ctx context.Context) error {
	kc.wg.Add(1)
	go kc.consumeMessages(ctx)

	kc.logger.Info("kafka_consumer_started topic=%s", kc.reader.Config().Topic)
	return nil
}

// Stop gracefully stops the consumer
func (kc *KafkaConsumer) Stop() error {
	kc.logger.Info("stopping_kafka_consumer")

	// Signal stop
	close(kc.stopCh)

	// Wait for goroutine to finish
	kc.wg.Wait()

	// Close the reader
	if err := kc.reader.Close(); err != nil {
		kc.logger.Error("error_closing_kafka_reader error=%v", err)
		return err
	}

	kc.logger.Info("kafka_consumer_stopped")
	return nil
}

// consumeMessages continuously reads messages from Kafka
func (kc *KafkaConsumer) consumeMessages(ctx context.Context) {
	defer kc.wg.Done()

	for {
		select {
		case <-ctx.Done():
			kc.logger.Info("context_cancelled_stopping_consumer")
			return
		case <-kc.stopCh:
			kc.logger.Info("stop_signal_received_stopping_consumer")
			return
		default:
			kc.processNextMessage(ctx)
		}
	}
}

// processNextMessage reads and processes the next message from Kafka
func (kc *KafkaConsumer) processNextMessage(ctx context.Context) {
	// Set a timeout for reading the message
	readCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	msg, err := kc.reader.ReadMessage(readCtx)
	if err != nil {
		if err != context.Canceled && err != context.DeadlineExceeded {
			kc.logger.Error("error_reading_kafka_message error=%v", err)
		}
		return
	}

	kc.logger.Info("received_kafka_message offset=%d key=%s", msg.Offset, string(msg.Key))

	// Process the message
	if err := kc.processMessage(ctx, msg); err != nil {
		kc.logger.Error("error_processing_message offset=%d error=%v", msg.Offset, err)
		// Don't commit the message if processing failed
		return
	}

	// Commit the message (mark as processed)
	if err := kc.reader.CommitMessages(ctx, msg); err != nil {
		kc.logger.Error("error_committing_message offset=%d error=%v", msg.Offset, err)
	}
}

// processMessage processes a single Kafka message
func (kc *KafkaConsumer) processMessage(ctx context.Context, msg kafka.Message) error {
	// Parse the message as measurement data
	var measurementData map[string]interface{}
	if err := json.Unmarshal(msg.Value, &measurementData); err != nil {
		return fmt.Errorf("failed to unmarshal message: %w", err)
	}

	// Extract measurement fields
	idController, ok := measurementData["id_controller"].(string)
	if !ok || idController == "" {
		return fmt.Errorf("missing or invalid id_controller field")
	}

	// Extract optional fields
	var soilHumidity, airHumidity, temperature, lightIntensity *float64

	if val, exists := measurementData["soil_humidity"]; exists && val != nil {
		if floatVal, ok := val.(float64); ok {
			soilHumidity = &floatVal
		}
	}

	if val, exists := measurementData["air_humidity"]; exists && val != nil {
		if floatVal, ok := val.(float64); ok {
			airHumidity = &floatVal
		}
	}

	if val, exists := measurementData["temperature"]; exists && val != nil {
		if floatVal, ok := val.(float64); ok {
			temperature = &floatVal
		}
	}

	if val, exists := measurementData["light_intensity"]; exists && val != nil {
		if floatVal, ok := val.(float64); ok {
			lightIntensity = &floatVal
		}
	}

	// Extract timestamp
	var timestamp time.Time
	if val, exists := measurementData["timestamp"]; exists && val != nil {
		if strVal, ok := val.(string); ok {
			if parsedTime, err := time.Parse(time.RFC3339, strVal); err == nil {
				timestamp = parsedTime
			} else {
				// Try other common formats or use current time
				kc.logger.Warn("failed_to_parse_timestamp_using_current_time timestamp_value=%s", strVal)
			}
		}
	}

	// If timestamp is zero, use current time
	if timestamp.IsZero() {
		timestamp = time.Now().UTC()
	}

	// Create domain measurement
	measurement, err := domain.NewMeasurementWithTimestamp(
		idController,
		soilHumidity,
		airHumidity,
		temperature,
		lightIntensity,
		timestamp,
	)
	if err != nil {
		return fmt.Errorf("failed to create measurement: %w", err)
	}

	// Store the measurement
	if err := kc.measurementSvc.StoreMeasurement(ctx, measurement); err != nil {
		return fmt.Errorf("failed to store measurement: %w", err)
	}

	kc.logger.Info("measurement_processed_successfully controller_id=%s timestamp=%s",
		idController, timestamp.Format(time.RFC3339))

	return nil
}
