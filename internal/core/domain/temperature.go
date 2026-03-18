package domain

import "time"

// TemperatureReading represents a single telemetry reading from a device.
// It is intended to be treated as an immutable Value Object.
type TemperatureReading struct {
	Value     float64
	Timestamp time.Time
}

// NewTemperatureReading creates a new reading, ensuring basic domain rules are met.
func NewTemperatureReading(value float64, timestamp time.Time) (TemperatureReading, error) {
	// Absolute zero in Celsius is -273.15, anything below that is physically impossible
	if value < -273.15 {
		return TemperatureReading{}, ErrInvalidTemperature
	}

	return TemperatureReading{
		Value:     value,
		Timestamp: timestamp,
	}, nil
}
