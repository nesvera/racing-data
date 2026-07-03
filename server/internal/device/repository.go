package device

import (
	"context"
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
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
		return Device{}, err
	}

	return out, nil
}
