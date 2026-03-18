package domain_test

import (
	"testing"
	"time"

	"telemetry-service/internal/core/domain"
)

func TestNewTemperatureReading(t *testing.T) {
	t.Run("Valid Reading", func(t *testing.T) {
		reading, err := domain.NewTemperatureReading(22.5, time.Now())
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if reading.Value != 22.5 {
			t.Errorf("expected 22.5, got %f", reading.Value)
		}
	})

	t.Run("Absolute Zero Violation", func(t *testing.T) {
		_, err := domain.NewTemperatureReading(-300.0, time.Now())
		if err != domain.ErrInvalidTemperature {
			t.Errorf("expected ErrInvalidTemperature, got %v", err)
		}
	})
}
