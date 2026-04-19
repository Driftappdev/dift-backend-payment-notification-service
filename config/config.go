package config

import (
	"log"

	"github.com/spf13/viper"
)

// Config holds application configuration for Notification Service
type Config struct {
	// Server
	HTTPPort int
	GRPCPort int
	Timeout  int // ms

	// Kafka / Redpanda
	KafkaBrokers []string
	KafkaGroup   string

	KafkaMatchingTopic     string // รับจาก Matching Service
	KafkaDriverCancelTopic string // รับเหตุการณ์ยกเลิกของ driver
	KafkaOrderTopic        string // ส่งไป Order Service
	KafkaDriverTopic       string // ส่งไป Driver Service

	// MQTT settings (for real-time notifications)
	MQTTBroker         string
	MQTTTopicDriver    string
	MQTTTopicPassenger string
	MQTTSecure         bool

	// Redis / Cache
	RedisURL                string
	RedisPassword           string
	RedisDB                 int
	RedisTTL                string
	RedisNotificationPrefix string
}

// LoadConfig loads configuration from config.yaml and environment variables
func LoadConfig() *Config {
	v := viper.New()
	v.SetConfigFile("./config/config.yaml")
	v.AutomaticEnv() // allow overriding by environment variables

	if err := v.ReadInConfig(); err != nil {
		log.Printf("[Config] Warning reading config file, using defaults/env: %v", err)
	}

	cfg := &Config{
		// Server
		HTTPPort: v.GetInt("server.http_port"),
		GRPCPort: v.GetInt("server.grpc_port"),
		Timeout:  v.GetInt("server.timeout_ms"),

		// Kafka
		KafkaBrokers:           v.GetStringSlice("kafka.brokers"),
		KafkaGroup:             v.GetString("kafka.group"),
		KafkaMatchingTopic:     v.GetString("kafka.matching_topic"),
		KafkaDriverCancelTopic: v.GetString("kafka.cancel_topic"),
		KafkaOrderTopic:        v.GetString("kafka.order_topic"),
		KafkaDriverTopic:       v.GetString("kafka.driver_topic"),

		// MQTT
		MQTTBroker:         v.GetString("mqtt.broker"),
		MQTTTopicDriver:    v.GetString("mqtt.driver_topic"),
		MQTTTopicPassenger: v.GetString("mqtt.passenger_topic"),
		MQTTSecure:         v.GetBool("mqtt.secure"),

		// Redis
		RedisURL:                v.GetString("redis.url"),
		RedisPassword:           v.GetString("redis.password"),
		RedisDB:                 v.GetInt("redis.db"),
		RedisTTL:                v.GetString("redis.ttl"),
		RedisNotificationPrefix: v.GetString("redis.keys.notification_prefix"),
	}

	// Fallback defaults
	if cfg.HTTPPort == 0 {
		cfg.HTTPPort = 2222
	}
	if cfg.GRPCPort == 0 {
		cfg.GRPCPort = 5051
	}
	if cfg.KafkaGroup == "" {
		cfg.KafkaGroup = "notification-service-group"
	}
	if cfg.KafkaMatchingTopic == "" {
		cfg.KafkaMatchingTopic = "matching-events"
	}
	if cfg.KafkaDriverCancelTopic == "" {
		cfg.KafkaDriverCancelTopic = "notification.cancel.events"
	}
	if cfg.KafkaOrderTopic == "" {
		cfg.KafkaOrderTopic = "match-results"
	}
	if cfg.KafkaDriverTopic == "" {
		cfg.KafkaDriverTopic = "notification.driver.assignment"
	}
	if cfg.MQTTBroker == "" {
		cfg.MQTTBroker = "tcp://mqtt-broker:1883"
	}
	if cfg.MQTTTopicDriver == "" {
		cfg.MQTTTopicDriver = "ui/driver/notification"
	}
	if cfg.MQTTTopicPassenger == "" {
		cfg.MQTTTopicPassenger = "ui/passenger/notification"
	}
	if cfg.RedisTTL == "" {
		cfg.RedisTTL = "30s"
	}
	if cfg.RedisNotificationPrefix == "" {
		cfg.RedisNotificationPrefix = "notification:"
	}

	log.Printf("[Config] Loaded configuration: %+v", cfg)
	return cfg
}
