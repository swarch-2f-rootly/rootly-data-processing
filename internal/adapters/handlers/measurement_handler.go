package handlers

import (
	"encoding/json"
	"net/http"
	"rootly-data-management-backend/internal/core/domain"
	"rootly-data-management-backend/internal/core/ports"
)

// MeasurementRequest represents the incoming measurement data
type MeasurementRequest struct {
	IDController   string   `json:"id_controller"`
	SoilHumidity   *float64 `json:"soil_humidity,omitempty"`
	AirHumidity    *float64 `json:"air_humidity,omitempty"`
	Temperature    *float64 `json:"temperature,omitempty"`
	LightIntensity *float64 `json:"light_intensity,omitempty"`
}

// MeasurementResponse represents the response structure
type MeasurementResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// MeasurementHandler handles HTTP requests for measurements
type MeasurementHandler struct {
	measurementService ports.MeasurementService
	logger             ports.Logger
}

// NewMeasurementHandler creates a new measurement handler
func NewMeasurementHandler(measurementService ports.MeasurementService, logger ports.Logger) *MeasurementHandler {
	return &MeasurementHandler{
		measurementService: measurementService,
		logger:             logger,
	}
}

// IngestMeasurement handles POST /api/v1/measurements
func (h *MeasurementHandler) IngestMeasurement(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req MeasurementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("failed_to_parse_request_body error=%v", err)
		h.writeError(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	// Validate required fields
	if req.IDController == "" {
		h.writeError(w, http.StatusBadRequest, "id_controller is required")
		return
	}

	// Create domain measurement
	measurement, err := domain.NewMeasurement(
		req.IDController,
		req.SoilHumidity,
		req.AirHumidity,
		req.Temperature,
		req.LightIntensity,
	)
	if err != nil {
		h.logger.Error("failed_to_create_measurement error=%v", err)
		h.writeError(w, http.StatusBadRequest, "Invalid measurement data")
		return
	}

	// Store the measurement
	err = h.measurementService.StoreMeasurement(r.Context(), measurement)
	if err != nil {
		h.logger.Error("failed_to_store_measurement error=%v", err)
		h.writeError(w, http.StatusInternalServerError, "Failed to store measurement")
		return
	}

	h.logger.Info("measurement_stored_successfully controller_id=%s", req.IDController)

	response := MeasurementResponse{
		Success: true,
		Message: "Measurement stored successfully",
	}

	h.writeJSON(w, http.StatusOK, response)
}

// writeJSON writes a JSON response
func (h *MeasurementHandler) writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("failed_to_encode_response error=%v", err)
	}
}

// writeError writes an error response
func (h *MeasurementHandler) writeError(w http.ResponseWriter, statusCode int, message string) {
	response := MeasurementResponse{
		Success: false,
		Message: message,
	}
	h.writeJSON(w, statusCode, response)
}
