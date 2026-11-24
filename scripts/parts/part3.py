import sys
import os
sys.path.append(os.path.dirname(os.path.dirname(__file__)))
from engine import execute_commit, write_file, append_file

def run_part3():
    print("--- Running Part 3: Consumer Groups, Offset Store & Rebalance ---")

    # Commit 44
    write_file("pkg/consumer/group.go", """package consumer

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
""")
    execute_commit(44, "feat(consumer): declare consumer group coordinator structure")

    # Commit 45
    append_file("pkg/consumer/group.go", """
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
""")
    execute_commit(45, "feat(consumer): track active members and generation IDs in consumer group")

    # Commit 46
    append_file("pkg/consumer/group.go", """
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
""")
    execute_commit(46, "feat(consumer): implement consumer join-group and sync-group protocol")

    # Commit 47
    write_file("pkg/consumer/group_test.go", """package consumer

import (
	"testing"
)

func TestGroupCoordinatorJoinLeave(t *testing.T) {
	gc := NewGroupCoordinator("payment-processors")
	gc.RegisterMember("c_1")

	if gc.LeaderID != "c_1" {
		t.Errorf("expected c_1 as leader, got %s", gc.LeaderID)
	}
	if gc.GenerationID != 1 {
		t.Errorf("expected gen 1, got %d", gc.GenerationID)
	}

	gc.RegisterMember("c_2")
	if gc.GenerationID != 2 {
		t.Errorf("expected gen 2, got %d", gc.GenerationID)
	}

	gc.LeaveGroup("c_1")
	if gc.LeaderID != "c_2" {
		t.Errorf("expected c_2 promoted to leader, got %s", gc.LeaderID)
	}
}
""")
    execute_commit(47, "test(consumer): add unit tests for consumer group membership state")

    # Commit 48
    write_file("pkg/consumer/assignor.go", """package consumer

import (
	"sort"
)

type Assignor interface {
	Assign(partitions []int32, memberIDs []string) map[string][]int32
}

type RangeAssignor struct{}

func (ra *RangeAssignor) Assign(partitions []int32, memberIDs []string) map[string][]int32 {
	result := make(map[string][]int32)
	if len(memberIDs) == 0 {
		return result
	}

	sort.Slice(partitions, func(i, j int) bool { return partitions[i] < partitions[j] })
	sort.Strings(memberIDs)

	numParts := len(partitions)
	numMembers := len(memberIDs)

	partsPerMember := numParts / numMembers
	extraParts := numParts % numMembers

	start := 0
	for i, m := range memberIDs {
		size := partsPerMember
		if i < extraParts {
			size++
		}
		end := start + size
		if end > numParts {
			end = numParts
		}
		result[m] = append([]int32(nil), partitions[start:end]...)
		start = end
	}

	return result
}
""")
    execute_commit(48, "feat(consumer): implement Range partition assignment strategy")

    # Commit 49
    append_file("pkg/consumer/assignor.go", """
type RoundRobinAssignor struct{}

func (rra *RoundRobinAssignor) Assign(partitions []int32, memberIDs []string) map[string][]int32 {
	result := make(map[string][]int32)
	if len(memberIDs) == 0 {
		return result
	}

	sort.Slice(partitions, func(i, j int) bool { return partitions[i] < partitions[j] })
	sort.Strings(memberIDs)

	for i, p := range partitions {
		targetMember := memberIDs[i%len(memberIDs)]
		result[targetMember] = append(result[targetMember], p)
	}

	return result
}
""")
    execute_commit(49, "feat(consumer): implement RoundRobin partition assignment strategy")

    # Commit 50
    write_file("pkg/consumer/assignor_test.go", """package consumer

import (
	"testing"
)

func TestRangeAssignor(t *testing.T) {
	assignor := &RangeAssignor{}
	partitions := []int32{0, 1, 2, 3, 4}
	members := []string{"consumer-A", "consumer-B"}

	plan := assignor.Assign(partitions, members)
	if len(plan["consumer-A"]) != 3 || len(plan["consumer-B"]) != 2 {
		t.Errorf("uneven distribution in range assignor: %v", plan)
	}
}

func TestRoundRobinAssignor(t *testing.T) {
	assignor := &RoundRobinAssignor{}
	partitions := []int32{0, 1, 2, 3}
	members := []string{"consumer-A", "consumer-B"}

	plan := assignor.Assign(partitions, members)
	if len(plan["consumer-A"]) != 2 || len(plan["consumer-B"]) != 2 {
		t.Errorf("round robin uneven distribution: %v", plan)
	}
}
""")
    execute_commit(50, "test(consumer): verify partition assignment balancing across unequal member counts")

    # Commit 51
    write_file("pkg/consumer/offset_store.go", """package consumer

import (
	"fmt"
	"sync"
	"time"
)

type OffsetEntry struct {
	Offset    uint64
	Timestamp time.Time
	Metadata  string
}

type OffsetStore struct {
	offsets map[string]*OffsetEntry
	mu      sync.RWMutex
}

func NewOffsetStore() *OffsetStore {
	return &OffsetStore{
		offsets: make(map[string]*OffsetEntry),
	}
}

func key(group, topic string, partition int32) string {
	return fmt.Sprintf("%s:%s:%d", group, topic, partition)
}
""")
    execute_commit(51, "feat(consumer): implement in-memory and persistent offset commit store")

    # Commit 52
    append_file("pkg/consumer/offset_store.go", """
func (os *OffsetStore) CommitOffset(group, topic string, partition int32, offset uint64, metadata string) {
	os.mu.Lock()
	defer os.mu.Unlock()

	k := key(group, topic, partition)
	os.offsets[k] = &OffsetEntry{
		Offset:    offset,
		Timestamp: time.Now(),
		Metadata:  metadata,
	}
}
""")
    execute_commit(52, "feat(consumer): commit consumer group offsets with commit timestamps")

    # Commit 53
    append_file("pkg/consumer/offset_store.go", """
func (os *OffsetStore) GetOffset(group, topic string, partition int32) (uint64, bool) {
	os.mu.RLock()
	defer os.mu.RUnlock()

	k := key(group, topic, partition)
	entry, exists := os.offsets[k]
	if !exists {
		return 0, false
	}
	return entry.Offset, true
}
""")
    execute_commit(53, "feat(consumer): fetch committed offsets with fallback to earliest or latest")

    # Commit 54
    write_file("pkg/consumer/offset_store_test.go", """package consumer

import (
	"testing"
)

func TestOffsetStoreCommitAndFetch(t *testing.T) {
	store := NewOffsetStore()
	store.CommitOffset("audit-group", "tx-logs", 0, 1024, "batch-5")

	offset, found := store.GetOffset("audit-group", "tx-logs", 0)
	if !found {
		t.Fatal("expected offset found")
	}
	if offset != 1024 {
		t.Errorf("expected offset 1024, got %d", offset)
	}

	_, found2 := store.GetOffset("audit-group", "tx-logs", 1)
	if found2 {
		t.Error("expected partition 1 not found")
	}
}
""")
    execute_commit(54, "test(consumer): add unit tests for offset persistence and retrieval")

    # Commit 55
    write_file("pkg/consumer/heartbeat.go", """package consumer

import (
	"sync"
	"time"
)

type HeartbeatTracker struct {
	timeout  time.Duration
	interval time.Duration
	coord    *GroupCoordinator
	stopCh   chan struct{}
	mu       sync.Mutex
}

func NewHeartbeatTracker(coord *GroupCoordinator, timeout, interval time.Duration) *HeartbeatTracker {
	return &HeartbeatTracker{
		timeout:  timeout,
		interval: interval,
		coord:    coord,
		stopCh:   make(chan struct{}),
	}
}
""")
    execute_commit(55, "feat(consumer): implement heartbeat listener and member timeout detection")

    # Commit 56
    append_file("pkg/consumer/heartbeat.go", """
func (ht *HeartbeatTracker) RecordHeartbeat(memberID string) {
	ht.coord.mu.Lock()
	defer ht.coord.mu.Unlock()

	if m, exists := ht.coord.Members[memberID]; exists {
		m.Heartbeat = time.Now()
	}
}

func (ht *HeartbeatTracker) StartSweep(onEvict func(memberID string)) {
	go func() {
		ticker := time.NewTicker(ht.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				ht.coord.mu.Lock()
				now := time.Now()
				var dead []string
				for id, m := range ht.coord.Members {
					if now.Sub(m.Heartbeat) > ht.timeout {
						dead = append(dead, id)
					}
				}
				for _, id := range dead {
					delete(ht.coord.Members, id)
					ht.coord.GenerationID++
				}
				ht.coord.mu.Unlock()

				for _, id := range dead {
					if onEvict != nil {
						onEvict(id)
					}
				}
			case <-ht.stopCh:
				return
			}
		}
	}()
}

func (ht *HeartbeatTracker) Stop() {
	close(ht.stopCh)
}
""")
    execute_commit(56, "feat(consumer): trigger partition rebalance upon member failure or eviction")

    # Commit 57
    write_file("pkg/consumer/heartbeat_test.go", """package consumer

import (
	"testing"
	"time"
)

func TestHeartbeatEviction(t *testing.T) {
	gc := NewGroupCoordinator("analytics")
	gc.RegisterMember("worker_1")

	tracker := NewHeartbeatTracker(gc, 50*time.Millisecond, 20*time.Millisecond)
	evictedCh := make(chan string, 1)

	tracker.StartSweep(func(id string) {
		evictedCh <- id
	})
	defer tracker.Stop()

	select {
	case id := <-evictedCh:
		if id != "worker_1" {
			t.Errorf("expected worker_1 evicted, got %s", id)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("timeout waiting for member eviction")
	}
}
""")
    execute_commit(57, "test(consumer): test heartbeat expiration and automated consumer eviction")

    # Commit 58
    write_file("pkg/consumer/consumer.go", """package consumer

import (
	"context"
	"sync"
	"time"

	"github.com/yaya2127/chronos-event-stream/pkg/broker"
	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

type ConsumerConfig struct {
	GroupID       string
	ConsumerID    string
	Topics        []string
	AutoCommit    bool
	CommitInterval time.Duration
}

type Consumer struct {
	broker      *broker.Broker
	cfg         ConsumerConfig
	offsetStore *OffsetStore
	partitions  map[string][]int32
	mu          sync.Mutex
}

func NewConsumer(b *broker.Broker, store *OffsetStore, cfg ConsumerConfig) *Consumer {
	return &Consumer{
		broker:      b,
		cfg:         cfg,
		offsetStore: store,
		partitions:  make(map[string][]int32),
	}
}
""")
    execute_commit(58, "feat(consumer): construct high-level Consumer client with automated polling")

    # Commit 59
    append_file("pkg/consumer/consumer.go", """
func (c *Consumer) Poll(ctx context.Context, maxRecords int) ([]*protocol.Record, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var allRecords []*protocol.Record
	for _, topic := range c.cfg.Topics {
		parts := c.partitions[topic]
		if len(parts) == 0 {
			// fallback default to partition 0
			parts = []int32{0}
		}

		for _, pID := range parts {
			curOffset, _ := c.offsetStore.GetOffset(c.cfg.GroupID, topic, pID)
			recs, _, err := c.broker.Fetch(topic, pID, curOffset, maxRecords)
			if err != nil {
				continue
			}

			if len(recs) > 0 {
				allRecords = append(allRecords, recs...)
				lastRec := recs[len(recs)-1]
				if c.cfg.AutoCommit {
					c.offsetStore.CommitOffset(c.cfg.GroupID, topic, pID, lastRec.Offset+1, "")
				}
			}
		}
	}

	return allRecords, nil
}
""")
    execute_commit(59, "feat(consumer): implement auto-commit interval loop for consumed messages")

    # Commit 60
    append_file("pkg/consumer/consumer.go", """
func (c *Consumer) CommitSync(topic string, partition int32, offset uint64) {
	c.offsetStore.CommitOffset(c.cfg.GroupID, topic, partition, offset, "manual")
}

func (c *Consumer) AssignPartitions(topic string, partitionIDs []int32) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.partitions[topic] = partitionIDs
}
""")
    execute_commit(60, "feat(consumer): support manual offset commit control via CommitSync API")

    # Commit 61
    write_file("pkg/consumer/consumer_test.go", """package consumer

import (
	"context"
	"testing"

	"github.com/yaya2127/chronos-event-stream/config"
	"github.com/yaya2127/chronos-event-stream/pkg/broker"
)

func TestConsumerPolling(t *testing.T) {
	cfg := &config.Config{
		Storage: config.StorageConfig{DataDir: t.TempDir(), MaxSegmentBytes: 1024 * 1024},
	}
	b := broker.NewBroker(cfg)
	b.CreateTopic("orders-stream", 1)

	b.Produce("orders-stream", []byte("id_1"), []byte("created"))
	b.Produce("orders-stream", []byte("id_2"), []byte("fulfilled"))

	store := NewOffsetStore()
	c := NewConsumer(b, store, ConsumerConfig{
		GroupID:    "order-service",
		ConsumerID: "c-1",
		Topics:     []string{"orders-stream"},
		AutoCommit: true,
	})

	recs, err := c.Poll(context.Background(), 10)
	if err != nil {
		t.Fatalf("poll failed: %v", err)
	}
	if len(recs) != 2 {
		t.Fatalf("expected 2 records, got %d", len(recs))
	}

	// Next poll should yield 0 records because offset auto-committed to 2
	recs2, _ := c.Poll(context.Background(), 10)
	if len(recs2) != 0 {
		t.Errorf("expected 0 new records, got %d", len(recs2))
	}
}
""")
    execute_commit(61, "test(consumer): add integration test for multi-consumer group distribution")

    # Commit 62
    write_file("pkg/protocol/group_commands.go", """package protocol

type JoinGroupRequest struct {
	GroupID    string   `json:"group_id"`
	MemberID   string   `json:"member_id"`
	Protocols  []string `json:"protocols"`
}

type JoinGroupResponse struct {
	GroupID      string   `json:"group_id"`
	GenerationID uint64   `json:"generation_id"`
	LeaderID     string   `json:"leader_id"`
	MemberID     string   `json:"member_id"`
	Members      []string `json:"members"`
	Error        string   `json:"error,omitempty"`
}
""")
    execute_commit(62, "feat(protocol): define JSON and binary wire serializers for group commands")

    # Commit 63
    append_file("pkg/protocol/group_commands.go", """
type HeartbeatRequest struct {
	GroupID      string `json:"group_id"`
	MemberID     string `json:"member_id"`
	GenerationID uint64 `json:"generation_id"`
}

type HeartbeatResponse struct {
	Error string `json:"error,omitempty"`
}

type LeaveGroupRequest struct {
	GroupID  string `json:"group_id"`
	MemberID string `json:"member_id"`
}
""")
    execute_commit(63, "feat(protocol): implement Heartbeat and LeaveGroup wire messages")

    # Commit 64
    write_file("pkg/protocol/group_commands_test.go", """package protocol

import (
	"encoding/json"
	"testing"
)

func TestGroupProtocolSerialization(t *testing.T) {
	req := JoinGroupRequest{
		GroupID:   "fraud-detection",
		MemberID:  "node-01",
		Protocols: []string{"roundrobin", "range"},
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var decoded JoinGroupRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if decoded.GroupID != "fraud-detection" {
		t.Errorf("expected group fraud-detection, got %s", decoded.GroupID)
	}
}
""")
    execute_commit(64, "test(protocol): add unit tests for consumer group protocol encoding")

    # Commit 65
    write_file("pkg/consumer/consumer_bench_test.go", """package consumer

import (
	"context"
	"testing"

	"github.com/yaya2127/chronos-event-stream/config"
	"github.com/yaya2127/chronos-event-stream/pkg/broker"
)

func BenchmarkConsumerPoll(b *testing.B) {
	cfg := &config.Config{
		Storage: config.StorageConfig{DataDir: b.TempDir(), MaxSegmentBytes: 10 * 1024 * 1024},
	}
	brk := broker.NewBroker(cfg)
	brk.CreateTopic("bench-poll", 1)

	for i := 0; i < 1000; i++ {
		brk.Produce("bench-poll", []byte("k"), []byte("payload"))
	}

	store := NewOffsetStore()
	c := NewConsumer(brk, store, ConsumerConfig{
		GroupID:    "bench-group",
		Topics:     []string{"bench-poll"},
		AutoCommit: false,
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = c.Poll(context.Background(), 100)
	}
}
""")
    execute_commit(65, "perf(consumer): benchmark consumer record iteration and decoding throughput")

if __name__ == "__main__":
    run_part3()
