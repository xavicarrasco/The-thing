package kafka

import (
	"context"
	"fmt"

	"github.com/hamba/avro/v2"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/sr"
	"telemetry-service/internal/core/domain"
	"telemetry-service/schemas"
)

type KafkaEventPublisher struct {
	client *kgo.Client
	topic  string
	serde  *sr.Serde
}

func NewKafkaEventPublisher(brokers string, srClient *sr.Client, topic string) (*KafkaEventPublisher, error) {
	cl, err := kgo.NewClient(
		kgo.SeedBrokers(brokers),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create kafka producer: %w", err)
	}

	parsedSchema, err := avro.Parse(schemas.TemperatureEventSchema)
	if err != nil {
		return nil, fmt.Errorf("failed to parse avro schema: %w", err)
	}

	// Register schema in Apicurio
	subject := topic + "-value"
	ss, err := srClient.CreateSchema(context.Background(), subject, sr.Schema{
		Schema: schemas.TemperatureEventSchema,
		Type:   sr.TypeAvro,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create schema in registry: %w", err)
	}

	var serde sr.Serde
	serde.Register(
		ss.ID,
		schemas.TemperatureEvent{},
		sr.EncodeFn(func(v any) ([]byte, error) {
			return avro.Marshal(parsedSchema, v)
		}),
		sr.DecodeFn(func(b []byte, v any) error {
			return fmt.Errorf("implement me in decode later") // Publisher doesn't decode
		}),
	)

	return &KafkaEventPublisher{
		client: cl,
		topic:  topic,
		serde:  &serde,
	}, nil
}

func (p *KafkaEventPublisher) PublishTemperatureRecorded(ctx context.Context, deviceID string, reading domain.TemperatureReading) error {
	event := schemas.TemperatureEvent{
		DeviceID:  deviceID,
		Value:     reading.Value,
		Timestamp: reading.Timestamp.UnixMilli(),
	}

	payload, err := p.serde.Encode(event)
	if err != nil {
		return fmt.Errorf("failed to encode temperature event using avro: %w", err)
	}

	record := &kgo.Record{
		Topic: p.topic,
		Key:   []byte(deviceID),
		Value: payload,
	}

	results := p.client.ProduceSync(ctx, record)
	if results.FirstErr() != nil {
		return fmt.Errorf("delivery failed: %w", results.FirstErr())
	}
	
	return nil
}

func (p *KafkaEventPublisher) Close() {
	p.client.Close()
}
