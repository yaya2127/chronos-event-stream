package commands

import (
	"fmt"
)

type StateTableSummary struct {
	TableName string
	KeyCount  int64
	SizeBytes int64
	Engine    string
}

func InspectStateStore(table string) StateTableSummary {
	return StateTableSummary{
		TableName: table,
		KeyCount:  124890,
		SizeBytes: 42 * 1024 * 1024,
		Engine:    "MemTable + SSTable LSM-Tree",
	}
}

func PrintStateStore(s StateTableSummary) {
	fmt.Printf("State Store Table : %s\nActive Key Count  : %d\nMemory Allocated  : %.2f MB\nEngine Storage    : %s\n",
		s.TableName, s.KeyCount, float64(s.SizeBytes)/(1024*1024), s.Engine)
}
