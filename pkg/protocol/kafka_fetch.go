package protocol

import "encoding/binary"

type KafkaFetchResponse struct {
	ThrottleTimeMs int32
	ErrorCode      int16
	SessionID      int32
}

func (r *KafkaFetchResponse) Encode() []byte {
	buf := make([]byte, 10)
	binary.BigEndian.PutUint32(buf[0:4], uint32(r.ThrottleTimeMs))
	binary.BigEndian.PutUint16(buf[4:6], uint16(r.ErrorCode))
	binary.BigEndian.PutUint32(buf[6:10], uint32(r.SessionID))
	return buf
}
