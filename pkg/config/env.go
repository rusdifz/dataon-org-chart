package config

import "os"

func IsProduction() bool {
	return os.Getenv("APP_ENV") == "production"
}

func IsDevelopment() bool {
	env := os.Getenv("APP_ENV")
	return env == "" || env == "development"
}
