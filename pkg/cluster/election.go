package cluster

import (
	"errors"
	"sync"
)

type ElectionManager struct {
	mu            sync.Mutex
	currentLeader string
	term          uint64
	isr           *ISRTracker
}

func NewElectionManager(isr *ISRTracker) *ElectionManager {
	return &ElectionManager{isr: isr}
}

func (e *ElectionManager) ElectLeader(candidates []string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.isr.mu.RLock()
	defer e.isr.mu.RUnlock()

	for _, cand := range candidates {
		if e.isr.inSyncNodes[cand] {
			e.currentLeader = cand
			e.term++
			return cand, nil
		}
	}
	return "", errors.New("no in-sync replica eligible for leader election")
}
