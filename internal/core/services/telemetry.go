package services

import (
	"context"
	"time"

	"telemetry-service/internal/core/domain"
	"telemetry-service/internal/core/ports"
)

type TelemetryService struct {
	repo ports.TelemetryRepository
	pub  ports.EventPublisher
}

func NewTelemetryService(repo ports.TelemetryRepository, pub ports.EventPublisher) *TelemetryService {
	return &TelemetryService{
		repo: repo,
		pub:  pub,
	}
}

func (s *TelemetryService) RecordTemperature(ctx context.Context, deviceID string, temp float64, timestamp time.Time) error {
	device, err := s.repo.GetDevice(ctx, deviceID)
	if err != nil {
		return err
	}

	reading, err := domain.NewTemperatureReading(temp, timestamp)
	if err != nil {
		return err
	}

	if err := device.RecordTemperature(reading); err != nil {
		return err
	}

	if err := s.repo.SaveTemperatureReading(ctx, deviceID, reading); err != nil {
		return err
	}

	if err := s.pub.PublishTemperatureRecorded(ctx, deviceID, reading); err != nil {
		return err
	}

	return nil
}

func (s *TelemetryService) GetDeviceTemperatures(ctx context.Context, deviceID string) ([]domain.TemperatureReading, error) {
	// Let's ensure the device exists first (business logic)
	_, err := s.repo.GetDevice(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	
	return s.repo.GetDeviceTemperatures(ctx, deviceID)
}

func (s *TelemetryService) GetDevice(ctx context.Context, deviceID string) (domain.Device, error) {
	return s.repo.GetDevice(ctx, deviceID)
}
