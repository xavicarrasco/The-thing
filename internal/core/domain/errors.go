package domain

import "errors"

var (
	ErrInvalidTemperature = errors.New("temperature reading is out of acceptable bounds")
	ErrDeviceInactive     = errors.New("cannot read temperature from an inactive device")
)
