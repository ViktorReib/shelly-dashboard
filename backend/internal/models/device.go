package models

import "time"

// Device represents a Shelly device discovered on the network
type Device struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	IP        string    `json:"ip"`
	Model     string    `json:"model"`
	LastSeen  time.Time `json:"last_seen"`
	IsOnline  bool      `json:"is_online"`
	Status    string    `json:"status"` // e.g., "on", "off", "unavailable"
}

// DeviceRepository defines the interface for storing and retrieving devices
type DeviceRepository interface {
	SaveOrUpdate(device Device) error
	GetAll() ([]Device, error)
	GetByID(id string) (*Device, error)
}
