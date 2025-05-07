@echo off
set LOG_LEVEL=debug
set ENV=development
set JWT_SECRET=49a6bf59df9d012bfd4bb6bee9c00c58eecd1d022e37db2af8a5ed9005412ac0
set DATABASE_URL=postgres://postgres:torpastop2020@localhost:5432/aycom-db?sslmode=disable
set PORT=5001
go run ./cmd