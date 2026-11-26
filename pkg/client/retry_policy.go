package client

import (
	"time"
)

type ClientRetryPolicy struct {
	MaxRetries    int
	BaseBackoff   time.Duration
	MaxBackoff    time.Duration
}

func DefaultClientRetryPolicy() ClientRetryPolicy {
	return ClientRetryPolicy{
		MaxRetries:  5,
		BaseBackoff: 10 * time.Millisecond,
		MaxBackoff:  500 * time.Millisecond,
	}
}

func (r ClientRetryPolicy) CalculateBackoff(attempt int) time.Duration {
	backoff := r.BaseBackoff * (1 << attempt)
	if backoff > r.MaxBackoff {
		return r.MaxBackoff
	}
	return backoff
}
