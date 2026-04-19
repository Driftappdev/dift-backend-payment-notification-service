package event

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
)

// KafkaConsumer implements Client with per-topic readers.
type KafkaConsumer struct {
	brokers []string
	groupID string

	mu      sync.Mutex
	readers []*kafka.Reader
}

func NewKafkaConsumer(brokers []string, groupID string) *KafkaConsumer {
	return &KafkaConsumer{brokers: brokers, groupID: groupID}
}

func (c *KafkaConsumer) Subscribe(ctx context.Context, topic string, handler func([]byte)) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  c.brokers,
		GroupID:  c.groupID,
		Topic:    topic,
		MinBytes: 1,
		MaxBytes: 10 * 1e6,
	})

	c.mu.Lock()
	c.readers = append(c.readers, reader)
	c.mu.Unlock()

	log.Printf("[KafkaConsumer] Subscribing to topic: %s", topic)

	go func() {
		defer func() { _ = reader.Close() }()
		for {
			m, err := reader.FetchMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					log.Printf("[KafkaConsumer] Context canceled, stopping topic: %s", topic)
					return
				}
				log.Printf("[KafkaConsumer] Error fetching topic %s: %v", topic, err)
				time.Sleep(500 * time.Millisecond)
				continue
			}

			handler(m.Value)

			if err := reader.CommitMessages(ctx, m); err != nil {
				log.Printf("[KafkaConsumer] Commit failed topic %s: %v", topic, err)
			}
		}
	}()
}

func (c *KafkaConsumer) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var lastErr error
	for _, reader := range c.readers {
		if err := reader.Close(); err != nil {
			lastErr = err
		}
	}
	c.readers = nil
	return lastErr
}
