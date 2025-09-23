@echo off
set APP_ENV=dev
set HTTP_PORT=localhost:3000
set DSN=host=localhost user=postgres password=Chathura@123 dbname=unistay_db port=5432 sslmode=disable
set APP_SECRET=unistay-go-app-secret
npx nodemon --watch "./**/*" --signal SIGTERM --exec "go run main.go"
