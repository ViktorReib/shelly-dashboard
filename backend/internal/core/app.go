package core

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"shelly-dashboard-backend/internal/api"
	"shelly-dashboard-backend/internal/discovery"
	"shelly-dashboard-backend/internal/models"
	"shelly-dashboard-backend/internal/repository"
)

// App encapsulates the application dependencies and lifecycle
type App struct {
	Server    *http.Server
	Discovery *discovery.Service
	Repo      models.DeviceRepository
}

// NewApp creates and configures the application
func NewApp(port int) *App {
	// 1. Initialize Repository
	repo := repository.NewInMemoryDeviceRepository()

	// 2. Initialize Discovery Service
	discService := discovery.NewService(repo)

	// 3. Initialize API Handler
	handler := api.NewHandler(repo)

	// 4. Setup Router & Middleware
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	
	// Add CORS middleware
	corsHandler := api.CORSMiddleware(mux)

	// 5. Configure HTTP Server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      corsHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	return &App{
		Server:    server,
		Discovery: discService,
		Repo:      repo,
	}
}

// Run starts the discovery service and HTTP server
func (a *App) Run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start Discovery in background
	log.Println("Starting mDNS discovery...")
	a.Discovery.StartDiscovery(ctx)

	// Start HTTP Server
	log.Printf("Starting HTTP server on %s", a.Server.Addr)
	if err := a.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("http server error: %v", err)
	}

	return nil
}
