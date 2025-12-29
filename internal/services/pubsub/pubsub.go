package pubsub

import "context"

type Message struct {
	ID      string
	Stream  string
	Payload []byte
}

type Handler func(ctx context.Context, msg Message) error

type Publisher interface {
	Publish(ctx context.Context, stream string, payload []byte) error
}

type Subscriber interface {
	Subscribe(ctx context.Context, stream string, handler Handler) error
	Unsubscribe(ctx context.Context, stream string) error
	Close() error
}

type PubSub interface {
	Publisher
	Subscriber
}
