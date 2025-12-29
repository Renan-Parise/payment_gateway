package subscribers

import (
	"context"
)

type Subscriber interface {
	Start(ctx context.Context) error
	Stop() error
	Name() string
}

type Manager struct {
	subscribers []Subscriber
}

func NewManager() *Manager {
	return &Manager{
		subscribers: make([]Subscriber, 0),
	}
}

func (m *Manager) Register(sub Subscriber) {
	m.subscribers = append(m.subscribers, sub)
}

func (m *Manager) StartAll(ctx context.Context) error {
	for _, sub := range m.subscribers {
		if err := sub.Start(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (m *Manager) StopAll() error {
	for _, sub := range m.subscribers {
		if err := sub.Stop(); err != nil {
			return err
		}
	}
	return nil
}
