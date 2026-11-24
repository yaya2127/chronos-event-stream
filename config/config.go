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
