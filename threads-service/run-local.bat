@echo off
set LOG_LEVEL=debug
set ENV=development
set DATABASE_URL=postgres://postgres:torpastop2020@localhost:5432/aycom-db?sslmode=disable
set PORT=5002
go run ./cmd