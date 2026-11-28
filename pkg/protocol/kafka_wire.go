package protocol

import (
	"encoding/binary"
	"errors"
	"io"
)

const (
	ApiKeyProduce uint16 = 0
	ApiKeyFetch   uint16 = 1
	ApiKeyOffset  uint16 = 2
)

type KafkaRequestHeader struct {
	ApiKey        uint16
	ApiVersion    uint16
	CorrelationId uint32
	ClientId      string
}

func DecodeKafkaRequestHeader(r io.Reader) (*KafkaRequestHeader, error) {
	var apiKey, apiVersion uint16
	var correlationId uint32

	if err := binary.Read(r, binary.BigEndian, &apiKey); err != nil {
		return nil, err
	}
	if err := binary.Read(r, binary.BigEndian, &apiVersion); err != nil {
		return nil, err
	}
	if err := binary.Read(r, binary.BigEndian, &correlationId); err != nil {
		return nil, err
	}

	var clientLen int16
	if err := binary.Read(r, binary.BigEndian, &clientLen); err != nil {
		return nil, err
	}

	var clientId string
	if clientLen > 0 {
		buf := make([]byte, clientLen)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		clientId = string(buf)
	}

	return &KafkaRequestHeader{
		ApiKey:        apiKey,
		ApiVersion:    apiVersion,
		CorrelationId: correlationId,
		ClientId:      clientId,
	}, nil
}
