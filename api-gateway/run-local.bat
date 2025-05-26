@echo off
set LOG_LEVEL=debug
set ENV=development
set JWT_SECRET=49a6bf59df9d012bfd4bb6bee9c00c58eecd1d022e37db2af8a5ed9005412ac0
set SPAYM_DETECTION_URL=http://localhost:5000
set PORT=8080
set CORS_ALLOWED_ORIGINS=*
set USERS_SERVICE_ADDR=localhost:5001
set THREADS_SERVICE_ADDR=localhost:5002
set COMMUNITIES_SERVICE_ADDR=localhost:5003
set SUPABASE_URL=https://hrcnljnosfpvcljzzvjv.supabase.co/storage/v1
set SUPABASE_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJzdXBhYmFzZSIsInJlZiI6ImhyY25sam5vc2ZwdmNsanp6dmp2Iiwicm9sZSI6ImFub24iLCJpYXQiOjE3NDU4MTk3MDEsImV4cCI6MjA2MTM5NTcwMX0.r5CFPuXPyitNCpFYtXoBNdcXBPAefcE07EugHpQuDnU
set GOOGLE_CLIENT_ID=***REMOVED***
set GOOGLE_CLIENT_SECRET=[REDACTED_CLIENT_SECRET]
set GOOGLE_REDIRECT_URL=http://localhost:8080/api/google/callback
set FRONTEND_URL=http://localhost:5173
set CAPTCHA_SECRET_KEY=6LeSlS4rAAAAANOPyK_gbm4wDnPjAtID688iIxxM
go run ./cmd