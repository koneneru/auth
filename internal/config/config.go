package config

import (
	"log"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	ServiceName string `env:"SERVICE_NAME" json:"sesrvice_name" required:"true" default:"auth-service"`
	AppEnv      string `env:"APP_ENV" json:"app_env" required:"true" default:"development"`
	Host        string `env:"HTTP_HOST" json:"http_host" required:"true" default:"localhost"`
	Port        int    `env:"HTTP_PORT" json:"http_port" required:"true" default:"9001"`
	LogLevel    string `env:"LOG_LEVEL" json:"log_level" required:"true" default:"info"`
	DbDsn       string `env:"DB_DSN" json:"db_dsn" required:"true"`

	JwtSecret             string `env:"JWT_SECRET" json:"jwn_secret" required:"true"`
	AccessTokenTTLMinutes int    `env:"ACCESS_TOKEN_TTL_MINUTES" json:"access_token_ttl_minutes" required:"true" default:"60"`
	RefreshTokenTTLDays   int    `env:"REFRESH_TOKEN_TTL_DAYS" json:"refresh_token_ttl_days" required:"true" default:"30"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	cfg := &Config{}
	err := env.Parse(cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}
