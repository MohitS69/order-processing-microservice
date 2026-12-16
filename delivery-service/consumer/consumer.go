package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"shared/events"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kotel"
	"go.opentelemetry.io/otel/codes"
)

type Consumer struct {
	client *kgo.Client
	tracer *kotel.Tracer
	topic  string
	logger *slog.Logger
}

func New(brokers []string, topic string, logger *slog.Logger) (*Consumer, error) {
	if len(brokers) == 0 {
		return nil, errors.New("no kafka brokers configured")
	}
	tracer := kotel.NewTracer()
	kotelService := kotel.NewKotel(
		kotel.WithTracer(tracer),
		kotel.WithMeter(kotel.NewMeter()),
	)
	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.ConsumeTopics(topic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.AllowAutoTopicCreation(),
		kgo.WithHooks(kotelService.Hooks()...),
	)
	if err != nil {
		return nil, err
	}
	return &Consumer{client: client, tracer: tracer, topic: topic, logger: logger}, nil
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		fetches := c.client.PollFetches(ctx)
		if ctx.Err() != nil {
			return nil
		}
		fetches.EachError(func(topic string, partition int32, err error) {
			c.logger.WarnContext(ctx, "Kafka fetch error", "topic", topic, "partition", partition, "error", err)
		})
		fetches.EachRecord(func(record *kgo.Record) {
			c.handleRecord(ctx, record)
		})
	}
}

func (c *Consumer) handleRecord(_ context.Context, record *kgo.Record) {
	ctx, span := c.tracer.WithProcessSpan(record)
	defer span.End()

	var event events.OrderCreatedEvent
	if err := json.Unmarshal(record.Value, &event); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		c.logger.ErrorContext(ctx, "Failed to decode OrderCreated event", "topic", record.Topic, "error", err)
		return
	}

	c.logger.InfoContext(ctx, "Consumed OrderCreated event",
		"order_id", event.OrderId,
		"product_id", event.ProductId,
		"quantity", event.Quantity,
		"amount", event.Amount,
		"topic", record.Topic,
	)
}

func (c *Consumer) Close() {
	c.client.Close()
}
