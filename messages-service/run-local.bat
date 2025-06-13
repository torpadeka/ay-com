@echo off
set LOG_LEVEL=debug
set ENV=development
set DATABASE_URL=postgres://postgres:torpastop2020@localhost:5432/messages?sslmode=disable
set PORT=5004
set WS_PORT=8081
go run ./cmd