package kafka

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hamba/avro/v2"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/sr"
	"telemetry-service/internal/core/services"
	"telemetry-service/schemas"
)

type TelemetryConsumer struct {
	client  *kgo.Client
	service *services.TelemetryService
	serde   *sr.Serde
}

func NewTelemetryConsumer(brokers string, groupID string, topic string, service *services.TelemetryService, srClient *sr.Client) (*TelemetryConsumer, error) {
	cl, err := kgo.NewClient(
		kgo.SeedBrokers(brokers),
		kgo.ConsumeTopics(topic),
		kgo.ConsumerGroup(groupID),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create kafka consumer: %w", err)
	}

	// Ensure the schema exists in Apicurio idempotently
	subject := topic + "-value"
	ss, err := srClient.CreateSchema(context.Background(), subject, sr.Schema{
		Schema: schemas.TemperatureEventSchema,
		Type:   sr.TypeAvro,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to register schema in registry: %w", err)
	}

	parsedSchema, err := avro.Parse(ss.Schema.Schema)
	if err != nil {
		return nil, fmt.Errorf("failed to parse avro schema: %w", err)
	}

	var serde sr.Serde
	serde.Register(
		ss.ID,
		schemas.TemperatureEvent{},
		sr.EncodeFn(func(v any) ([]byte, error) {
			return []byte("implement me in encode later"), nil // Consumer doesn't encode
		}),
		sr.DecodeFn(func(b []byte, v any) error {
			return avro.Unmarshal(parsedSchema, b, v)
		}),
	)

	return &TelemetryConsumer{
		client:  cl,
		service: service,
		serde:   &serde,
	}, nil
}

func (c *TelemetryConsumer) Start(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			fetches := c.client.PollFetches(ctx)
			if fetches.IsClientClosed() {
				return nil
			}

			errs := fetches.Errors()
			for _, err := range errs {
				log.Printf("Fetch error: %v\n", err.Err)
			}

			fetches.EachRecord(func(record *kgo.Record) {
				var event schemas.TemperatureEvent
				if err := c.serde.Decode(record.Value, &event); err != nil {
					log.Printf("Failed to decode avro message: %v\n", err)
					return
				}

				// Call the core Application use case
				timestamp := time.UnixMilli(event.Timestamp)
				err := c.service.RecordTemperature(ctx, event.DeviceID, event.Value, timestamp)
				if err != nil {
					log.Printf("Failed to record temperature for device %s: %v\n", event.DeviceID, err)
				} else {
					log.Printf("Successfully recorded temperature %f for device %s\n", event.Value, event.DeviceID)
				}
			})
		}
	}
}

func (c *TelemetryConsumer) Close() error {
	c.client.Close()
	return nil
}
