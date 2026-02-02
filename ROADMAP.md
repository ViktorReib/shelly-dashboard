# Shelly Dashboard Roadmap

This document outlines potential features and technical improvements for the future development of the Shelly Dashboard.

## 🚀 Future Features

### 1. Device Control (Interactive)
- **Goal**: Allow users to toggle relays (Lights On/Off) directly from the dashboard.
- **Implementation**:
    - Backend: Proxy HTTP requests to the Shelly device's local API (e.g., `http://192.168.1.50/relay/0?turn=on`).
    - Frontend: Connect the "Power" button on `DeviceCard` to this new API endpoint.

### 2. Data Persistence
- **Goal**: Remember device names and settings even after a server restart.
- **Implementation**:
    - Replace `InMemoryDeviceRepository` with **SQLite** or a JSON file store.
    - Store custom names, room assignments, and potential history.

### 3. Energy Monitoring & Analytics
- **Goal**: Visualize power consumption over time.
- **Implementation**:
    - Poll devices for `power` (Watts) stats.
    - Store time-series data (SQLite or InfluxDB).
    - Frontend: Add charts (Recharts/Chart.js) to show usage trends.

### 4. Logic & Automation (Groups/Rooms)
- **Feature**: Group devices into "Living Room", "Kitchen", etc.
- **Feature**: "Master Switch" to turn off an entire group.
- **Feature**: Simple schedules (e.g., "Turn on Garden lights at sunset").

### 5. MQTT Support
- **Goal**: Faster, real-time updates without polling.
- **Implementation**:
    - Run an embedded MQTT broker or connect to an existing one (Mosquitto).
    - Listen for status updates pushed by Shelly devices.

## 🛠 Technical Improvements

### 1. Robust Discovery
- **Issue**: mDNS can be flaky on some networks.
- **Fix**: Add ability to manually add devices by IP address in the "Manage" view.

### 2. Security
- **Feature**: Basic Authentication (Login screen) for the dashboard.
- **Feature**: Support for Shelly devices that have passwords enabled.

### 3. Docker Support
- **Goal**: Easy deployment on NAS/Raspberry Pi.
- **Action**: Create a `Dockerfile` and `docker-compose.yml` that builds the Go backend and serves the React frontend static files.

### 4. Mobile App Experience
- **Action**: Add PWA (Progressive Web App) manifest so users can install it on their phones as an "app".
