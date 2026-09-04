package config

import (
	"simora/internal/business/adapter/psql"
)

type Config struct {
	Business BusinessConfig `koanf:"business"`
}

type BusinessConfig struct {
	DB          DBConfig          `koanf:"db"`
	ServiceAuth ServiceAuthConfig `koanf:"service_auth"`
}

type DBConfig struct {
	PostgreSQL psql.Config `koanf:"postgresql"`
}

type ServiceAuthConfig struct {
	APIKeys map[string]string `koanf:"api_keys"`
}
