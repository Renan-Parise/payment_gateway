package services

import (
	"time"

	"payment_gateway/internal/services/cronjob"
	"payment_gateway/internal/services/pubsub"
	"payment_gateway/internal/services/subscribers"
)

type Config struct {
	Health        string
	RedisAddress  string
	RedisPassword string
	RedisDatabase int
	ConsumerGroup string
	ConsumerName  string
	MaxLength     int64
}

type Services struct {
	Scheduler         *cronjob.Scheduler
	SubscriberManager *subscribers.Manager
	PubSub            pubsub.PubSub
}

func New(config Config) *Services {
	ps := pubsub.NewRedisPubSub(pubsub.Options{
		Addr:          config.RedisAddress,
		Password:      config.RedisPassword,
		DB:            config.RedisDatabase,
		ConsumerGroup: config.ConsumerGroup,
		ConsumerName:  config.ConsumerName,
		MaxLength:     config.MaxLength,
	})

	scheduler := cronjob.NewScheduler()
	scheduler.AddJob(cronjob.NewTestEveryMinuteJob(config.Health), 1*time.Minute)

	manager := subscribers.NewManager()

	return &Services{
		Scheduler:         scheduler,
		SubscriberManager: manager,
		PubSub:            ps,
	}
}

func (s *Services) RegisterPaymentSubscriber(sub subscribers.Subscriber) {
	s.SubscriberManager.Register(sub)
}

func (s *Services) RegisterSubscriptionSubscriber(sub subscribers.Subscriber) {
	s.SubscriberManager.Register(sub)
}

func (s *Services) RegisterWebhookSubscriber(sub subscribers.Subscriber) {
	s.SubscriberManager.Register(sub)
}
