package container

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"github.com/jmoiron/sqlx"

	"payment_gateway/internal/configuration"
	customerService "payment_gateway/internal/domain/customers/service"
	paymentService "payment_gateway/internal/domain/payments/service"
	planService "payment_gateway/internal/domain/plans/service"
	subscriptionService "payment_gateway/internal/domain/subscriptions/service"
	"payment_gateway/internal/events"
	"payment_gateway/internal/infrastructure/cache"
	configLoader "payment_gateway/internal/infrastructure/config"
	"payment_gateway/internal/infrastructure/database"
	"payment_gateway/internal/providers"
	"payment_gateway/internal/providers/abacatepay"
	"payment_gateway/internal/services"
	"payment_gateway/internal/webhooks"
)

type Container struct {
	Config *configuration.Config
	DB     *sqlx.DB
	Redis  *cache.RedisCache

	ProviderFactory  providers.ProviderFactory
	ProviderSelector providers.ProviderSelector

	PaymentService      paymentService.PaymentService
	CustomerService     customerService.CustomerService
	SubscriptionService subscriptionService.SubscriptionService
	PlanService         planService.PlanService

	EventPublisher   events.EventPublisher
	WebhookProcessor webhooks.WebhookProcessor

	Services *services.Services
}

func NewWithConfiguration(cfg *configuration.Config) *Container {
	db, err := database.NewPostgresConnection(
		cfg.Database.URI,
		cfg.Database.PoolSize,
		database.Migrations,
	)
	if err != nil {
		log.Fatalf("Could not connect to PostgreSQL: %v", err)
	}

	redis := cache.NewRedisCache(
		cfg.Redis.Address,
		cfg.Redis.Username,
		cfg.Redis.Password,
		cfg.Redis.Database,
	)
	redis.ConfigureEvictionPolicy(context.Background())

	providerFactory := providers.NewProviderFactory()

	abacateProvider := abacatepay.NewAbacatePayProvider()
	if err := providerFactory.Register(abacateProvider); err != nil {
		log.Printf("Warning: Could not register Abacate Pay provider: %v", err)
	}

	providerSelector := providers.NewDefaultProviderSelector(providerFactory)

	svc := services.New(services.Config{
		Health:        cfg.Health(),
		RedisAddress:  cfg.Redis.Address,
		RedisPassword: cfg.Redis.Password,
		RedisDatabase: cfg.Redis.Database,
		MaxLength:     cfg.Redis.DefaultMaxLength,
	})

	c := &Container{
		Config:           cfg,
		DB:               db,
		Redis:            redis,
		ProviderFactory:  providerFactory,
		ProviderSelector: providerSelector,
		Services:         svc,
	}

	return c
}

func (c *Container) StartServices(ctx context.Context) {
	c.Services.Scheduler.Start()
	if err := c.Services.SubscriberManager.StartAll(ctx); err != nil {
		log.Printf("Error starting subscribers: %v", err)
	}

	log.Println("All background services started")
}

func (c *Container) StopServices() {
	c.Services.Scheduler.Stop()
	if err := c.Services.SubscriberManager.StopAll(); err != nil {
		log.Printf("Error stopping subscribers: %v", err)
	}
	log.Println("All background services stopped")
}

func (c *Container) Close() error {
	if c.DB != nil {
		if err := c.DB.Close(); err != nil {
			return err
		}
	}
	if c.Redis != nil {
		if err := c.Redis.Close(); err != nil {
			return err
		}
	}
	return nil
}

func Load(environment string) *configuration.Config {
	svc, err := configuration.New(configLoader.NewEnvironmentLoader(Path()), environment)
	if err != nil {
		log.Fatalf("Failed to initialize configuration: %v", err)
	}
	return svc.Get()
}

func Path() string {
	if configPath := os.Getenv("CONFIG_PATH"); configPath != "" {
		return configPath
	}

	execPath, err := os.Executable()
	if err == nil {
		execDir := filepath.Dir(execPath)
		configDir := filepath.Join(execDir, "config")
		if _, err := os.Stat(configDir); err == nil {
			return configDir
		}
	}

	return "config"
}

func GetTestConfigs() {
	if os.Getenv("CONFIG_PATH") == "" {
		os.Setenv("CONFIG_PATH", "../../config")
	}
}
