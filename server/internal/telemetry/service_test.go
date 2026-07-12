package telemetry

import (
	"context"
	"errors"
	"testing"
	"time"
)

type mockRepo struct {
	err error
}

func (m *mockRepo) CreateGpsEventDB(ctx context.Context, e GpsEvent) error {
	return m.err
}

func TestCreateGpsEvent(t *testing.T) {

	tests := []struct {
		name  string
		event GpsEventInput
		err   error
	}{
		{
			name: "Empty event id",
			event: GpsEventInput{
				EventId:   "",
				DeviceId:  "10ba038e-48da-487b-96e8-8d32223847f4",
				Timestamp: time.Now(),
				Speed:     123.11,
				Latitude:  "-12.12",
				Longitude: "-12.12",
			},
			err: ErrGpsEventIdEmpty,
		},
		{
			name: "Empty device id",
			event: GpsEventInput{
				EventId:   "10ba038e-48da-487b-96e8-8d32223847f4",
				DeviceId:  "",
				Timestamp: time.Now(),
				Speed:     123.11,
				Latitude:  "-12.12",
				Longitude: "-12.12",
			},
			err: ErrGpsEventDeviceIdEmpty,
		},
		{
			name: "Invalid timestamp",
			event: GpsEventInput{
				EventId:   "10ba038e-48da-487b-96e8-8d32223847f4",
				DeviceId:  "10ba038e-48da-487b-96e8-8d32223847f4",
				Timestamp: time.Time{},
				Speed:     123.11,
				Latitude:  "-12.12",
				Longitude: "-12.12",
			},
			err: ErrGpsEventInvalidTimestamp,
		},
		{
			name: "Negative speed",
			event: GpsEventInput{
				EventId:   "10ba038e-48da-487b-96e8-8d32223847f4",
				DeviceId:  "10ba038e-48da-487b-96e8-8d32223847f4",
				Timestamp: time.Now(),
				Speed:     -1,
				Latitude:  "-12.12",
				Longitude: "-12.12",
			},
			err: ErrGpsEventNegativeSpeed,
		},
		{
			name: "Invalid latitude value",
			event: GpsEventInput{
				EventId:   "10ba038e-48da-487b-96e8-8d32223847f4",
				DeviceId:  "10ba038e-48da-487b-96e8-8d32223847f4",
				Timestamp: time.Now(),
				Speed:     10,
				Latitude:  "middle of the ocean",
				Longitude: "-12.12",
			},
			err: ErrGpsEventInvalidLatitude,
		},
		{
			name: "Invalid latitude - value is greater than 90 degrees",
			event: GpsEventInput{
				EventId:   "10ba038e-48da-487b-96e8-8d32223847f4",
				DeviceId:  "10ba038e-48da-487b-96e8-8d32223847f4",
				Timestamp: time.Now(),
				Speed:     10,
				Latitude:  "-91.12",
				Longitude: "-12.12",
			},
			err: ErrGpsEventInvalidLatitude,
		},
		{
			name: "Invalid longitude value",
			event: GpsEventInput{
				EventId:   "10ba038e-48da-487b-96e8-8d32223847f4",
				DeviceId:  "10ba038e-48da-487b-96e8-8d32223847f4",
				Timestamp: time.Now(),
				Speed:     10,
				Latitude:  "-12.12",
				Longitude: "middle of the ocean",
			},
			err: ErrGpsEventInvalidLongitude,
		},
		{
			name: "Invalid longitude - value greater than 180 degree",
			event: GpsEventInput{
				EventId:   "10ba038e-48da-487b-96e8-8d32223847f4",
				DeviceId:  "10ba038e-48da-487b-96e8-8d32223847f4",
				Timestamp: time.Now(),
				Speed:     10,
				Latitude:  "-12.12",
				Longitude: "181.00",
			},
			err: ErrGpsEventInvalidLongitude,
		},
		{
			name: "Valid gps event",
			event: GpsEventInput{
				EventId:   "10ba038e-48da-487b-96e8-8d32223847f4",
				DeviceId:  "10ba038e-48da-487b-96e8-8d32223847f4",
				Timestamp: time.Now(),
				Speed:     10,
				Latitude:  "-12.12",
				Longitude: "180.00",
			},
			err: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Service{repo: &mockRepo{err: nil}}
			err := s.CreateGpsEvent(t.Context(), tt.event)

			if errors.Is(err, tt.err) == false {
				t.Errorf("got %#v want %#v", err, tt.err)
			}
		})
	}
}

func TestCreateGpsEventDatabaseErrors(t *testing.T) {

	tests := []struct {
		name        string
		mockErr     error
		expectedErr error
	}{
		{
			name:        "Device not found",
			mockErr:     ErrDeviceIdNotFound,
			expectedErr: ErrGpsEventDeviceIdNotFound,
		},
		{
			name:        "Device not found",
			mockErr:     ErrDuplicateEntry,
			expectedErr: ErrGpsEventIdAlreadyExist,
		},
	}

	event := GpsEventInput{
		EventId:   "10ba038e-48da-487b-96e8-8d32223847f4",
		DeviceId:  "10ba038e-48da-487b-96e8-8d32223847f4",
		Timestamp: time.Now(),
		Speed:     10,
		Latitude:  "-12.12",
		Longitude: "180.00",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Service{repo: &mockRepo{err: tt.mockErr}}

			err := s.CreateGpsEvent(t.Context(), event)

			if errors.Is(err, tt.expectedErr) == false {
				t.Errorf("got %#v want %#v", err, tt.expectedErr)
			}
		})
	}
}
