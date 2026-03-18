package repositories

import (
	"context"
	"database/sql"
	"errors"

	_ "github.com/lib/pq"
	"telemetry-service/internal/core/domain"
)

type PostgresTelemetryRepository struct {
	db *sql.DB
}

func NewPostgresTelemetryRepository(db *sql.DB) *PostgresTelemetryRepository {
	return &PostgresTelemetryRepository{db: db}
}

func (r *PostgresTelemetryRepository) SaveDevice(ctx context.Context, device domain.Device) error {
	query := `INSERT INTO devices (id, is_active) VALUES ($1, $2) ON CONFLICT (id) DO UPDATE SET is_active = EXCLUDED.is_active`
	_, err := r.db.ExecContext(ctx, query, device.ID, device.IsActive)
	return err
}

func (r *PostgresTelemetryRepository) GetDevice(ctx context.Context, id string) (domain.Device, error) {
	query := `SELECT id, is_active FROM devices WHERE id = $1`
	var device domain.Device
	err := r.db.QueryRowContext(ctx, query, id).Scan(&device.ID, &device.IsActive)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Device{}, errors.New("device not found")
		}
		return domain.Device{}, err
	}
	return device, nil
}

func (r *PostgresTelemetryRepository) SaveTemperatureReading(ctx context.Context, deviceID string, reading domain.TemperatureReading) error {
	query := `INSERT INTO temperature_readings (device_id, value, recorded_at) VALUES ($1, $2, $3)`
	_, err := r.db.ExecContext(ctx, query, deviceID, reading.Value, reading.Timestamp)
	return err
}

func (r *PostgresTelemetryRepository) GetDeviceTemperatures(ctx context.Context, deviceID string) ([]domain.TemperatureReading, error) {
	query := `SELECT value, recorded_at FROM temperature_readings WHERE device_id = $1 ORDER BY recorded_at DESC`
	rows, err := r.db.QueryContext(ctx, query, deviceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var readings []domain.TemperatureReading
	for rows.Next() {
		var reading domain.TemperatureReading
		if err := rows.Scan(&reading.Value, &reading.Timestamp); err != nil {
			return nil, err
		}
		readings = append(readings, reading)
	}
	
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return readings, nil
}
