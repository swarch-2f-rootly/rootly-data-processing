package config

import (
	"fmt"
	"os"
	"rootly-data-management-backend/internal/core/ports"
	"strings"
)

// AppConfig holds all application configuration
type AppConfig struct {
	Server   ServerConfig
	InfluxDB InfluxDBConfig
	MinIO    MinIOConfig
	Network  NetworkConfig
	Kafka    KafkaConfig
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Host string
	Port string
}

// InfluxDBConfig holds InfluxDB-related configuration
type InfluxDBConfig struct {
	URL    string
	Token  string
	Bucket string
	Org    string
}

// MinIOConfig holds MinIO-related configuration
type MinIOConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	UseSSL    bool
}

// NetworkConfig holds network-related configuration
type NetworkConfig struct {
	ExternalPort string
	HostIP       string
}

// KafkaConfig holds Kafka-related configuration
type KafkaConfig struct {
	Brokers []string
	Topic   string
	GroupID string
}

// NewAppConfig creates a new application configuration from environment variables
func NewAppConfig(logger ports.Logger) (*AppConfig, error) {
	config := &AppConfig{
		Server: ServerConfig{
			Port: getEnvOrDefault("SERVERS_INTERNAL_PORT", "8000"),
			Host: getEnvOrDefault("HOST", "0.0.0.0"),
		},
		InfluxDB: InfluxDBConfig{
			URL:    getEnvOrDefault("INFLUXDB_URL", "http://localhost:8086"),
			Token:  os.Getenv("INFLUXDB_TOKEN"),
			Bucket: getEnvOrDefault("DOCKER_INFLUXDB_INIT_BUCKET", "agricultural_data"),
			Org:    getEnvOrDefault("DOCKER_INFLUXDB_INIT_ORG", "rootly"),
		},
		MinIO: MinIOConfig{
			Endpoint:  getEnvOrDefault("MINIO_ENDPOINT", "localhost:9000"),
			AccessKey: getEnvOrDefault("MINIO_ROOT_USER", "admin"),
			SecretKey: getEnvOrDefault("MINIO_ROOT_PASSWORD", "admin123"),
			Bucket:    getEnvOrDefault("MINIO_BUCKET", "raw-data"),
			UseSSL:    strings.ToLower(getEnvOrDefault("MINIO_USE_SSL", "false")) == "true",
		},
		Network: NetworkConfig{
			ExternalPort: getEnvOrDefault("EXTERNAL_PORT", "8002"),
			HostIP:       getEnvOrDefault("HOST_IP", ""),
		},
		Kafka: KafkaConfig{
			Brokers: parseKafkaBrokers(getEnvOrDefault("KAFKA_BROKERS", "localhost:9092")),
			Topic:   getEnvOrDefault("KAFKA_TOPIC", "raw.measurements"),
			GroupID: getEnvOrDefault("KAFKA_GROUP_ID", "data-management-consumer"),
		},
	}

	// Validate required configuration
	if err := config.validate(logger); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return config, nil
}

// validate performs validation on the configuration
func (c *AppConfig) validate(logger ports.Logger) error {
	if c.InfluxDB.Token == "" {
		return fmt.Errorf("INFLUXDB_TOKEN environment variable is required")
	}

	// Log configuration summary (without sensitive data)
	logger.Info("configuration_loaded server_port=%s influxdb_url=%s minio_endpoint=%s kafka_brokers=%v kafka_topic=%s external_port=%s",
		c.Server.Port, c.InfluxDB.URL, c.MinIO.Endpoint, c.Kafka.Brokers, c.Kafka.Topic, c.Network.ExternalPort)

	return nil
}

// getEnvOrDefault gets an environment variable or returns a default value
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// parseKafkaBrokers parses Kafka brokers from environment variable
func parseKafkaBrokers(brokersStr string) []string {
	if brokersStr == "" {
		return []string{"localhost:9092"}
	}

	return strings.Split(brokersStr, ",")
}
