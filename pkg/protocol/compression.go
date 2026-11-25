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

func CompressGzip(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write(data); err != nil {
		return nil, ErrCompressFailed
	}
	if err := w.Close(); err != nil {
		return nil, ErrCompressFailed
	}
	return buf.Bytes(), nil
}

func DecompressGzip(data []byte) ([]byte, error) {
	r, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, ErrDecompressFailed
	}
	defer r.Close()
	return io.ReadAll(r)
}

func CompressPayload(codec CompressionCodec, data []byte) ([]byte, error) {
	switch codec {
	case CodecNone:
		return data, nil
	case CodecGzip:
		return CompressGzip(data)
	default:
		return nil, ErrUnknownCodec
	}
}

func DecompressPayload(codec CompressionCodec, data []byte) ([]byte, error) {
	switch codec {
	case CodecNone:
		return data, nil
	case CodecGzip:
		return DecompressGzip(data)
	default:
		return nil, ErrUnknownCodec
	}
}
