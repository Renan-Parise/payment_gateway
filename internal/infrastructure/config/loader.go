package loader

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"payment_gateway/internal/configuration"
)

type EnvLoader struct {
	configPath string
}

func NewEnvironmentLoader(configPath string) configuration.Configuration {
	return &EnvLoader{
		configPath: configPath,
	}
}

func (l *EnvLoader) Load(environment string) (*configuration.Config, error) {
	filename := fmt.Sprintf("settings.%s.env", environment)
	filePath := filepath.Join(l.configPath, filename)

	if err := l.loadEnvFile(filePath); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to load configuration file %s: %w", filePath, err)
		}
	}

	configuration := l.buildConfig()
	return configuration, nil
}

func (l *EnvLoader) loadEnvFile(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		if os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}

	return scanner.Err()
}

func (l *EnvLoader) buildConfig() *configuration.Config {
	return &configuration.Config{
		App: configuration.App{
			Name:        getEnv("APP_NAME"),
			Environment: getEnv("ENVIRONMENT"),
			Debug:       getEnvBool("APP_DEBUG"),
		},
		Server: configuration.Server{
			Host:         getEnv("SERVER_HOST"),
			Port:         getEnv("SERVER_PORT"),
			ReadTimeout:  getEnvInt("SERVER_READ_TIMEOUT"),
			WriteTimeout: getEnvInt("SERVER_WRITE_TIMEOUT"),
		},
		Database: configuration.Database{
			URI:      getEnv("DB_URI"),
			PoolSize: getEnvInt("DB_POOL_SIZE"),
		},
		Redis: configuration.Redis{
			Address:          getEnv("REDIS_ADDRESS"),
			Username:         getEnv("REDIS_USERNAME"),
			Password:         getEnv("REDIS_PASSWORD"),
			Database:         getEnvInt("REDIS_DATABASE"),
			DefaultMaxLength: getEnvInt64("REDIS_DEFAULT_MAX_LENGTH"),
		},
		JWT: configuration.JWT{
			Secret:   getEnv("JWT_SECRET_KEY"),
			Issuer:   getEnv("JWT_ISSUER"),
			Duration: getEnvInt("JWT_TOKEN_DURATION_HOURS"),
		},
	}
}

func getEnv(key string) string {
	return os.Getenv(key)
}

func getEnvBool(key string) bool {
	value := os.Getenv(key)
	if value == "" {
		return false
	}
	result, _ := strconv.ParseBool(value)
	return result
}

func getEnvInt(key string) int {
	value := os.Getenv(key)
	if value == "" {
		return 0
	}
	result, _ := strconv.Atoi(value)
	return result
}

func getEnvInt64(key string) int64 {
	value := os.Getenv(key)
	if value == "" {
		return 0
	}
	result, _ := strconv.ParseInt(value, 10, 64)
	return result
}
