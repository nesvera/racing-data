package telemetry

import (
	"context"
	"errors"
	"math"
	"strconv"
	"time"
)

var ErrGpsEventIdEmpty = errors.New("Id is empty")
var ErrGpsEventDeviceIdEmpty = errors.New("Device id is empty")
var ErrGpsEventInvalidTimestamp = errors.New("Invalid timestamp")
var ErrGpsEventNegativeSpeed = errors.New("Negative speed")
var ErrGpsEventInvalidLatitude = errors.New("Invalid latitude")
var ErrGpsEventInvalidLongitude = errors.New("Invalid longitude")
var ErrGpsEventDeviceIdNotFound = errors.New("Device id not found")
var ErrGpsEventIdAlreadyExist = errors.New("Event id already exist")

type Service struct {
	repo eventRepo
}

func NewService(repo eventRepo) *Service {
	return &Service{repo: repo}
}

type GpsEventInput struct {
	EventId   string
	DeviceId  string
	Timestamp time.Time
	Speed     float32
	Latitude  string
	Longitude string
}

func validateGpsEventInput(event GpsEventInput) error {
	if len(event.EventId) == 0 {
		return ErrGpsEventIdEmpty
	}

	if len(event.DeviceId) == 0 {
		return ErrGpsEventDeviceIdEmpty
	}

	if event.Timestamp.IsZero() {
		return ErrGpsEventInvalidTimestamp
	}

	if event.Speed < 0 {
		return ErrGpsEventNegativeSpeed
	}

	latitude, err := strconv.ParseFloat(event.Latitude, 64)
	if err != nil {
		return ErrGpsEventInvalidLatitude
	}

	if math.Abs(latitude) > 90 {
		return ErrGpsEventInvalidLatitude
	}

	longitude, err := strconv.ParseFloat(event.Longitude, 64)
	if err != nil {
		return ErrGpsEventInvalidLongitude
	}

	if math.Abs(longitude) > 180 {
		return ErrGpsEventInvalidLongitude
	}

	return nil
}

func (s *Service) CreateGpsEvent(ctx context.Context, input GpsEventInput) error {
	err := validateGpsEventInput(input)
	if err != nil {
		return err
	}

	event := GpsEvent{
		EventId:   input.EventId,
		DeviceId:  input.DeviceId,
		Timestamp: input.Timestamp,
		Speed:     input.Speed,
		Latitude:  input.Latitude,
		Longitude: input.Longitude,
	}

	err = s.repo.CreateGpsEventDB(ctx, event)
	if err != nil {
		if errors.Is(err, ErrDeviceIdNotFound) {
			return ErrGpsEventDeviceIdNotFound
		}
		if errors.Is(err, ErrDuplicateEntry) {
			return ErrGpsEventIdAlreadyExist
		}

		return err
	}

	return nil
}
