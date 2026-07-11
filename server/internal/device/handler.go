package device

import (
	"encoding/json"
	"errors"
	"net/http"
)

type Handler struct {
	service *Service
}

type CreateDeviceRequest struct {
	Name       string `json:"name"`
	ExternalId string `json:"external_id"`
}

type CreateDeviceResponse struct {
	Id string `json:"id"`
}

type DeviceResponse struct {
	Id         string `json:"id"`
	Name       string `json:"name"`
	ExternalId string `json:"external_id"`
}

type DeviceListResponse struct {
	Devices []DeviceResponse `json:"devices"`
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func validName(name string) bool {
	if len(name) == 0 {
		return false
	}

	return true
}

func validExternalId(externalId string) bool {
	if len(externalId) == 0 {
		return false
	}

	return true
}

func (h *Handler) CreateDeviceHandler(w http.ResponseWriter, r *http.Request) {
	// validate request
	var request CreateDeviceRequest
	err := json.NewDecoder(r.Body).Decode(&request)

	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if !validName(request.Name) {
		http.Error(w, "Invalid request payload - name", http.StatusBadRequest)
		return
	}

	if !validExternalId(request.ExternalId) {
		http.Error(w, "Invalid request payload - external Id", http.StatusBadRequest)
		return
	}

	newDevice, err := h.service.CreateDevice(r.Context(), CreateDeviceInput{Name: request.Name, ExternalId: request.ExternalId})
	if err != nil {
		if errors.Is(err, ErrDeviceExternalIdAlreadyExists) {
			http.Error(w, "Device external ID already exist", http.StatusConflict)
			return
		}

		http.Error(w, "Failed to create device", http.StatusInternalServerError)
		return
	}

	var response CreateDeviceResponse
	response.Id = newDevice.Id

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) ListDevicesHandler(w http.ResponseWriter, r *http.Request) {
	devices, err := h.service.ListDevices(r.Context())
	if err != nil {
		http.Error(w, "Failed to list devices", http.StatusInternalServerError)
		return
	}

	var response = DeviceListResponse{}
	if len(devices) > 0 {
		for _, value := range devices {
			response.Devices = append(response.Devices, DeviceResponse{Id: value.Id, Name: value.Name, ExternalId: value.ExternalId})
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) GetDeviceHandler(w http.ResponseWriter, r *http.Request) {
	deviceId := r.PathValue("id")

	device, err := h.service.GetDevice(r.Context(), deviceId)

	if err != nil {
		if errors.Is(err, ErrDeviceNoRow) {
			http.Error(w, "Device not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Failed to get device", http.StatusInternalServerError)
		return
	}

	var response = DeviceResponse{Id: device.Id, Name: device.Name, ExternalId: device.ExternalId}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
