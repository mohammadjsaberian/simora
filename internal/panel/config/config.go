package config

import "time"

type Config struct {
	Panel PanelConfig `koanf:"panel"`
}

type PanelConfig struct {
	HTTP HTTPConfig `koanf:"http"`

	GRPC GRPCConfig `koanf:"grpc"`

	JWT JWTConfig `koanf:"jwt"`
}

type HTTPConfig struct {
	Port int `koanf:"port"`
}

type GRPCConfig struct {
	UserService UserServiceConfig `koanf:"user_service"`
}

type UserServiceConfig struct {
	Address string `koanf:"address"`
}

type JWTConfig struct {
	Secret     string        `koanf:"secret"`
	AccessTTL  time.Duration `koanf:"access_ttl"`
	RefreshTTL time.Duration `koanf:"refresh_ttl"`
}
