package config

import "os"

type Configuration struct {
	DatabaseURL string
	Port        string
	ApiToken    string
}

func Load() Configuration {
	return Configuration{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        os.Getenv("PORT"),
		ApiToken:    os.Getenv("API_TOKEN"),
	}
}
