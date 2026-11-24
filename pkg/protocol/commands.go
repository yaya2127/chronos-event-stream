package protocol

type CommandType uint16

const (
	CmdProduce      CommandType = 1
	CmdFetch        CommandType = 2
	CmdOffsetCommit CommandType = 3
	CmdOffsetFetch  CommandType = 4
	CmdJoinGroup    CommandType = 5
	CmdHeartbeat    CommandType = 6
)

type ProduceRequest struct {
	Topic     string
	Partition int32
	Key       []byte
	Value     []byte
}

type ProduceResponse struct {
	Topic     string
	Partition int32
	Offset    uint64
	Error     string
}

type FetchRequest struct {
	Topic       string
	Partition   int32
	StartOffset uint64
	MaxBytes    int32
}

type FetchResponse struct {
	Topic     string
	Partition int32
	Records   []*Record
	HighWater uint64
	Error     string
}

import (
	"encoding/json"
)

func EncodeCommand(cmdType CommandType, payload any) ([]byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 2+len(data))
	buf[0] = byte(cmdType >> 8)
	buf[1] = byte(cmdType)
	copy(buf[2:], data)
	return buf, nil
}

func DecodeCommandHeader(data []byte) (CommandType, []byte) {
	if len(data) < 2 {
		return 0, nil
	}
	cmdType := CommandType(uint16(data[0])<<8 | uint16(data[1]))
	return cmdType, data[2:]
}
