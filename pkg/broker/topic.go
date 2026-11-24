package broker

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
	"github.com/yaya2127/chronos-event-stream/pkg/storage"
)

var ErrPartitionNotFound = errors.New("partition ID does not exist for topic")

type Topic struct {
	Name           string
	numPartitions  int32
	partitions     map[int32]*storage.Partition
	roundRobinIdx  atomic.Uint32
	mu             sync.RWMutex
}

func NewTopic(name string, numPartitions int32, dataDir string, maxSegBytes int64) (*Topic, error) {
	if numPartitions <= 0 {
		numPartitions = 1
	}

	t := &Topic{
		Name:          name,
		numPartitions: numPartitions,
		partitions:    make(map[int32]*storage.Partition),
	}

	for i := int32(0); i < numPartitions; i++ {
		p, err := storage.NewPartition(dataDir, name, i, maxSegBytes)
		if err != nil {
			return nil, fmt.Errorf("failed to create partition %d: %w", i, err)
		}
		t.partitions[i] = p
	}

	return t, nil
}
