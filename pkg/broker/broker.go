package broker

import (
	"errors"
	"fmt"
	"sync"

	"github.com/yaya2127/chronos-event-stream/config"
	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

var (
	ErrTopicAlreadyExists = errors.New("topic already exists")
	ErrTopicNotFound      = errors.New("topic not found")
)

type Broker struct {
	cfg     *config.Config
	topics  map[string]*Topic
	mu      sync.RWMutex
}

func NewBroker(cfg *config.Config) *Broker {
	return &Broker{
		cfg:    cfg,
		topics: make(map[string]*Topic),
	}
}
