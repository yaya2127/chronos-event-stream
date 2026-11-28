package protocol

import (
	"encoding/binary"
	"io"
)

type KafkaProduceRequest struct {
	Topic       string
	PartitionID int32
	Records     []byte
}

func DecodeKafkaProduce(r io.Reader) (*KafkaProduceRequest, error) {
	var topicLen int16
	if err := binary.Read(r, binary.BigEndian, &topicLen); err != nil {
		return nil, err
	}

	topicBytes := make([]byte, topicLen)
	if _, err := io.ReadFull(r, topicBytes); err != nil {
		return nil, err
	}

	var partitionID int32
	if err := binary.Read(r, binary.BigEndian, &partitionID); err != nil {
		return nil, err
	}

	var recordBytesLen int32
	if err := binary.Read(r, binary.BigEndian, &recordBytesLen); err != nil {
		return nil, err
	}

	recordBytes := make([]byte, recordBytesLen)
	if _, err := io.ReadFull(r, recordBytes); err != nil {
		return nil, err
	}

	return &KafkaProduceRequest{
		Topic:       string(topicBytes),
		PartitionID: partitionID,
		Records:     recordBytes,
	}, nil
}
