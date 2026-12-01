package config

import (
	"flag"
	"github.com/caarlos0/env/v6"
	"log"
)

type Config struct {
	RunAddress  string `env:"SERVER_ADDRESS"`
	BaseAddress string `env:"BASE_URL"`
}



func Parse() Config {
	config := Config{}
	flag.StringVar(&config.RunAddress, "a", "localhost:8080", "address for run")
	flag.StringVar(&config.BaseAddress, "b", "http://localhost:8080", "base address")
	flag.Parse()

	err := env.Parse(&config)
	if err != nil {
		log.Fatal(err)
	}

	return config
}
