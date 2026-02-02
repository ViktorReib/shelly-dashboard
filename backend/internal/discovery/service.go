package discovery

import (
	"context"
	"log"
	"strings"
	"time"

	"shelly-dashboard-backend/internal/models"

	"github.com/grandcat/zeroconf"
)

// Service handles network discovery of Shelly devices
type Service struct {
	repo models.DeviceRepository
}

// NewService creates a new discovery service
func NewService(repo models.DeviceRepository) *Service {
	return &Service{
		repo: repo,
	}
}

// StartDiscovery starts the mDNS discovery loop
func (s *Service) StartDiscovery(ctx context.Context) {
	resolver, err := zeroconf.NewResolver(nil)
	if err != nil {
		log.Printf("Failed to initialize resolver: %v", err)
		return
	}

	entries := make(chan *zeroconf.ServiceEntry)
	go func() {
		results := <-entries
		if results == nil {
			return
		}
	}()

	// Continuously scan for services
	go s.scanLoop(ctx, resolver)
}

func (s *Service) scanLoop(ctx context.Context, resolver *zeroconf.Resolver) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Initial scan
	s.scan(ctx, resolver)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.scan(ctx, resolver)
		}
	}
}

func (s *Service) scan(ctx context.Context, resolver *zeroconf.Resolver) {
	// Create a short-lived context for this scan iteration
	scanCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	entries := make(chan *zeroconf.ServiceEntry)
	go func(results <-chan *zeroconf.ServiceEntry) {
		for entry := range results {
			// Log everything for debugging
			log.Printf("mDNS: Found service %s (%s) IP: %v", entry.Instance, entry.Service, entry.AddrIPv4)

			if s.isShellyDevice(entry) {
				s.registerDevice(entry)
			}
		}
	}(entries)

	// Browse for all HTTP services
	err := resolver.Browse(scanCtx, "_http._tcp", "local.", entries)
	if err != nil {
		log.Printf("Failed to browse: %v", err)
	}
	<-scanCtx.Done()
}

func (s *Service) isShellyDevice(entry *zeroconf.ServiceEntry) bool {
	// Simple heuristic: check if "shelly" is in the instance name or host name
	name := strings.ToLower(entry.Instance)
	host := strings.ToLower(entry.HostName)
	return strings.Contains(name, "shelly") || strings.Contains(host, "shelly")
}

func (s *Service) registerDevice(entry *zeroconf.ServiceEntry) {
	ip := ""
	if len(entry.AddrIPv4) > 0 {
		ip = entry.AddrIPv4[0].String()
	} else if len(entry.AddrIPv6) > 0 {
		ip = entry.AddrIPv6[0].String()
	}

	if ip == "" {
		return
	}

	device := models.Device{
		ID:       entry.Instance, // Use the instance name as ID for now
		Name:     entry.Instance,
		IP:       ip,
		Model:    "Shelly Device", // TODO: Try to parse model from TXT records
		LastSeen: time.Now(),
		IsOnline: true,
		Status:   "online",
	}

	log.Printf("Discovered Shelly: %s at %s", device.Name, device.IP)

	if err := s.repo.SaveOrUpdate(device); err != nil {
		log.Printf("Failed to save device: %v", err)
	}
}
