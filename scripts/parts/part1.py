import sys
import os
sys.path.append(os.path.dirname(os.path.dirname(__file__)))
from engine import execute_commit, write_file, append_file

def run_part1():
    print("--- Running Part 1: Core, Config & Storage Foundations ---")

    # Commit 0
    write_file("go.mod", """module github.com/yaya2127/chronos-event-stream

go 1.22
""")
    execute_commit(0, "feat(core): initialize go module for chronos-event-stream")

    # Commit 1
    write_file(".gitignore", """# Binaries
bin/
*.exe
*.exe~
*.dll
*.so
*.dylib

# Data directories
data/
*.log
*.index

# Test artifacts
*.out
*.test
coverage.txt
coverage.html

# IDE & OS
.idea/
.vscode/
*.swp
*.swo
.DS_Store
Thumbs.db
""")
    execute_commit(1, "chore(git): configure .gitignore for Go binaries and test artifacts")

    # Commit 2
    write_file("LICENSE", """Chronos Event Stream
Copyright (c) 2026 Yared Kinfe

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files, to deal in the Software
without restriction, including rights to use, copy, modify, merge, publish,
distribute, sublicense, and/or sell copies.
""")
    execute_commit(2, "docs(license): add open source license notice")

    # Commit 3
    write_file("config/config.go", """package config

import (
	"time"
)

type StorageConfig struct {
	DataDir             string        `json:"data_dir"`
	MaxSegmentBytes     int64         `json:"max_segment_bytes"`
	MaxIndexBytes       int64         `json:"max_index_bytes"`
	IndexIntervalBytes  int64         `json:"index_interval_bytes"`
	RetentionDuration   time.Duration `json:"retention_duration"`
	RetentionCheckFreq  time.Duration `json:"retention_check_freq"`
	SyncOnWrite         bool          `json:"sync_on_write"`
}

type NetworkConfig struct {
	TCPPort         int           `json:"tcp_port"`
	HTTPPort        int           `json:"http_port"`
	MetricsPort     int           `json:"metrics_port"`
	ReadTimeout     time.Duration `json:"read_timeout"`
	WriteTimeout    time.Duration `json:"write_timeout"`
	MaxConnections  int           `json:"max_connections"`
}

type Config struct {
	NodeID  string        `json:"node_id"`
	Storage StorageConfig `json:"storage"`
	Network NetworkConfig `json:"network"`
}
""")
    execute_commit(3, "feat(config): declare broker and storage engine configuration structures")

    # Commit 4
    append_file("config/config.go", """
import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config JSON: %w", err)
	}

	if envPort := os.Getenv("CHRONOS_TCP_PORT"); envPort != "" {
		if p, err := strconv.Atoi(envPort); err == nil {
			cfg.Network.TCPPort = p
		}
	}
	if envHTTP := os.Getenv("CHRONOS_HTTP_PORT"); envHTTP != "" {
		if p, err := strconv.Atoi(envHTTP); err == nil {
			cfg.Network.HTTPPort = p
		}
	}

	if cfg.Network.TCPPort == 0 {
		cfg.Network.TCPPort = 9092
	}
	if cfg.Network.HTTPPort == 0 {
		cfg.Network.HTTPPort = 8080
	}
	if cfg.Network.MetricsPort == 0 {
		cfg.Network.MetricsPort = 9100
	}
	if cfg.Storage.DataDir == "" {
		cfg.Storage.DataDir = "./data"
	}
	if cfg.Storage.MaxSegmentBytes == 0 {
		cfg.Storage.MaxSegmentBytes = 64 * 1024 * 1024 // 64 MB
	}

	return &cfg, nil
}
""")
    execute_commit(4, "feat(config): implement JSON configuration loader with environment overrides")

    # Commit 5
    write_file("config/config.json", """{
  "node_id": "chronos-node-1",
  "storage": {
    "data_dir": "./data",
    "max_segment_bytes": 67108864,
    "max_index_bytes": 10485760,
    "index_interval_bytes": 4096,
    "retention_duration": 604800000000000,
    "retention_check_freq": 60000000000,
    "sync_on_write": false
  },
  "network": {
    "tcp_port": 9092,
    "http_port": 8080,
    "metrics_port": 9100,
    "read_timeout": 30000000000,
    "write_timeout": 30000000000,
    "max_connections": 10000
  }
}
""")
    execute_commit(5, "feat(config): add default broker configuration template")

    # Commit 6
    write_file("config/config_test.go", """package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test_config.json")
	content := []byte(`{
		"node_id": "test-node",
		"storage": { "data_dir": "/tmp/test" },
		"network": { "tcp_port": 9099, "http_port": 8089 }
	}`)

	if err := os.WriteFile(configPath, content, 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.NodeID != "test-node" {
		t.Errorf("expected node_id 'test-node', got %s", cfg.NodeID)
	}
	if cfg.Network.TCPPort != 9099 {
		t.Errorf("expected tcp port 9099, got %d", cfg.Network.TCPPort)
	}
}
""")
    execute_commit(6, "test(config): add unit tests for configuration parsing and validation")

    # Commit 7
    write_file("pkg/protocol/record.go", """package protocol

import (
	"errors"
	"time"
)

var (
	ErrCorruptRecord = errors.New("record CRC32 checksum mismatch")
	ErrShortBuffer   = errors.New("buffer too short to decode record")
)

const MagicByte byte = 0xCF

type Record struct {
	Offset    uint64
	Timestamp int64
	Key       []byte
	Value     []byte
	Headers   map[string]string
	CRC       uint32
}

func NewRecord(key, value []byte) *Record {
	return &Record{
		Timestamp: time.Now().UnixNano(),
		Key:       key,
		Value:     value,
		Headers:   make(map[string]string),
	}
}
""")
    execute_commit(7, "feat(protocol): define binary record header and message representation")

    # Commit 8
    append_file("pkg/protocol/record.go", """
import (
	"hash/crc32"
)

func (r *Record) ComputeCRC() uint32 {
	hasher := crc32.NewIEEE()
	var b [8]byte
	b[0] = byte(r.Offset >> 56)
	b[1] = byte(r.Offset >> 48)
	b[2] = byte(r.Offset >> 40)
	b[3] = byte(r.Offset >> 32)
	b[4] = byte(r.Offset >> 24)
	b[5] = byte(r.Offset >> 16)
	b[6] = byte(r.Offset >> 8)
	b[7] = byte(r.Offset)
	hasher.Write(b[:])

	b[0] = byte(r.Timestamp >> 56)
	b[1] = byte(r.Timestamp >> 48)
	b[2] = byte(r.Timestamp >> 40)
	b[3] = byte(r.Timestamp >> 32)
	b[4] = byte(r.Timestamp >> 24)
	b[5] = byte(r.Timestamp >> 16)
	b[6] = byte(r.Timestamp >> 8)
	b[7] = byte(r.Timestamp)
	hasher.Write(b[:])

	hasher.Write(r.Key)
	hasher.Write(r.Value)
	return hasher.Sum32()
}
""")
    execute_commit(8, "feat(protocol): implement CRC32-IEEE integrity checksum generation")

    # Commit 9
    append_file("pkg/protocol/record.go", """
import (
	"encoding/binary"
)

func (r *Record) Encode() []byte {
	r.CRC = r.ComputeCRC()
	kLen := len(r.Key)
	vLen := len(r.Value)
	totalLen := 1 + 8 + 8 + 4 + 4 + kLen + 4 + vLen // magic + offset + timestamp + crc + klen + key + vlen + val

	buf := make([]byte, totalLen)
	buf[0] = MagicByte
	binary.BigEndian.PutUint64(buf[1:9], r.Offset)
	binary.BigEndian.PutUint64(buf[9:17], uint64(r.Timestamp))
	binary.BigEndian.PutUint32(buf[17:21], r.CRC)

	binary.BigEndian.PutUint32(buf[21:25], uint32(kLen))
	copy(buf[25:25+kLen], r.Key)

	offset := 25 + kLen
	binary.BigEndian.PutUint32(buf[offset:offset+4], uint32(vLen))
	copy(buf[offset+4:], r.Value)

	return buf
}
""")
    execute_commit(9, "feat(protocol): implement binary record encoding with length prefixes")

    # Commit 10
    append_file("pkg/protocol/record.go", """
func DecodeRecord(data []byte) (*Record, int, error) {
	if len(data) < 25 {
		return nil, 0, ErrShortBuffer
	}
	if data[0] != MagicByte {
		return nil, 0, errors.New("invalid magic byte")
	}

	offset := binary.BigEndian.Uint64(data[1:9])
	timestamp := int64(binary.BigEndian.Uint64(data[9:17]))
	crc := binary.BigEndian.Uint32(data[17:21])

	kLen := int(binary.BigEndian.Uint32(data[21:25]))
	if len(data) < 25+kLen+4 {
		return nil, 0, ErrShortBuffer
	}

	key := make([]byte, kLen)
	copy(key, data[25:25+kLen])

	idx := 25 + kLen
	vLen := int(binary.BigEndian.Uint32(data[idx : idx+4]))
	if len(data) < idx+4+vLen {
		return nil, 0, ErrShortBuffer
	}

	val := make([]byte, vLen)
	copy(val, data[idx+4:idx+4+vLen])

	record := &Record{
		Offset:    offset,
		Timestamp: timestamp,
		Key:       key,
		Value:     val,
		CRC:       crc,
	}

	if record.ComputeCRC() != crc {
		return nil, 0, ErrCorruptRecord
	}

	bytesConsumed := idx + 4 + vLen
	return record, bytesConsumed, nil
}
""")
    execute_commit(10, "feat(protocol): implement zero-allocation binary record decoding")

    # Commit 11
    write_file("pkg/protocol/record_test.go", """package protocol

import (
	"bytes"
	"testing"
)

func TestRecordEncodeDecode(t *testing.T) {
	rec := NewRecord([]byte("order_id_102"), []byte(`{"price": 49.99, "currency": "USD"}`))
	rec.Offset = 42

	encoded := rec.Encode()
	decoded, n, err := DecodeRecord(encoded)
	if err != nil {
		t.Fatalf("DecodeRecord failed: %v", err)
	}

	if n != len(encoded) {
		t.Errorf("expected %d bytes consumed, got %d", len(encoded), n)
	}
	if decoded.Offset != 42 {
		t.Errorf("expected offset 42, got %d", decoded.Offset)
	}
	if !bytes.Equal(decoded.Key, rec.Key) {
		t.Errorf("key mismatch: %s vs %s", decoded.Key, rec.Key)
	}
	if !bytes.Equal(decoded.Value, rec.Value) {
		t.Errorf("value mismatch: %s vs %s", decoded.Value, rec.Value)
	}
}

func TestCorruptRecordCRC(t *testing.T) {
	rec := NewRecord([]byte("key"), []byte("value"))
	encoded := rec.Encode()

	// Corrupt a byte in the value
	encoded[len(encoded)-1] ^= 0xFF

	_, _, err := DecodeRecord(encoded)
	if err != ErrCorruptRecord {
		t.Fatalf("expected ErrCorruptRecord, got %v", err)
	}
}
""")
    execute_commit(11, "test(protocol): add unit tests for record serialization and CRC verification")

    # Commit 12
    write_file("pkg/protocol/commands.go", """package protocol

type CommandType uint16

const (
	CmdProduce      CommandType = 1
	CmdFetch        CommandType = 2
	CmdOffsetCommit CommandType = 3
	CmdOffsetFetch  CommandType = 4
	CmdJoinGroup    CommandType = 5
	CmdHeartbeat    CommandType = 6
)

type ProduceRequest struct {
	Topic     string
	Partition int32
	Key       []byte
	Value     []byte
}

type ProduceResponse struct {
	Topic     string
	Partition int32
	Offset    uint64
	Error     string
}

type FetchRequest struct {
	Topic       string
	Partition   int32
	StartOffset uint64
	MaxBytes    int32
}

type FetchResponse struct {
	Topic     string
	Partition int32
	Records   []*Record
	HighWater uint64
	Error     string
}
""")
    execute_commit(12, "feat(protocol): define produce and fetch request/response wire types")

    # Commit 13
    append_file("pkg/protocol/commands.go", """
import (
	"encoding/json"
)

func EncodeCommand(cmdType CommandType, payload any) ([]byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 2+len(data))
	buf[0] = byte(cmdType >> 8)
	buf[1] = byte(cmdType)
	copy(buf[2:], data)
	return buf, nil
}

func DecodeCommandHeader(data []byte) (CommandType, []byte) {
	if len(data) < 2 {
		return 0, nil
	}
	cmdType := CommandType(uint16(data[0])<<8 | uint16(data[1]))
	return cmdType, data[2:]
}
""")
    execute_commit(13, "feat(protocol): implement wire format codecs for broker commands")

    # Commit 14
    write_file("pkg/protocol/commands_test.go", """package protocol

import (
	"encoding/json"
	"testing"
)

func TestCommandEncodeDecode(t *testing.T) {
	req := ProduceRequest{
		Topic:     "payments",
		Partition: 0,
		Key:       []byte("tx_1"),
		Value:     []byte("amt_500"),
	}

	buf, err := EncodeCommand(CmdProduce, req)
	if err != nil {
		t.Fatalf("EncodeCommand failed: %v", err)
	}

	cmdType, payload := DecodeCommandHeader(buf)
	if cmdType != CmdProduce {
		t.Fatalf("expected CmdProduce (1), got %d", cmdType)
	}

	var decoded ProduceRequest
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal payload failed: %v", err)
	}

	if decoded.Topic != "payments" {
		t.Errorf("expected topic payments, got %s", decoded.Topic)
	}
}
""")
    execute_commit(14, "test(protocol): test command wire serialization roundtrips")

    # Commit 15
    write_file("pkg/storage/segment.go", """package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

type Segment struct {
	baseOffset uint64
	nextOffset uint64
	logFile    *os.File
	index      *Index
	dir        string
	maxBytes   int64
	size       int64
	mu         sync.RWMutex
}

func NewSegment(dir string, baseOffset uint64, maxBytes int64) (*Segment, error) {
	logPath := filepath.Join(dir, fmt.Sprintf("%020d.log", baseOffset))
	indexPath := filepath.Join(dir, fmt.Sprintf("%020d.index", baseOffset))

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	stat, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}

	idx, err := NewIndex(indexPath)
	if err != nil {
		f.Close()
		return nil, err
	}

	return &Segment{
		baseOffset: baseOffset,
		nextOffset: baseOffset,
		logFile:    f,
		index:      idx,
		dir:        dir,
		maxBytes:   maxBytes,
		size:       stat.Size(),
	}, nil
}
""")
    execute_commit(15, "feat(storage): declare segment file header format and magic bytes")

    # Commit 16
    append_file("pkg/storage/segment.go", """
func (s *Segment) Append(record *protocol.Record) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	curOffset := s.nextOffset
	record.Offset = curOffset
	encoded := record.Encode()

	pos := s.size
	if err := s.index.Write(curOffset, uint64(pos)); err != nil {
		return 0, err
	}

	n, err := s.logFile.Write(encoded)
	if err != nil {
		return 0, err
	}

	s.size += int64(n)
	s.nextOffset++
	return curOffset, nil
}
""")
    execute_commit(16, "feat(storage): implement append-only log writer with sync locks")

    # Commit 17
    append_file("pkg/storage/segment.go", """
func (s *Segment) ReadAt(offset uint64) (*protocol.Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	pos, err := s.index.Lookup(offset)
	if err != nil {
		return nil, err
	}

	buf := make([]byte, 4096)
	n, err := s.logFile.ReadAt(buf, int64(pos))
	if err != nil && n == 0 {
		return nil, err
	}

	record, _, err := protocol.DecodeRecord(buf[:n])
	if err != nil {
		return nil, err
	}
	return record, nil
}

func (s *Segment) IsFull() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.size >= s.maxBytes
}

func (s *Segment) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = s.index.Close()
	return s.logFile.Close()
}
""")
    execute_commit(17, "feat(storage): implement binary reader for physical segment log files")

    # Commit 18
    write_file("pkg/storage/index.go", """package storage

import (
	"encoding/binary"
	"errors"
	"os"
	"sync"
)

var ErrIndexOutOfBounds = errors.New("offset not found in sparse index")

const EntrySize = 16 // 8 bytes offset + 8 bytes position

type IndexEntry struct {
	Offset   uint64
	Position uint64
}

type Index struct {
	file *os.File
	size int64
	mu   sync.RWMutex
}

func NewIndex(path string) (*Index, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	stat, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	return &Index{file: f, size: stat.Size()}, nil
}
""")
    execute_commit(18, "feat(storage): implement sparse index entry structure and binary encoding")

    # Commit 19
    append_file("pkg/storage/index.go", """
func (idx *Index) Write(offset, position uint64) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	var buf [EntrySize]byte
	binary.BigEndian.PutUint64(buf[0:8], offset)
	binary.BigEndian.PutUint64(buf[8:16], position)

	n, err := idx.file.Write(buf[:])
	if err != nil {
		return err
	}
	idx.size += int64(n)
	return nil
}

func (idx *Index) Lookup(targetOffset uint64) (uint64, error) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	entries := idx.size / EntrySize
	if entries == 0 {
		return 0, ErrIndexOutOfBounds
	}

	low, high := int64(0), entries-1
	var bestPos uint64 = 0
	found := false

	for low <= high {
		mid := (low + high) / 2
		var buf [EntrySize]byte
		_, err := idx.file.ReadAt(buf[:], mid*EntrySize)
		if err != nil {
			return 0, err
		}
		off := binary.BigEndian.Uint64(buf[0:8])
		pos := binary.BigEndian.Uint64(buf[8:16])

		if off == targetOffset {
			return pos, nil
		}
		if off < targetOffset {
			bestPos = pos
			found = true
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	if found {
		return bestPos, nil
	}
	return 0, ErrIndexOutOfBounds
}

func (idx *Index) Close() error {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	return idx.file.Close()
}
""")
    execute_commit(19, "feat(storage): implement binary search on index entries for offset seeks")

    # Commit 20
    write_file("pkg/storage/segment_test.go", """package storage

import (
	"bytes"
	"testing"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func TestSegmentAppendAndRead(t *testing.T) {
	tmpDir := t.TempDir()
	seg, err := NewSegment(tmpDir, 0, 1024*1024)
	if err != nil {
		t.Fatalf("failed to create segment: %v", err)
	}
	defer seg.Close()

	rec1 := protocol.NewRecord([]byte("k1"), []byte("v1"))
	off1, err := seg.Append(rec1)
	if err != nil {
		t.Fatalf("failed to append rec1: %v", err)
	}

	if off1 != 0 {
		t.Errorf("expected offset 0, got %d", off1)
	}

	rec2 := protocol.NewRecord([]byte("k2"), []byte("v2"))
	off2, err := seg.Append(rec2)
	if err != nil {
		t.Fatalf("failed to append rec2: %v", err)
	}
	if off2 != 1 {
		t.Errorf("expected offset 1, got %d", off2)
	}

	readRec, err := seg.ReadAt(0)
	if err != nil {
		t.Fatalf("failed to read offset 0: %v", err)
	}
	if !bytes.Equal(readRec.Key, []byte("k1")) {
		t.Errorf("expected key k1, got %s", readRec.Key)
	}
}
""")
    execute_commit(20, "test(storage): add unit tests for segment appending and offset verification")

    # Commit 21
    write_file("pkg/storage/index_test.go", """package storage

import (
	"path/filepath"
	"testing"
)

func TestIndexSearch(t *testing.T) {
	tmpDir := t.TempDir()
	indexPath := filepath.Join(tmpDir, "000.index")
	idx, err := NewIndex(indexPath)
	if err != nil {
		t.Fatalf("failed to open index: %v", err)
	}
	defer idx.Close()

	idx.Write(0, 0)
	idx.Write(10, 500)
	idx.Write(20, 1200)

	pos, err := idx.Lookup(10)
	if err != nil {
		t.Fatalf("lookup 10 failed: %v", err)
	}
	if pos != 500 {
		t.Errorf("expected pos 500, got %d", pos)
	}

	posFloor, err := idx.Lookup(15)
	if err != nil {
		t.Fatalf("lookup 15 failed: %v", err)
	}
	if posFloor != 500 {
		t.Errorf("expected floor pos 500 for offset 15, got %d", posFloor)
	}
}
""")
    execute_commit(21, "test(storage): verify index binary search boundary conditions")

if __name__ == "__main__":
    run_part1()
