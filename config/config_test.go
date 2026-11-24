package config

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
