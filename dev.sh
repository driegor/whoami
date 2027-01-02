#!/usr/bin/env bash
set -e

trap 'kill 0' EXIT

echo "Starting WhoAmI development servers..."
echo ""

# Backend (Go)
(
  cd backend
  echo "[backend] starting on :8080"
  go run main.go
) &

# Frontend (Vite)
(
  cd frontend
  echo "[frontend] starting on :5173"
  npx vite --port 5173
) &

echo ""
echo "  Backend:  http://localhost:8080/health"
echo "  Frontend: http://localhost:5173"
echo "  Demo:     open demo/index.html via demo/serve.sh"
echo ""
echo "Press Ctrl+C to stop all servers."

wait
