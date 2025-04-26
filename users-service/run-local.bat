@echo off
set DATABASE_URL=postgres://postgres:torpastop2020@localhost:5432/users?sslmode=disable
set SPAYM_DETECTION_URL=http://localhost:5000
set PORT=5001
go run ./cmd