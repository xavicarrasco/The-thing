package domain

// Device represents an IoT asset that we are monitoring.
type Device struct {
	ID       string
	IsActive bool
}

// NewDevice creates a new Device.
func NewDevice(id string, isActive bool) Device {
	return Device{
		ID:       id,
		IsActive: isActive,
	}
}

// RecordTemperature applies a new reading to the device domain logic.
// For now, it just validates if the device is permitted to record readings.
func (d *Device) RecordTemperature(reading TemperatureReading) error {
	if !d.IsActive {
		return ErrDeviceInactive
	}
	return nil
}
