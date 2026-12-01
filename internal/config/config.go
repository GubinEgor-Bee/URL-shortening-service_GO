package config

import (
	"flag"
)

type Config struct {
	RunAddress  string
	BaseAddress string
}

func Parse() Config {
	config := Config{}
	flag.StringVar(&config.RunAddress, "a", "localhost:8080", "address for run")
	flag.StringVar(&config.BaseAddress, "b", "http://localhost:8080", "base address")
	flag.Parse()
	return config
}
