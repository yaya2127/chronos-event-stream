package consumer

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrConsumerNotFound = errors.New("consumer member not found in group")
	ErrRebalanceInProgress = errors.New("group rebalance in progress")
)

type Member struct {
	ID             string
	Heartbeat      time.Time
	AssignedParts  []int32
}

type GroupCoordinator struct {
	GroupID      string
	GenerationID uint64
	LeaderID     string
	Members      map[string]*Member
	mu           sync.RWMutex
}

func NewGroupCoordinator(groupID string) *GroupCoordinator {
	return &GroupCoordinator{
		GroupID: groupID,
		Members: make(map[string]*Member),
	}
}
