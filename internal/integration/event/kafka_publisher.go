package event

import (
	"context"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

// Publisher interface
type Publisher interface {
	Publish(topic string, key string, value []byte) error
	Close() error
}

// KafkaPublisher implements Publisher
type KafkaPublisher struct {
	writer *kafka.Writer
}

// NewKafkaPublisher สร้าง Kafka/Redpanda publisher
func NewKafkaPublisher(brokers []string) *KafkaPublisher {
	return &KafkaPublisher{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Balancer:     &kafka.LeastBytes{},
			RequiredAcks: kafka.RequireAll,
			Async:        false, // ใช้ synchronous write เพื่อความปลอดภัย
		},
	}
}

// Publish ส่ง event ไป topic
func (p *KafkaPublisher) Publish(topic string, key string, value []byte) error {
	msg := kafka.Message{
		Key:   []byte(key),
		Value: value,
		Topic: topic,
		Time:  time.Now(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		log.Printf("[KafkaPublisher] Failed to publish message to topic %s, key=%s: %v", topic, key, err)
		return err
	}

	log.Printf("[KafkaPublisher] Published message to topic %s, key=%s", topic, key)
	return nil
}

// Close ปิด writer
func (p *KafkaPublisher) Close() error {
	if err := p.writer.Close(); err != nil {
		log.Printf("[KafkaPublisher] Failed to close writer: %v", err)
		return err
	}
	log.Println("[KafkaPublisher] Writer closed successfully")
	return nil
}
