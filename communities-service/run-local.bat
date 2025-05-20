@echo off
set LOG_LEVEL=debug
set ENV=development
set DATABASE_URL=postgres://postgres:torpastop2020@localhost:5432/communities?sslmode=disable
set PORT=5003
go run ./cmd