package config

import "time"

type Config struct {
	Panel PanelConfig `koanf:"panel"`
}

type PanelConfig struct {
	HTTP HTTPConfig `koanf:"http"`

	GRPC GRPCConfig `koanf:"grpc"`

	JWT         JWTConfig         `koanf:"jwt"`
	ServiceAuth ServiceAuthConfig `koanf:"service_auth"`
}

type HTTPConfig struct {
	Port int `koanf:"port"`
}

type GRPCConfig struct {
	UserService     ServiceConfig `koanf:"user_service"`
	BusinessService ServiceConfig `koanf:"business_service"`
}

type ServiceConfig struct {
	Address string `koanf:"address"`
}

type JWTConfig struct {
	Secret     string        `koanf:"secret"`
	AccessTTL  time.Duration `koanf:"access_ttl"`
	RefreshTTL time.Duration `koanf:"refresh_ttl"`
}

type ServiceAuthConfig struct {
	APIKey string `koanf:"api_key"`
}
