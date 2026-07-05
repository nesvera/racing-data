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
