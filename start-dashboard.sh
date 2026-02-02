#!/bin/bash

echo "Starting Shelly Dashboard..."

# Ensure we are in the script directory
cd "$(dirname "$0")"

# 1. Start Backend in background
echo "Launching Backend..."
cd backend
go run ./cmd/server &
BACKEND_PID=$!
cd ..

# 2. Start Frontend
echo "Launching Frontend..."
cd frontend
# Check if node_modules exists, install if not
if [ ! -d "node_modules" ]; then
    echo "Installing frontend dependencies..."
    npm install
fi

echo "Frontend starting. Press Ctrl+C to stop everything."
npm run dev &
FRONTEND_PID=$!

# Cleanup function to kill background processes on exit
cleanup() {
    echo "Stopping Shelly Dashboard..."
    kill $BACKEND_PID
    kill $FRONTEND_PID
    exit
}

# Trap SIGINT (Ctrl+C)
trap cleanup SIGINT

# Wait for processes
wait $FRONTEND_PID
