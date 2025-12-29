package resilience

import (
	"context"
	"errors"
	"time"
)

var (
	ErrCircuitOpen       = errors.New("circuit breaker is open")
	ErrMaxRetriesReached = errors.New("maximum retry attempts reached")
	ErrTimeout           = errors.New("operation timed out")
	ErrRateLimited       = errors.New("rate limit exceeded")
)

type RetryPolicy struct {
	MaxAttempts          int
	InitialDelay         time.Duration
	MaxDelay             time.Duration
	Multiplier           float64
	Jitter               float64
	RetryableErrors      []error
	RetryableStatusCodes []int
}

func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxAttempts:          3,
		InitialDelay:         100 * time.Millisecond,
		MaxDelay:             10 * time.Second,
		Multiplier:           2.0,
		Jitter:               0.1,
		RetryableStatusCodes: []int{408, 429, 500, 502, 503, 504},
	}
}

type Retryer interface {
	Execute(ctx context.Context, operation func(ctx context.Context) error) error
	ExecuteWithResult(ctx context.Context, operation func(ctx context.Context) (interface{}, error)) (interface{}, error)
}

type RetryResult struct {
	Attempts   int
	TotalTime  time.Duration
	LastError  error
	Successful bool
}

type CircuitState string

const (
	CircuitClosed   CircuitState = "closed"
	CircuitOpen     CircuitState = "open"
	CircuitHalfOpen CircuitState = "half_open"
)

type CircuitBreakerConfig struct {
	Name             string
	FailureThreshold int
	SuccessThreshold int
	Timeout          time.Duration
	OnStateChange    func(from, to CircuitState)
}

func DefaultCircuitBreakerConfig(name string) CircuitBreakerConfig {
	return CircuitBreakerConfig{
		Name:             name,
		FailureThreshold: 5,
		SuccessThreshold: 2,
		Timeout:          30 * time.Second,
	}
}

type CircuitBreaker interface {
	Execute(ctx context.Context, operation func(ctx context.Context) error) error
	State() CircuitState
	Metrics() CircuitBreakerMetrics
	Reset()
}

type CircuitBreakerMetrics struct {
	State                CircuitState
	Requests             int64
	Successes            int64
	Failures             int64
	ConsecutiveSuccesses int64
	ConsecutiveFailures  int64
	LastFailure          time.Time
	LastSuccess          time.Time
}

type RateLimiterConfig struct {
	Name              string
	RequestsPerSecond float64
	BurstSize         int
	WaitTimeout       time.Duration
}

func DefaultRateLimiterConfig(name string) RateLimiterConfig {
	return RateLimiterConfig{
		Name:              name,
		RequestsPerSecond: 100,
		BurstSize:         10,
		WaitTimeout:       5 * time.Second,
	}
}

type RateLimiter interface {
	Allow() bool
	Wait(ctx context.Context) error
	AllowN(n int) bool
	Metrics() RateLimiterMetrics
}

type RateLimiterMetrics struct {
	Allowed  int64
	Denied   int64
	Timeouts int64
}

type TimeoutConfig struct {
	Default time.Duration
	Connect time.Duration
	Read    time.Duration
	Write   time.Duration
}

func DefaultTimeoutConfig() TimeoutConfig {
	return TimeoutConfig{
		Default: 30 * time.Second,
		Connect: 5 * time.Second,
		Read:    15 * time.Second,
		Write:   15 * time.Second,
	}
}

type TimeoutHandler interface {
	WithTimeout(ctx context.Context, timeout time.Duration, operation func(ctx context.Context) error) error
	WithDefaultTimeout(ctx context.Context, operation func(ctx context.Context) error) error
}

type ResilienceConfig struct {
	Retry          RetryPolicy
	CircuitBreaker CircuitBreakerConfig
	RateLimiter    RateLimiterConfig
	Timeout        TimeoutConfig
}

func DefaultResilienceConfig(name string) ResilienceConfig {
	return ResilienceConfig{
		Retry:          DefaultRetryPolicy(),
		CircuitBreaker: DefaultCircuitBreakerConfig(name),
		RateLimiter:    DefaultRateLimiterConfig(name),
		Timeout:        DefaultTimeoutConfig(),
	}
}

type ResilienceExecutor interface {
	Execute(ctx context.Context, operation func(ctx context.Context) error) error
	ExecuteWithResult(ctx context.Context, operation func(ctx context.Context) (interface{}, error)) (interface{}, error)
	Metrics() ResilienceMetrics
}

type ResilienceMetrics struct {
	CircuitBreaker CircuitBreakerMetrics
	RateLimiter    RateLimiterMetrics
	RetryAttempts  int64
	Timeouts       int64
}

type ProviderResilience interface {
	GetExecutor(providerName string) ResilienceExecutor
	IsProviderHealthy(providerName string) bool
	GetProviderMetrics(providerName string) ResilienceMetrics
	GetAllMetrics() map[string]ResilienceMetrics
}

type FallbackHandler interface {
	ExecuteWithFallback(
		ctx context.Context,
		primary func(ctx context.Context) error,
		fallback func(ctx context.Context, primaryErr error) error,
	) error
}

type BulkheadConfig struct {
	Name          string
	MaxConcurrent int
	MaxWaiting    int
	WaitTimeout   time.Duration
}

type Bulkhead interface {
	Execute(ctx context.Context, operation func(ctx context.Context) error) error
	Metrics() BulkheadMetrics
}

type BulkheadMetrics struct {
	ActiveCount   int64
	WaitingCount  int64
	Accepted      int64
	Rejected      int64
	MaxConcurrent int
	MaxWaiting    int
}
