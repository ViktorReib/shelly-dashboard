package repository

import (
	"fmt"
	"shelly-dashboard-backend/internal/models"
	"sync"
)

// InMemoryDeviceRepository is a thread-safe in-memory implementation of DeviceRepository
type InMemoryDeviceRepository struct {
	mu      sync.RWMutex
	devices map[string]models.Device
}

// NewInMemoryDeviceRepository creates a new instance
func NewInMemoryDeviceRepository() *InMemoryDeviceRepository {
	return &InMemoryDeviceRepository{
		devices: make(map[string]models.Device),
	}
}

// SaveOrUpdate adds or updates a device in the store
func (r *InMemoryDeviceRepository) SaveOrUpdate(device models.Device) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.devices[device.ID] = device
	return nil
}

// GetAll returns all devices in the store
func (r *InMemoryDeviceRepository) GetAll() ([]models.Device, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	devices := make([]models.Device, 0, len(r.devices))
	for _, d := range r.devices {
		devices = append(devices, d)
	}
	return devices, nil
}

// GetByID returns a device by its ID
func (r *InMemoryDeviceRepository) GetByID(id string) (*models.Device, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	device, exists := r.devices[id]
	if !exists {
		return nil, fmt.Errorf("device with id %s not found", id)
	}
	return &device, nil
}
