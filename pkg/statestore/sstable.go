package statestore

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
)

type SSTable struct {
	file *os.File
}

func WriteSSTable(filePath string, entries map[string][]byte) (*SSTable, error) {
	f, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	for k, v := range entries {
		binary.Write(&buf, binary.BigEndian, uint32(len(k)))
		buf.WriteString(k)
		binary.Write(&buf, binary.BigEndian, uint32(len(v)))
		buf.Write(v)
	}

	if _, err := f.Write(buf.Bytes()); err != nil {
		f.Close()
		return nil, err
	}
	return &SSTable{file: f}, nil
}

func (s *SSTable) Close() error {
	return s.file.Close()
}
