package config

import (
	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type (
	Config struct {
		Port string `env:"PORT,required"`
		DB   DB
	}

	DB struct {
		Host string `env:"DB_HOST,required"`
		User string `env:"DB_USER,required"`
		Pass string `env:"DB_PASS,required"`
		Name string `env:"DB_NAME,required"`
		Port string `env:"DB_PORT,required"`
	}
)

func New() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
