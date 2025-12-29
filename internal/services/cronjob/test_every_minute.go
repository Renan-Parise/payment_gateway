package cronjob

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"
)

type TestEveryMinuteJob struct {
	health string
	client *http.Client
}

func NewTestEveryMinuteJob(health string) *TestEveryMinuteJob {
	return &TestEveryMinuteJob{
		health: health,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (j *TestEveryMinuteJob) Name() string {
	return "test_every_minute"
}

func (j *TestEveryMinuteJob) Run(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, j.health, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := j.client.Do(req)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check returned status %d", resp.StatusCode)
	}

	log.Printf("[%s] Health check successful: %s", j.Name(), j.health)
	return nil
}
