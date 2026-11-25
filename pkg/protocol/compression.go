package protocol

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
)

type CompressionCodec byte

const (
	CodecNone   CompressionCodec = 0
	CodecGzip   CompressionCodec = 1
	CodecSnappy CompressionCodec = 2
)

var (
	ErrUnknownCodec    = errors.New("unknown compression codec")
	ErrCompressFailed  = errors.New("failed to compress payload")
	ErrDecompressFailed = errors.New("failed to decompress payload")
)
