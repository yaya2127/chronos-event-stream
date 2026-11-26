package storage

import (
	"context"
	"io"
)

type TieredBackend interface {
	UploadSegment(ctx context.Context, topic string, partitionID int, baseOffset uint64, r io.Reader) error
	DownloadSegment(ctx context.Context, topic string, partitionID int, baseOffset uint64) (io.ReadCloser, error)
	DeleteSegment(ctx context.Context, topic string, partitionID int, baseOffset uint64) error
}
