package cdc

type WalEvent struct {
	LSN       uint64
	Table     string
	Operation string // INSERT, UPDATE, DELETE
	Payload   map[string]interface{}
}

type LogicalDecoder struct {
	slotName string
}

func NewLogicalDecoder(slot string) *LogicalDecoder {
	return &LogicalDecoder{slotName: slot}
}
