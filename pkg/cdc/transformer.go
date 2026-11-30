package cdc

type DebeziumEnvelope struct {
	Before map[string]interface{} `json:"before"`
	After  map[string]interface{} `json:"after"`
	Op     string                 `json:"op"`
	TsMs   int64                  `json:"ts_ms"`
}

func TransformToDebezium(event WalEvent) DebeziumEnvelope {
	return DebeziumEnvelope{
		After: event.Payload,
		Op:    "c",
	}
}
