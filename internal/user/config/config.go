package config

import (
	"simora/internal/user/repository/psql"
	"time"
)

//import psql "simora/internal/user/repository/postgresql"

type Config struct {
	User       UserConfig `koanf:"user"`
	HttpServer HttpServer `koanf:"http_server"`
}
type JWTConfig struct {
	Secret     string        `koanf:"secret"`
	AccessTTL  time.Duration `koanf:"access_ttl"`
	RefreshTTL time.Duration `koanf:"refresh_ttl"`
}

type UserConfig struct {
	DB          DBConfig          `koanf:"db"`
	JWT         JWTConfig         `koanf:"jwt"`
	ServiceAuth ServiceAuthConfig `koanf:"service_auth"`
}
type HttpServer struct {
	Port int `koanf:"port"`
}
type DBConfig struct {
	PostgreSQL psql.Config `koanf:"postgresql"`
}

type ServiceAuthConfig struct {
	APIKeys map[string]string `koanf:"api_keys"`
}
