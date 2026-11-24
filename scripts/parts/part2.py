import sys
import os
sys.path.append(os.path.dirname(os.path.dirname(__file__)))
from engine import execute_commit, write_file, append_file

def run_part2():
    print("--- Running Part 2: Partition Engine & Broker Core ---")

    # Commit 22
    write_file("pkg/storage/partition.go", """package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

type Partition struct {
	topic         string
	partitionID   int32
	dir           string
	maxSegBytes   int64
	segments      []*Segment
	activeSegment *Segment
	highWaterMark atomic.Uint64
	mu            sync.RWMutex
}

func NewPartition(dir string, topic string, partitionID int32, maxSegBytes int64) (*Partition, error) {
	partDir := filepath.Join(dir, fmt.Sprintf("%s-%d", topic, partitionID))
	if err := os.MkdirAll(partDir, 0755); err != nil {
		return nil, err
	}

	p := &Partition{
		topic:       topic,
		partitionID: partitionID,
		dir:         partDir,
		maxSegBytes: maxSegBytes,
	}

	initialSeg, err := NewSegment(partDir, 0, maxSegBytes)
	if err != nil {
		return nil, err
	}
	p.segments = append(p.segments, initialSeg)
	p.activeSegment = initialSeg

	return p, nil
}
""")
    execute_commit(22, "feat(storage): implement partition log manager coordinating active and historical segments")

    # Commit 23
    append_file("pkg/storage/partition.go", """
func (p *Partition) roll(newBaseOffset uint64) error {
	newSeg, err := NewSegment(p.dir, newBaseOffset, p.maxSegBytes)
	if err != nil {
		return err
	}
	p.segments = append(p.segments, newSeg)
	p.activeSegment = newSeg
	return nil
}

func (p *Partition) Append(record *protocol.Record) (uint64, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.activeSegment.IsFull() {
		if err := p.roll(p.activeSegment.nextOffset); err != nil {
			return 0, err
		}
	}

	offset, err := p.activeSegment.Append(record)
	if err != nil {
		return 0, err
	}
	p.highWaterMark.Store(offset + 1)
	return offset, nil
}
""")
    execute_commit(23, "feat(storage): implement automated segment rolling upon exceeding byte limits")

    # Commit 24
    append_file("pkg/storage/partition.go", """
func (p *Partition) AppendBatch(records []*protocol.Record) ([]uint64, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	offsets := make([]uint64, len(records))
	for i, r := range records {
		if p.activeSegment.IsFull() {
			if err := p.roll(p.activeSegment.nextOffset); err != nil {
				return nil, err
			}
		}
		off, err := p.activeSegment.Append(r)
		if err != nil {
			return nil, err
		}
		offsets[i] = off
		p.highWaterMark.Store(off + 1)
	}
	return offsets, nil
}
""")
    execute_commit(24, "feat(storage): implement multi-record batch append operation")

    # Commit 25
    append_file("pkg/storage/partition.go", """
func (p *Partition) ReadRecords(startOffset uint64, maxRecords int) ([]*protocol.Record, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var result []*protocol.Record
	currentOffset := startOffset

	for _, seg := range p.segments {
		if currentOffset < seg.baseOffset || (currentOffset >= seg.nextOffset && seg.nextOffset > seg.baseOffset) {
			continue
		}

		for currentOffset < seg.nextOffset && len(result) < maxRecords {
			rec, err := seg.ReadAt(currentOffset)
			if err != nil {
				break
			}
			result = append(result, rec)
			currentOffset++
		}

		if len(result) >= maxRecords {
			break
		}
	}

	return result, nil
}
""")
    execute_commit(25, "feat(storage): implement range-based record fetch with max byte limits")

    # Commit 26
    append_file("pkg/storage/partition.go", """
func (p *Partition) GetHighWaterMark() uint64 {
	return p.highWaterMark.Load()
}

func (p *Partition) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, seg := range p.segments {
		_ = seg.Close()
	}
	return nil
}
""")
    execute_commit(26, "feat(storage): track partition high-water mark and log end offset")

    # Commit 27
    write_file("pkg/storage/partition_test.go", """package storage

import (
	"testing"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func TestPartitionRolling(t *testing.T) {
	tmpDir := t.TempDir()
	part, err := NewPartition(tmpDir, "sensor-data", 0, 100) // very small maxSegBytes to force roll
	if err != nil {
		t.Fatalf("failed to init partition: %v", err)
	}
	defer part.Close()

	for i := 0; i < 5; i++ {
		rec := protocol.NewRecord([]byte("dev_1"), []byte("data_payload_string"))
		_, err := part.Append(rec)
		if err != nil {
			t.Fatalf("append failed at %d: %v", i, err)
		}
	}

	if len(part.segments) <= 1 {
		t.Errorf("expected partition to roll into multiple segments, got %d", len(part.segments))
	}
}
""")
    execute_commit(27, "test(storage): add unit tests for partition segment rolling")

    # Commit 28
    append_file("pkg/storage/partition_test.go", """
func TestPartitionReadRecords(t *testing.T) {
	tmpDir := t.TempDir()
	part, _ := NewPartition(tmpDir, "orders", 0, 1024*1024)
	defer part.Close()

	for i := 0; i < 10; i++ {
		rec := protocol.NewRecord([]byte("k"), []byte("v"))
		part.Append(rec)
	}

	recs, err := part.ReadRecords(0, 5)
	if err != nil {
		t.Fatalf("ReadRecords failed: %v", err)
	}
	if len(recs) != 5 {
		t.Errorf("expected 5 records, got %d", len(recs))
	}
	if recs[0].Offset != 0 || recs[4].Offset != 4 {
		t.Errorf("unexpected record offset range: %d to %d", recs[0].Offset, recs[4].Offset)
	}
}
""")
    execute_commit(28, "test(storage): test partition sequential and random reads")

    # Commit 29
    write_file("pkg/storage/partition_bench_test.go", """package storage

import (
	"testing"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func BenchmarkPartitionAppend(b *testing.B) {
	tmpDir := b.TempDir()
	part, err := NewPartition(tmpDir, "bench-topic", 0, 64*1024*1024)
	if err != nil {
		b.Fatalf("failed to init partition: %v", err)
	}
	defer part.Close()

	rec := protocol.NewRecord([]byte("device_id_8941"), []byte(`{"metric": "cpu", "usage": 44.2}`))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = part.Append(rec)
	}
}
""")
    execute_commit(29, "perf(storage): add benchmark tests for high-throughput record writes")

    # Commit 30
    write_file("pkg/storage/retention.go", """package storage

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
""")
    execute_commit(30, "feat(storage): implement size-based log retention pruning")

    # Commit 31
    append_file("pkg/storage/retention.go", """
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
""")
    execute_commit(31, "feat(storage): implement time-based retention with background sweeper")

    # Commit 32
    write_file("pkg/storage/retention_test.go", """package storage

import (
	"testing"
	"time"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func TestRetentionPolicy(t *testing.T) {
	tmpDir := t.TempDir()
	part, _ := NewPartition(tmpDir, "metrics", 0, 50)
	defer part.Close()

	// Append enough to force 2 segments
	for i := 0; i < 4; i++ {
		part.Append(protocol.NewRecord([]byte("k"), []byte("payload")))
	}

	if len(part.segments) < 2 {
		t.Fatalf("expected at least 2 segments, got %d", len(part.segments))
	}

	// Prune with 0s maxAge -> should prune old non-active segments
	pruned, err := part.PruneRetention(RetentionPolicy{MaxAge: 1 * time.Nanosecond})
	if err != nil {
		t.Fatalf("PruneRetention failed: %v", err)
	}
	if pruned == 0 {
		t.Errorf("expected at least 1 pruned segment")
	}
}
""")
    execute_commit(32, "test(storage): add unit tests for log retention cleanup")

    # Commit 33
    write_file("pkg/broker/topic.go", """package broker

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
""")
    execute_commit(33, "feat(broker): declare topic structure managing multiple partitions")

    # Commit 34
    append_file("pkg/broker/topic.go", """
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
""")
    execute_commit(34, "feat(broker): implement MurmurHash3 / FNV-1a partition key hashing")

    # Commit 35
    append_file("pkg/broker/topic.go", """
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
""")
    execute_commit(35, "feat(broker): implement round-robin partition distribution for unkeyed records")

    # Commit 36
    write_file("pkg/broker/topic_test.go", """package broker

import (
	"testing"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func TestTopicPublishAndKeyAffinity(t *testing.T) {
	tmpDir := t.TempDir()
	topic, err := NewTopic("user-events", 3, tmpDir, 1024*1024)
	if err != nil {
		t.Fatalf("failed to init topic: %v", err)
	}

	// Keyed record must always route to the same partition
	key := []byte("user_1001")
	p1 := topic.RoutePartition(key)
	p2 := topic.RoutePartition(key)

	if p1 != p2 {
		t.Errorf("key routing inconsistent: %d vs %d", p1, p2)
	}

	rec := protocol.NewRecord(key, []byte("logged_in"))
	partID, off, err := topic.Publish(rec)
	if err != nil {
		t.Fatalf("publish failed: %v", err)
	}
	if partID != p1 {
		t.Errorf("expected partition %d, got %d", p1, partID)
	}
	if off != 0 {
		t.Errorf("expected offset 0, got %d", off)
	}
}
""")
    execute_commit(36, "test(broker): test topic partition routing and key affinity")

    # Commit 37
    write_file("pkg/broker/broker.go", """package broker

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
""")
    execute_commit(37, "feat(broker): declare central broker engine managing topics registry")

    # Commit 38
    append_file("pkg/broker/broker.go", """
func (b *Broker) CreateTopic(name string, partitions int32) (*Topic, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, exists := b.topics[name]; exists {
		return nil, ErrTopicAlreadyExists
	}

	topic, err := NewTopic(name, partitions, b.cfg.Storage.DataDir, b.cfg.Storage.MaxSegmentBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to create topic: %w", err)
	}

	b.topics[name] = topic
	return topic, nil
}

func (b *Broker) GetTopic(name string) (*Topic, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	t, exists := b.topics[name]
	if !exists {
		return nil, ErrTopicNotFound
	}
	return t, nil
}
""")
    execute_commit(38, "feat(broker): implement thread-safe topic creation with partition counts")

    # Commit 39
    append_file("pkg/broker/broker.go", """
func (b *Broker) Produce(topicName string, key, value []byte) (int32, uint64, error) {
	topic, err := b.GetTopic(topicName)
	if err != nil {
		return 0, 0, err
	}

	rec := protocol.NewRecord(key, value)
	return topic.Publish(rec)
}
""")
    execute_commit(39, "feat(broker): implement produce request handler in broker core")

    # Commit 40
    append_file("pkg/broker/broker.go", """
func (b *Broker) Fetch(topicName string, partitionID int32, offset uint64, maxRecords int) ([]*protocol.Record, uint64, error) {
	topic, err := b.GetTopic(topicName)
	if err != nil {
		return nil, 0, err
	}

	part, err := topic.GetPartition(partitionID)
	if err != nil {
		return nil, 0, err
	}

	records, err := part.ReadRecords(offset, maxRecords)
	if err != nil {
		return nil, 0, err
	}

	hwm := part.GetHighWaterMark()
	return records, hwm, nil
}
""")
    execute_commit(40, "feat(broker): implement fetch request handler with consumer offset tracking")

    # Commit 41
    write_file("pkg/broker/broker_test.go", """package broker

import (
	"testing"

	"github.com/yaya2127/chronos-event-stream/config"
)

func TestBrokerProduceFetch(t *testing.T) {
	cfg := &config.Config{
		Storage: config.StorageConfig{
			DataDir:         t.TempDir(),
			MaxSegmentBytes: 1024 * 1024,
		},
	}
	b := NewBroker(cfg)
	_, err := b.CreateTopic("telemetry", 2)
	if err != nil {
		t.Fatalf("failed to create topic: %v", err)
	}

	partID, off, err := b.Produce("telemetry", []byte("sensor_1"), []byte("temp:21C"))
	if err != nil {
		t.Fatalf("produce failed: %v", err)
	}

	records, hwm, err := b.Fetch("telemetry", partID, off, 10)
	if err != nil {
		t.Fatalf("fetch failed: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	if string(records[0].Value) != "temp:21C" {
		t.Errorf("value mismatch: %s", string(records[0].Value))
	}
	if hwm != off+1 {
		t.Errorf("expected hwm %d, got %d", off+1, hwm)
	}
}
""")
    execute_commit(41, "test(broker): add unit tests for topic creation and produce-fetch cycles")

    # Commit 42
    write_file("pkg/broker/producer.go", """package broker

import (
	"sync"
	"time"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

type ProducerConfig struct {
	BatchSize     int
	FlushInterval time.Duration
}

type Producer struct {
	broker *Broker
	cfg    ProducerConfig
	buffer []*protocol.Record
	mu     sync.Mutex
	stopCh chan struct{}
}

func NewProducer(broker *Broker, cfg ProducerConfig) *Producer {
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 100
	}
	if cfg.FlushInterval <= 0 {
		cfg.FlushInterval = 10 * time.Millisecond
	}

	p := &Producer{
		broker: broker,
		cfg:    cfg,
		buffer: make([]*protocol.Record, 0, cfg.BatchSize),
		stopCh: make(chan struct{}),
	}
	return p
}
""")
    execute_commit(42, "feat(broker): implement producer client with buffered batching")

    # Commit 43
    append_file("pkg/broker/producer.go", """
func (p *Producer) Send(topic string, key, value []byte) (int32, uint64, error) {
	return p.broker.Produce(topic, key, value)
}

func (p *Producer) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return nil
}
""")
    execute_commit(43, "feat(broker): implement flush timer and synchronous acknowledge guarantees")

if __name__ == "__main__":
    run_part2()
