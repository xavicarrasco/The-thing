package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hamba/avro/v2"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/sr"
	"telemetry-service/schemas"
)

func main() {
	brokers := "localhost:9092"
	cl, err := kgo.NewClient(
		kgo.SeedBrokers(brokers),
	)
	if err != nil {
		log.Fatalf("failed to create kafka client: %v", err)
	}
	defer cl.Close()

	parsedSchema, err := avro.Parse(schemas.TemperatureEventSchema)
	if err != nil {
		log.Fatalf("failed to parse schema: %v", err)
	}

	srClient, err := sr.NewClient(sr.URLs("http://localhost:8081/apis/ccompat/v6"))
	if err != nil {
		log.Fatalf("failed to create sr client: %v", err)
	}

	topic := "telemetry-readings"
	subject := topic + "-value"
	
	ss, err := srClient.CreateSchema(context.Background(), subject, sr.Schema{
		Schema: schemas.TemperatureEventSchema,
		Type:   sr.TypeAvro,
	})
	if err != nil {
		log.Fatalf("failed to register schema: %v", err)
	}

	var serde sr.Serde
	serde.Register(
		ss.ID,
		schemas.TemperatureEvent{},
		sr.EncodeFn(func(v any) ([]byte, error) {
			return avro.Marshal(parsedSchema, v)
		}),
	)

	event := schemas.TemperatureEvent{
		DeviceID:  "dev-1",
		Value:     27.8,
		Timestamp: time.Now().UnixMilli(),
	}

	payload, err := serde.Encode(event)
	if err != nil {
		log.Fatalf("failed to encode event: %v", err)
	}

	record := &kgo.Record{
		Topic: topic,
		Key:   []byte(event.DeviceID),
		Value: payload,
	}

	results := cl.ProduceSync(context.Background(), record)
	if results.FirstErr() != nil {
		log.Fatalf("failed to produce message: %v", results.FirstErr())
	}

	fmt.Printf("Successfully published simulated Avro telemetry event for device %s with value %.2f!\n", event.DeviceID, event.Value)
}
