package tiered

import "context"

type SegmentArchiver interface {
	ArchiveSegment(ctx context.Context, segmentID string, data []byte) error
	FetchSegment(ctx context.Context, segmentID string) ([]byte, error)
}
