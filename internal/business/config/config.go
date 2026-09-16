package config

import (
	"time"

	"simora/internal/business/adapter/psql"
)

type Config struct {
	Business BusinessConfig `koanf:"business"`
}

type BusinessConfig struct {
	DB          DBConfig          `koanf:"db"`
	ServiceAuth ServiceAuthConfig `koanf:"service_auth"`
	NATS        NATSConfig        `koanf:"nats"`
}

type DBConfig struct {
	PostgreSQL psql.Config `koanf:"postgresql"`
}

type ServiceAuthConfig struct {
	APIKeys map[string]string `koanf:"api_keys"`
}

type NATSConfig struct {
	URL            string        `koanf:"url"`
	Name           string        `koanf:"name"`
	ConnectTimeout time.Duration `koanf:"connect_timeout"`
}
