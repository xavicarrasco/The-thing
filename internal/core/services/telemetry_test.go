package services_test

import (
	"context"
	"testing"
	"time"

	"telemetry-service/internal/core/domain"
	"telemetry-service/internal/core/services"
)

// MockRepository implements ports.TelemetryRepository
type MockRepository struct {
	Device        domain.Device
	GetErr        error
	SaveTempErr   error
	SavedReadings []domain.TemperatureReading
}

func (m *MockRepository) SaveDevice(ctx context.Context, device domain.Device) error {
	return nil
}

func (m *MockRepository) GetDevice(ctx context.Context, id string) (domain.Device, error) {
	return m.Device, m.GetErr
}

func (m *MockRepository) SaveTemperatureReading(ctx context.Context, deviceID string, reading domain.TemperatureReading) error {
	m.SavedReadings = append(m.SavedReadings, reading)
	return m.SaveTempErr
}

func (m *MockRepository) GetDeviceTemperatures(ctx context.Context, deviceID string) ([]domain.TemperatureReading, error) {
	return m.SavedReadings, nil
}

// MockPublisher implements ports.EventPublisher
type MockPublisher struct {
	PublishErr        error
	PublishedReadings []domain.TemperatureReading
}

func (m *MockPublisher) PublishTemperatureRecorded(ctx context.Context, deviceID string, reading domain.TemperatureReading) error {
	m.PublishedReadings = append(m.PublishedReadings, reading)
	return m.PublishErr
}

func TestRecordTemperature(t *testing.T) {
	t.Run("Successfully record and publish temperature", func(t *testing.T) {
		repo := &MockRepository{
			Device: domain.NewDevice("dev-1", true),
		}
		pub := &MockPublisher{}
		service := services.NewTelemetryService(repo, pub)

		err := service.RecordTemperature(context.Background(), "dev-1", 25.0, time.Now())

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(repo.SavedReadings) != 1 {
			t.Errorf("expected 1 reading saved, got %d", len(repo.SavedReadings))
		}
		if len(pub.PublishedReadings) != 1 {
			t.Errorf("expected 1 reading published, got %d", len(pub.PublishedReadings))
		}
	})

	t.Run("Fails if device is inactive", func(t *testing.T) {
		repo := &MockRepository{
			Device: domain.NewDevice("dev-1", false),
		}
		pub := &MockPublisher{}
		service := services.NewTelemetryService(repo, pub)

		err := service.RecordTemperature(context.Background(), "dev-1", 25.0, time.Now())

		if err != domain.ErrDeviceInactive {
			t.Errorf("expected ErrDeviceInactive, got %v", err)
		}
		if len(repo.SavedReadings) != 0 {
			t.Errorf("expected 0 readings saved, got %d", len(repo.SavedReadings))
		}
		if len(pub.PublishedReadings) != 0 {
			t.Errorf("expected 0 readings published, got %d", len(pub.PublishedReadings))
		}
	})
}
