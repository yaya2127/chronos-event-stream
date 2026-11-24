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

import (
	"hash/fnv"
)

func (t *Topic) RoutePartition(key []byte) int32 {
	if len(key) == 0 {
		idx := t.roundRobinIdx.Add(1)
		return int32(idx % uint32(t.numPartitions))
	}

	hasher := fnv.New32a()
	hasher.Write(key)
	return int32(hasher.Sum32() % uint32(t.numPartitions))
}

func (t *Topic) Publish(record *protocol.Record) (int32, uint64, error) {
	partID := t.RoutePartition(record.Key)
	t.mu.RLock()
	part, exists := t.partitions[partID]
	t.mu.RUnlock()

	if !exists {
		return 0, 0, ErrPartitionNotFound
	}

	offset, err := part.Append(record)
	if err != nil {
		return 0, 0, err
	}
	return partID, offset, nil
}

func (t *Topic) GetPartition(id int32) (*storage.Partition, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	p, ok := t.partitions[id]
	if !ok {
		return nil, ErrPartitionNotFound
	}
	return p, nil
}
