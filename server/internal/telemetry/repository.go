package telemetry

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"github.com/lib/pq"
)

var ErrDeviceIdNotFound = errors.New("device id not found")
var ErrDuplicateEntry = errors.New("duplicate key value violates unique constraint")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

type eventRepo interface {
	CreateGpsEventDB(ctx context.Context, gpsEvent GpsEvent) error
}

func (r *Repository) CreateGpsEventDB(ctx context.Context, gpsEvent GpsEvent) error {
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO telemetry_events (device_id, event_id, timestamp, speed_kmh, latitude, longitude)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		gpsEvent.DeviceId,
		gpsEvent.EventId,
		gpsEvent.Timestamp,
		gpsEvent.Speed,
		gpsEvent.Latitude,
		gpsEvent.Longitude)

	if err != nil {
		slog.Info("CreateTelemetryEventDb", "Error", err)

		if pgErr, ok := errors.AsType[*pq.Error](err); ok {
			if pgErr.Code == "23505" && pgErr.Constraint == "telemetry_events_event_id_key" {
				return ErrDuplicateEntry
			}

			if pgErr.Code == "23503" && pgErr.Constraint == "telemetry_events_device_id_fkey" {
				return ErrDeviceIdNotFound
			}
		}
		return err
	}

	return nil
}
