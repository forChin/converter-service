package config

import (
	"github.com/caarlos0/env/v11"
)

type Config struct {
	Host string `env:"HOST" envDefault:"0.0.0.0"`
	Port string `env:"PORT" envDefault:"8070"`

	KeycloakURL          string `env:"KEYCLOAK_URL,required"`
	KeycloakRealm        string `env:"KEYCLOAK_REALM,required"`
	KeycloakClientID     string `env:"KEYCLOAK_CLIENT_ID,required"`
	KeycloakClientSecret string `env:"KEYCLOAK_CLIENT_SECRET,required"`
}

func Load() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
