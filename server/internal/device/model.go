package device

import (
	"time"
)

type Device struct {
	Id         string    `db:"id"`
	Name       string    `db:"name"`
	ExternalId string    `db:"external_id"`
	CreatedAt  time.Time `db:"created_at"`
}

type CreateDeviceRequest struct {
	Name       string `json:"name"`
	ExternalId string `json:"external_id"`
}

type CreateDeviceResponse struct {
	Id string `json:"id"`
}
