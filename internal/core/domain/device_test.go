package domain_test

import (
	"testing"
	"time"

	"telemetry-service/internal/core/domain"
)

func TestDevice_RecordTemperature(t *testing.T) {
	t.Run("Record when active", func(t *testing.T) {
		device := domain.NewDevice("dev-1", true)
		reading, _ := domain.NewTemperatureReading(25.0, time.Now())

		err := device.RecordTemperature(reading)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("Fail when inactive", func(t *testing.T) {
		device := domain.NewDevice("dev-1", false)
		reading, _ := domain.NewTemperatureReading(25.0, time.Now())

		err := device.RecordTemperature(reading)
		if err != domain.ErrDeviceInactive {
			t.Errorf("expected ErrDeviceInactive, got %v", err)
		}
	})
}
