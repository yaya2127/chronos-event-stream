package config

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
