package config

import (
	"time"

	"simora/internal/user/repository/psql"
)

type Config struct {
	User UserConfig `koanf:"user"`
}

type UserConfig struct {
	DB          DBConfig          `koanf:"db"`
	HTTPServer  HTTPServerConfig  `koanf:"http_server"`
	JWT         JWTConfig         `koanf:"jwt"`
	ServiceAuth ServiceAuthConfig `koanf:"service_auth"`
	NATS        NATSConfig        `koanf:"nats"`
	Bootstrap   BootstrapConfig   `koanf:"business_bootstrap"`
}

type DBConfig struct {
	PostgreSQL psql.Config `koanf:"postgresql"`
}

type HTTPServerConfig struct {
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

type BootstrapConfig struct {
	Currency string `koanf:"currency"`
	Timezone string `koanf:"timezone"`
}
