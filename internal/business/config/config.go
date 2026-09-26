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
	GRPCServer  GRPCServerConfig  `koanf:"grpc_server"`
	JWT         JWTConfig         `koanf:"jwt"`
	ServiceAuth ServiceAuthConfig `koanf:"service_auth"`
	NATS        NATSConfig        `koanf:"nats"`
}

type DBConfig struct {
	PostgreSQL psql.Config `koanf:"postgresql"`
}

type GRPCServerConfig struct {
	Port int `koanf:"port"`
}

type JWTConfig struct {
	Secret     string        `koanf:"secret"`
	AccessTTL  time.Duration `koanf:"access_ttl"`
	RefreshTTL time.Duration `koanf:"refresh_ttl"`
}

type ServiceAuthConfig struct {
	APIKeys map[string]string `koanf:"api_keys"`
}

type NATSConfig struct {
	URL            string        `koanf:"url"`
	Name           string        `koanf:"name"`
	ConnectTimeout time.Duration `koanf:"connect_timeout"`
}
