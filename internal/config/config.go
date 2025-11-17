package config

import "os"

type Configuration struct {
	DatabaseURL string
	Port        string
	ApiToken    string
}

func getPort() string {
	envPORT := os.Getenv("PORT")
	if envPORT == "" {
		return "8080"
	}

	return envPORT
}

func Load() Configuration {
	return Configuration{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        getPort(),
		ApiToken:    os.Getenv("API_TOKEN"),
	}
}
