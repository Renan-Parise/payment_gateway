package pubsub

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	defaultConsumerGroup = "default-group"
	defaultBlockTimeout  = 5 * time.Second
	payloadField         = "payload"
)

type Subscription struct {
	Stream   string
	Group    string
	Consumer string
	Handler  Handler
	Cancel   context.CancelFunc
	Done     chan struct{}
}

type Stream struct {
	Client        *redis.Client
	ConsumerGroup string
	ConsumerName  string
	MaxLength     int64
	Subscriptions map[string]*Subscription
	Mutex         sync.RWMutex
}

type Options struct {
	Addr          string
	Password      string
	DB            int
	ConsumerGroup string
	ConsumerName  string
	MaxLength     int64
}

func NewRedisPubSub(opts Options) PubSub {
	client := redis.NewClient(&redis.Options{
		Addr:     opts.Addr,
		Password: opts.Password,
		DB:       opts.DB,
	})

	return &Stream{
		Client:        client,
		ConsumerGroup: opts.ConsumerGroup,
		ConsumerName:  opts.ConsumerName,
		MaxLength:     opts.MaxLength,
		Subscriptions: make(map[string]*Subscription),
	}
}

func NewRedisPubSubFromClient(client *redis.Client, consumerGroup, consumerName string, maxLen int64) (PubSub, error) {
	if consumerGroup == "" || consumerName == "" || maxLen == 0 {
		return nil, errors.New("consumerGroup, consumerName and maxLen must be provided")
	}

	return &Stream{
		Client:        client,
		ConsumerGroup: consumerGroup,
		ConsumerName:  consumerName,
		MaxLength:     maxLen,
		Subscriptions: make(map[string]*Subscription),
	}, nil
}

func Name() string {
	return "consumer-" + time.Now().Format("20060102150405")
}

func (r *Stream) Publish(ctx context.Context, stream string, payload []byte) error {
	return r.Client.XAdd(ctx, &redis.XAddArgs{
		Stream: stream,
		MaxLen: r.MaxLength,
		Approx: true,
		Values: map[string]any{
			payloadField: payload,
		},
	}).Err()
}

func (r *Stream) Subscribe(ctx context.Context, stream string, handler Handler) error {
	r.Mutex.Lock()
	defer r.Mutex.Unlock()

	if _, exists := r.Subscriptions[stream]; exists {
		return nil
	}

	if err := r.Ensure(ctx, stream); err != nil {
		return err
	}

	subCtx, cancel := context.WithCancel(ctx)
	sub := &Subscription{
		Stream:   stream,
		Group:    r.ConsumerGroup,
		Consumer: r.ConsumerName,
		Handler:  handler,
		Cancel:   cancel,
		Done:     make(chan struct{}),
	}

	r.Subscriptions[stream] = sub

	go r.Consume(subCtx, sub)

	return nil
}

func (r *Stream) Ensure(ctx context.Context, stream string) error {
	err := r.Client.XGroupCreateMkStream(ctx, stream, r.ConsumerGroup, "0").Err()
	if err != nil && !isConsumerGroupExistsError(err) {
		return err
	}
	return nil
}

func isConsumerGroupExistsError(err error) bool {
	return err != nil && err.Error() == "BUSYGROUP Consumer Group name already exists"
}

func (r *Stream) Consume(ctx context.Context, sub *Subscription) {
	defer close(sub.Done)

	r.Process(ctx, sub)

	for {
		select {
		case <-ctx.Done():
			return
		default:
			r.Ingest(ctx, sub)
		}
	}
}

func (r *Stream) Process(ctx context.Context, sub *Subscription) {
	for {
		streams, err := r.Client.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    sub.Group,
			Consumer: sub.Consumer,
			Streams:  []string{sub.Stream, "0"},
			Count:    100,
		}).Result()

		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			continue
		}

		if len(streams) == 0 || len(streams[0].Messages) == 0 {
			return
		}

		for _, stream := range streams {
			for _, msg := range stream.Messages {
				r.handleMessage(ctx, sub, stream.Stream, msg)
			}
		}
	}
}

func (r *Stream) Ingest(ctx context.Context, sub *Subscription) {
	streams, err := r.Client.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    sub.Group,
		Consumer: sub.Consumer,
		Streams:  []string{sub.Stream, ">"},
		Count:    10,
		Block:    defaultBlockTimeout,
	}).Result()

	if err != nil {
		if errors.Is(err, redis.Nil) || errors.Is(err, context.Canceled) {
			return
		}
		return
	}

	for _, stream := range streams {
		for _, msg := range stream.Messages {
			r.handleMessage(ctx, sub, stream.Stream, msg)
		}
	}
}

func (r *Stream) handleMessage(ctx context.Context, sub *Subscription, streamName string, msg redis.XMessage) {
	payload, ok := msg.Values[payloadField]
	if !ok {
		r.Ack(ctx, sub, msg.ID)
		return
	}

	payloadBytes, ok := payload.(string)
	if !ok {
		r.Ack(ctx, sub, msg.ID)
		return
	}

	message := Message{
		ID:      msg.ID,
		Stream:  streamName,
		Payload: []byte(payloadBytes),
	}

	if err := sub.Handler(ctx, message); err != nil {
		return
	}

	r.Ack(ctx, sub, msg.ID)
}

func (r *Stream) Ack(ctx context.Context, sub *Subscription, messageID string) {
	r.Client.XAck(ctx, sub.Stream, sub.Group, messageID)
}

func (r *Stream) Unsubscribe(ctx context.Context, stream string) error {
	r.Mutex.Lock()
	defer r.Mutex.Unlock()

	sub, exists := r.Subscriptions[stream]
	if !exists {
		return nil
	}

	sub.Cancel()
	<-sub.Done

	delete(r.Subscriptions, stream)

	return nil
}

func (r *Stream) Close() error {
	r.Mutex.Lock()
	defer r.Mutex.Unlock()

	for stream, sub := range r.Subscriptions {
		sub.Cancel()
		<-sub.Done
		delete(r.Subscriptions, stream)
	}

	return r.Client.Close()
}
