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
