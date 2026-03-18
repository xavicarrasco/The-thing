package http

import (
	"encoding/json"
	"net/http"

	"telemetry-service/internal/core/services"
)

type TelemetryHandler struct {
	service *services.TelemetryService
}

func NewTelemetryHandler(service *services.TelemetryService) *TelemetryHandler {
	return &TelemetryHandler{service: service}
}

func (h *TelemetryHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/devices/{id}/temperatures", h.GetDeviceTemperatures)
	mux.HandleFunc("GET /api/devices/{id}", h.GetDevice)
}

func (h *TelemetryHandler) GetDeviceTemperatures(w http.ResponseWriter, r *http.Request) {
	deviceID := r.PathValue("id")
	if deviceID == "" {
		http.Error(w, `{"error": "missing device id"}`, http.StatusBadRequest)
		return
	}

	readings, err := h.service.GetDeviceTemperatures(r.Context(), deviceID)
	if err != nil {
		if err.Error() == "device not found" {
			http.Error(w, `{"error": "device not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error": "internal server error"}`, http.StatusInternalServerError)
		return
	}

	// In Go, if the slice is empty/nil and we encode it, it becomes `null` in JSON. Let's return `[]` instead.
	if readings == nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("[]"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(readings); err != nil {
		http.Error(w, `{"error": "failed to encode response"}`, http.StatusInternalServerError)
		return
	}
}

func (h *TelemetryHandler) GetDevice(w http.ResponseWriter, r *http.Request) {
	deviceID := r.PathValue("id")
	if deviceID == "" {
		http.Error(w, `{"error": "missing device id"}`, http.StatusBadRequest)
		return
	}

	device, err := h.service.GetDevice(r.Context(), deviceID)
	if err != nil {
		if err.Error() == "device not found" {
			http.Error(w, `{"error": "device not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error": "internal server error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(device); err != nil {
		http.Error(w, `{"error": "failed to encode response"}`, http.StatusInternalServerError)
		return
	}
}
