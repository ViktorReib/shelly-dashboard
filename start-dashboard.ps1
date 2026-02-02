# Scripts/start-dashboard.ps1

Write-Host "Starting Shelly Dashboard..." -ForegroundColor Cyan

# Ensure PATHs are set correctly
$env:PATH = "$env:PATH;C:\go\bin;C:\Program Files\nodejs"

$scriptPath = $PSScriptRoot
$backendPath = Join-Path $scriptPath "backend"
$frontendPath = Join-Path $scriptPath "frontend"

# 1. Start Backend in a new window
Write-Host "Launching Backend..." -ForegroundColor Green
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$backendPath'; Write-Host 'Starting Go Backend...'; go run ./cmd/server"

# 2. Start Frontend in a new window
Write-Host "Launching Frontend..." -ForegroundColor Green
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$frontendPath'; Write-Host 'Starting Frontend Dev Server...'; npm run dev"

Write-Host "Done! Application is starting up." -ForegroundColor Cyan
Write-Host "Backend API: http://localhost:8080"
Write-Host "Frontend UI: http://localhost:5173"
