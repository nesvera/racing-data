package telemetry

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type CreateGpsEventRequest struct {
	EventId   string    `json:"event_id"`
	DeviceId  string    `json:"device_id"`
	Timestamp time.Time `json:"timestamp"`
	Speed     float32   `json:"speed"`
	Latitude  string    `json:"latitude"`
	Longitude string    `json:"longitude"`
}

func (h Handler) CreateGpsEventHandler(w http.ResponseWriter, r *http.Request) {
	var request CreateGpsEventRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&request)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err = h.service.CreateGpsEvent(
		r.Context(),
		GpsEventInput{
			EventId:   request.EventId,
			DeviceId:  request.DeviceId,
			Timestamp: request.Timestamp,
			Speed:     request.Speed,
			Latitude:  request.Latitude,
			Longitude: request.Longitude,
		})

	if err != nil {
		statusCode := http.StatusBadRequest
		errMessage := ""

		if errors.Is(err, ErrGpsEventIdEmpty) {
			statusCode = http.StatusBadRequest
			errMessage = "Event id is empty"
		} else if errors.Is(err, ErrGpsEventDeviceIdEmpty) {
			statusCode = http.StatusBadRequest
			errMessage = "Device id is empty"
		} else if errors.Is(err, ErrGpsEventInvalidTimestamp) {
			statusCode = http.StatusBadRequest
			errMessage = "Invalid timestamp"
		} else if errors.Is(err, ErrGpsEventNegativeSpeed) {
			statusCode = http.StatusBadRequest
			errMessage = "Speed value is negative"
		} else if errors.Is(err, ErrGpsEventInvalidLatitude) {
			statusCode = http.StatusBadRequest
			errMessage = "Invalid latitude"
		} else if errors.Is(err, ErrGpsEventInvalidLongitude) {
			statusCode = http.StatusBadRequest
			errMessage = "Invalid longitude"
		} else if errors.Is(err, ErrGpsEventDeviceIdNotFound) {
			statusCode = http.StatusNotFound
			errMessage = "Device id not found"
		} else if errors.Is(err, ErrGpsEventIdAlreadyExist) {
			statusCode = http.StatusConflict
			errMessage = "Event id already exist"
		} else {
			statusCode = http.StatusInternalServerError
		}

		http.Error(w, errMessage, statusCode)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
