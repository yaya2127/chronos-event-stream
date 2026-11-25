package broker

import (
	"fmt"
	"sync"
	"time"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

type DLQPolicy struct {
	MaxRetries    int
	DLQTopicPrefix string
}

func DefaultDLQPolicy() DLQPolicy {
	return DLQPolicy{
		MaxRetries:    3,
		DLQTopicPrefix: "dlq.",
	}
}

type DLQManager struct {
	broker  *Broker
	policy  DLQPolicy
	retries map[string]int // record identifier -> attempt count
	mu      sync.Mutex
}

func NewDLQManager(b *Broker, policy DLQPolicy) *DLQManager {
	return &DLQManager{
		broker:  b,
		policy:  policy,
		retries: make(map[string]int),
	}
}
