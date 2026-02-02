package api

import (
	"encoding/json"
	"net/http"
	"shelly-dashboard-backend/internal/models"
)

// Handler holds dependencies for API endpoints
type Handler struct {
	repo models.DeviceRepository
}

// NewHandler creates a new API Handler
func NewHandler(repo models.DeviceRepository) *Handler {
	return &Handler{
		repo: repo,
	}
}

// RegisterRoutes registers the API routes on the provided mux/servemux
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/devices", h.GetDevices)
	mux.HandleFunc("/api/devices/", h.HandleSingleDevice)
}

// HandleSingleDevice dispatches requests for specific devices (GET, PUT)
func (h *Handler) HandleSingleDevice(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/api/devices/"):]
	if id == "" {
		http.Error(w, "Invalid device ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		h.UpdateDevice(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// UpdateDevice handles PUT /api/devices/{id}
func (h *Handler) UpdateDevice(w http.ResponseWriter, r *http.Request, id string) {
	var updatedDevice models.Device
	if err := json.NewDecoder(r.Body).Decode(&updatedDevice); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Ensure ID matches
	updatedDevice.ID = id

	// In a real app, we might want to check if it exists first or merge fields.
	// For simplicity, we trust the client sends the full object or we just overwrite.
	// BETTER: Fetch existing, update fields, save.
	existing, err := h.repo.GetByID(id)
	if err == nil && existing != nil {
		existing.Name = updatedDevice.Name
		// Keep other fields like IP/Status from the existing record if not provided?
		// For now let's assume the frontend sends the relevant name.
		if err := h.repo.SaveOrUpdate(*existing); err != nil {
			http.Error(w, "Failed to update device", http.StatusInternalServerError)
			return
		}
	} else {
		// If not found, maybe we shouldn't create it blindly via API?
		// But let's allow it for flexibility or return 404.
		http.Error(w, "Device not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(existing)
}

// GetDevices handles GET /api/devices
func (h *Handler) GetDevices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	devices, err := h.repo.GetAll()
	if err != nil {
		http.Error(w, "Failed to retrieve devices", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(devices)
}

// CORSMiddleware enables CORS for the frontend dev server
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow requests from localhost:5173 (Vite default) and others
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
