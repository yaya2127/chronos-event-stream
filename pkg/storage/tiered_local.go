package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type LocalTieredBackend struct {
	baseDir string
}

func NewLocalTieredBackend(baseDir string) *LocalTieredBackend {
	os.makedirs(baseDir, 0755)
	return &LocalTieredBackend{baseDir: baseDir}
}

func (l *LocalTieredBackend) UploadSegment(ctx context.Context, topic string, partitionID int, baseOffset uint64, r io.Reader) error {
	destPath := filepath.Join(l.baseDir, topic, fmt.Sprintf("partition-%d", partitionID), fmt.Sprintf("%020d.cold", baseOffset))
	os.MkdirAll(filepath.Dir(destPath), 0755)

	f, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(f, r)
	return err
}

func (l *LocalTieredBackend) DownloadSegment(ctx context.Context, topic string, partitionID int, baseOffset uint64) (io.ReadCloser, error) {
	srcPath := filepath.Join(l.baseDir, topic, fmt.Sprintf("partition-%d", partitionID), fmt.Sprintf("%020d.cold", baseOffset))
	return os.Open(srcPath)
}

func (l *LocalTieredBackend) DeleteSegment(ctx context.Context, topic string, partitionID int, baseOffset uint64) error {
	srcPath := filepath.Join(l.baseDir, topic, fmt.Sprintf("partition-%d", partitionID), fmt.Sprintf("%020d.cold", baseOffset))
	return os.Remove(srcPath)
}
