package ports

import (
	"context"

	"telemetry-service/internal/core/domain"
)

// TelemetryRepository defines how we store and retrieve telemetry data.
type TelemetryRepository interface {
	SaveDevice(ctx context.Context, device domain.Device) error
	GetDevice(ctx context.Context, id string) (domain.Device, error)
	SaveTemperatureReading(ctx context.Context, deviceID string, reading domain.TemperatureReading) error
	GetDeviceTemperatures(ctx context.Context, deviceID string) ([]domain.TemperatureReading, error)
}

// EventPublisher defines how we publish domain events (e.g., to Kafka).
type EventPublisher interface {
	PublishTemperatureRecorded(ctx context.Context, deviceID string, reading domain.TemperatureReading) error
}
