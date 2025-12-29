package configuration

import (
	"fmt"
	"log"
)

type ConfigurationService interface {
	Get() *Config
	Validate() error
}

type configService struct {
	config *Config
}

type Configuration interface {
	Load(environment string) (*Config, error)
}

func New(repo Configuration, environment string) (ConfigurationService, error) {
	cfg, err := repo.Load(environment)
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	svc := &configService{
		config: cfg,
	}

	if err := svc.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	log.Printf("Configuration loaded successfully for environment: %s", environment)
	return svc, nil
}

func (s *configService) Get() *Config {
	return s.config
}

func (s *configService) Validate() error {
	var missing []string

	if s.config.App.Name == "" {
		missing = append(missing, "APP_NAME")
	}
	if s.config.App.Environment == "" {
		missing = append(missing, "ENVIRONMENT")
	}

	if s.config.Server.Port == "" {
		missing = append(missing, "SERVER_PORT")
	}
	if s.config.Server.ReadTimeout == 0 {
		missing = append(missing, "SERVER_READ_TIMEOUT")
	}
	if s.config.Server.WriteTimeout == 0 {
		missing = append(missing, "SERVER_WRITE_TIMEOUT")
	}

	if s.config.Database.URI == "" {
		missing = append(missing, "DB_URI")
	}
	if s.config.Database.PoolSize == 0 {
		missing = append(missing, "DB_POOL_SIZE")
	}

	if s.config.Redis.Address == "" {
		missing = append(missing, "REDIS_ADDRESS")
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required configuration: %v", missing)
	}

	return nil
}
