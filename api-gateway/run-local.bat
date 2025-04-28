@echo off
set LOG_LEVEL=debug
set ENV=development
set JWT_SECRET=49a6bf59df9d012bfd4bb6bee9c00c58eecd1d022e37db2af8a5ed9005412ac0
set SPAYM_DETECTION_URL=http://localhost:5000
set PORT=8080
set CORS_ALLOWED_ORIGINS=*
set USERS_SERVICE_ADDR=localhost:5001
go run ./cmd