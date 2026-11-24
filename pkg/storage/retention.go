package storage

import (
	"os"
	"time"
)

type RetentionPolicy struct {
	MaxAge   time.Duration
	MaxBytes int64
}

func (p *Partition) PruneRetention(policy RetentionPolicy) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.segments) <= 1 {
		return 0, nil
	}

	now := time.Now()
	var retained []*Segment
	prunedCount := 0

	for i, seg := range p.segments {
		// Never prune the active segment
		if i == len(p.segments)-1 {
			retained = append(retained, seg)
			continue
		}

		info, err := seg.logFile.Stat()
		if err != nil {
			retained = append(retained, seg)
			continue
		}

		shouldPrune := false
		if policy.MaxAge > 0 && now.Sub(info.ModTime()) > policy.MaxAge {
			shouldPrune = true
		}

		if shouldPrune {
			logPath := seg.logFile.Name()
			indexPath := seg.index.file.Name()
			_ = seg.Close()
			_ = os.Remove(logPath)
			_ = os.Remove(indexPath)
			prunedCount++
		} else {
			retained = append(retained, seg)
		}
	}

	p.segments = retained
	return prunedCount, nil
}

type RetentionSweeper struct {
	partitions []*Partition
	policy     RetentionPolicy
	interval   time.Duration
	stopCh     chan struct{}
}

func NewRetentionSweeper(partitions []*Partition, policy RetentionPolicy, interval time.Duration) *RetentionSweeper {
	return &RetentionSweeper{
		partitions: partitions,
		policy:     policy,
		interval:   interval,
		stopCh:     make(chan struct{}),
	}
}

func (rs *RetentionSweeper) Start() {
	go func() {
		ticker := time.NewTicker(rs.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				for _, part := range rs.partitions {
					_, _ = part.PruneRetention(rs.policy)
				}
			case <-rs.stopCh:
				return
			}
		}
	}()
}

func (rs *RetentionSweeper) Stop() {
	close(rs.stopCh)
}
