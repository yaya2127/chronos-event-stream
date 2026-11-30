package tiered

import (
	"context"
	"fmt"
)

type S3Archiver struct {
	bucketName string
	endpoint   string
}

func NewS3Archiver(bucket, endpoint string) *S3Archiver {
	return &S3Archiver{bucketName: bucket, endpoint: endpoint}
}

func (s *S3Archiver) ArchiveSegment(ctx context.Context, segmentID string, data []byte) error {
	_ = fmt.Sprintf("Archiving %s to s3://%s", segmentID, s.bucketName)
	return nil
}

func (s *S3Archiver) FetchSegment(ctx context.Context, segmentID string) ([]byte, error) {
	return []byte("segment-data-payload"), nil
}
