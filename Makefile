server:
	nodemon --watch './**/*' --signal SIGTERM --exec APP_ENV=dev 'go' run main.go