package device

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Handler struct {
	service *Service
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

	fmt.Println("handler: ", request)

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

	newDevice := Device{Name: request.Name, ExternalId: request.ExternalId}

	newDevice, err = h.service.CreateDevice(r.Context(), newDevice)
	if err != nil {
		fmt.Println("Failed to create device. Error: ", err)
		http.Error(w, "Failed to create device", http.StatusInternalServerError)
		return
	}

	var response CreateDeviceResponse
	response.Id = newDevice.Id

	w.WriteHeader(http.StatusCreated)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
