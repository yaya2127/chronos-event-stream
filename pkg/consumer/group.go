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

func (gc *GroupCoordinator) RegisterMember(memberID string) bool {
	gc.mu.Lock()
	defer gc.mu.Unlock()

	isNew := false
	if _, exists := gc.Members[memberID]; !exists {
		isNew = true
		if len(gc.Members) == 0 {
			gc.LeaderID = memberID
		}
	}

	gc.Members[memberID] = &Member{
		ID:        memberID,
		Heartbeat: time.Now(),
	}

	if isNew {
		gc.GenerationID++
	}
	return isNew
}

func (gc *GroupCoordinator) GetMembers() []*Member {
	gc.mu.RLock()
	defer gc.mu.RUnlock()

	var list []*Member
	for _, m := range gc.Members {
		list = append(list, m)
	}
	return list
}

func (gc *GroupCoordinator) LeaveGroup(memberID string) {
	gc.mu.Lock()
	defer gc.mu.Unlock()

	delete(gc.Members, memberID)
	gc.GenerationID++

	if gc.LeaderID == memberID {
		gc.LeaderID = ""
		for id := range gc.Members {
			gc.LeaderID = id
			break
		}
	}
}
