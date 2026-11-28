package protocol

import (
	"bytes"
	"encoding/binary"
)

type KafkaFetchResponse struct {
	CorrelationId uint32
	ErrorCode     int16
	HighWatermark int64
	RecordData    []byte
}

func EncodeKafkaFetchResponse(resp *KafkaFetchResponse) []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.BigEndian, resp.CorrelationId)
	binary.Write(&buf, binary.BigEndian, resp.ErrorCode)
	binary.Write(&buf, binary.BigEndian, resp.HighWatermark)
	binary.Write(&buf, binary.BigEndian, int32(len(resp.RecordData)))
	buf.Write(resp.RecordData)
	return buf.Bytes()
}
