package telemetry

import (
	"encoding/json"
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

		switch err {
		case ErrGpsEventIdEmpty:
			statusCode = http.StatusBadRequest
			errMessage = "Event id is empty"
		case ErrGpsEventDeviceIdEmpty:
			statusCode = http.StatusBadRequest
			errMessage = "Device id is empty"
		case ErrGpsEventInvalidTimestamp:
			statusCode = http.StatusBadRequest
			errMessage = "Invalid timestamp"
		case ErrGpsEventNegativeSpeed:
			statusCode = http.StatusBadRequest
			errMessage = "Speed value is negative"
		case ErrGpsEventInvalidLatitude:
			statusCode = http.StatusBadRequest
			errMessage = "Invalid latitude"
		case ErrGpsEventInvalidLongitude:
			statusCode = http.StatusBadRequest
			errMessage = "Invalid longitude"
		case ErrGpsEventDeviceIdNotFound:
			statusCode = http.StatusNotFound
			errMessage = "Device id not found"
		case ErrGpsEventIdAlreadyExist:
			statusCode = http.StatusConflict
			errMessage = "Event id already exist"
		default:
			statusCode = http.StatusInternalServerError
		}

		http.Error(w, errMessage, statusCode)
		return
	}

}
