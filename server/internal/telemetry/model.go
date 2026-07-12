package telemetry

import (
	"time"
)

type GpsEvent struct {
	Id        string    `db:"id"`
	EventId   string    `db:"event_id"`
	DeviceId  string    `db:"device_id"`
	Timestamp time.Time `db:"timestamp"`
	Speed     float32   `db:"speed"`
	Latitude  string    `db:"latitude"`
	Longitude string    `db:"longitude"`
}
