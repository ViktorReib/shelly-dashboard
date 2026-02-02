# Shelly Dashboard

A modern, local dashboard for visualizing and managing Shelly devices on your network.
Built with **Go** (Backend) and **React/Vite** (Frontend).

## Features

- **Auto-Discovery**: Automatically finds Shelly devices using mDNS.
- **Real-time Status**: Shows potential online/offline status (based on mDNS visibility).
- **Device Management**: Rename devices via the web interface.
- **Premium UI**: Dark mode, glassmorphism design.

## Prerequisites

- **Go** (for the backend)
- **Node.js** (for running/building the frontend)
- A local network with Shelly devices.

## Quick Start

### Windows

Double-click or run the included PowerShell script:

```powershell
.\start-dashboard.ps1
```

This will launch both the backend (API) and frontend (UI) in separate windows.

### Linux / macOS

Run the included bash script:

```bash
chmod +x start-dashboard.sh
./start-dashboard.sh
```

This will start both services. Press `Ctrl+C` to stop them.

### Manual Setup

#### Backend

```bash
cd backend
go run ./cmd/server
```
Runs on `http://localhost:8080`.

#### Frontend

```bash
cd frontend
npm install
npm run dev
```
Runs on `http://localhost:5173`.

## Architecture

- **Backend**: Go 1.23+, Clean Architecture, `zeroconf` for mDNS.
- **Frontend**: React 18, TypeScript, Vite, custom CSS.

## License

MIT
