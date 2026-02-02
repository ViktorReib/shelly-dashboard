package main

import (
	"log"
	"shelly-dashboard-backend/internal/core"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	
	// Create the app instance listening on port 8080
	app := core.NewApp(8080)

	// Run the application
	if err := app.Run(); err != nil {
		log.Fatalf("Application failed: %v", err)
	}
}
