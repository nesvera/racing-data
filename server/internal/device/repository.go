package device

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"github.com/lib/pq"
)

type Repository struct {
	db *sql.DB
}

var ErrDuplicateKeyValueUniqueConstraint = errors.New("duplicate key value violates unique constraint")

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func postgresErrorTransform(err error) error {
	if err == nil {
		return nil
	}

	pgError, ok := err.(*pq.Error)
	if ok {
		switch pgError.Code {
		case "23505":
			return ErrDuplicateKeyValueUniqueConstraint
		default:
			return err
		}
	}

	if errors.Is(err, sql.ErrNoRows) {
		return ErrDeviceNoRow
	}

	return err
}

func (r *Repository) CreateDeviceDb(ctx context.Context, device Device) (Device, error) {
	var out Device
	err := r.db.QueryRowContext(
		ctx,
		"INSERT INTO devices (name, external_id) VALUES ($1, $2) RETURNING id, name, external_id, created_at",
		device.Name,
		device.ExternalId,
	).Scan(&out.Id, &out.Name, &out.ExternalId, &out.CreatedAt)

	if err != nil {
		slog.Info("CreateDeviceDb", "Error", err)

		pqErr := postgresErrorTransform(err)

		if errors.Is(pqErr, ErrDuplicateKeyValueUniqueConstraint) {
			return Device{}, ErrDeviceExternalIdAlreadyExists
		}

		return Device{}, err
	}

	return out, nil
}

func (r *Repository) ListDevicesDb(ctx context.Context) ([]Device, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, name, external_id, created_at from devices")
	if err != nil {
		return []Device{}, err
	}
	defer rows.Close()

	var devices []Device
	for rows.Next() {
		var d Device
		err := rows.Scan(&d.Id, &d.Name, &d.ExternalId, &d.CreatedAt)
		if err != nil {
			slog.Error("ListDevicesDb - Failure while scanning rows", "error", err)
			continue
		}

		devices = append(devices, d)
	}

	if err := rows.Err(); err != nil {
		return []Device{}, err
	}

	return devices, nil
}

func (r *Repository) GetDeviceDb(ctx context.Context, id string) (Device, error) {
	var device Device
	err := r.db.QueryRowContext(
		ctx,
		"SELECT id, name, external_id, created_at FROM devices WHERE id = $1",
		id,
	).Scan(&device.Id, &device.Name, &device.ExternalId, &device.CreatedAt)

	if err != nil {
		return Device{}, postgresErrorTransform(err)
	}

	return device, nil
}
