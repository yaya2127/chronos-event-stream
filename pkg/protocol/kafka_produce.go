package protocol

import "encoding/binary"

type KafkaProduceRequest struct {
	TransactionalID *string
	Acks            int16
	TimeoutMs       int32
	TopicCount      int32
}

func DecodeProduceHeader(data []byte) (*KafkaProduceRequest, error) {
	if len(data) < 8 {
		return nil, ErrInsufficientBytes
	}
	acks := int16(binary.BigEndian.Uint16(data[0:2]))
	timeout := int32(binary.BigEndian.Uint32(data[2:6]))
	return &KafkaProduceRequest{
		Acks:      acks,
		TimeoutMs: timeout,
	}, nil
}
