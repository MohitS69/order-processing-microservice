package kafka

import (
	"context"
	"fmt"
	"log/slog"
	"shared/telemetry"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Producer struct {
	client *kgo.Client
}

func NewProducer(brokers []string) (*Producer, error) {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		// Add timeout for requests to prevent indefinite hanging
		kgo.RequestTimeoutOverhead(10*time.Second),
		kgo.ProduceRequestTimeout(10*time.Second),
		// Retry configuration
		kgo.RequestRetries(3),
		kgo.AllowAutoTopicCreation(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create kafka client: %w", err)
	}

	// Test connection with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx); err != nil {
		slog.Warn("Could not connect to Kafka brokers", "brokers", brokers, "error", err)
	}

	return &Producer{client: client}, nil
}

func (p *Producer) Publish(ctx context.Context, topic string, key, value []byte) error {
	start := time.Now()
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
	}

	record := &kgo.Record{
		Topic: topic,
		Key:   key,
		Value: value,
	}
	for key, value := range telemetry.InjectKafkaHeaders(ctx) {
		record.Headers = append(record.Headers, kgo.RecordHeader{
			Key:   key,
			Value: []byte(value),
		})
	}

	results := p.client.ProduceSync(ctx, record)
	if err := results.FirstErr(); err != nil {
		telemetry.RecordKafkaPublish(ctx, topic, time.Since(start), false)
		return fmt.Errorf("failed to produce record to topic %s: %w", topic, err)
	}

	telemetry.RecordKafkaPublish(ctx, topic, time.Since(start), true)
	slog.InfoContext(ctx, "Published message to topic", "topic", topic)
	return nil
}

func (p *Producer) Close() {
	p.client.Close()
}
