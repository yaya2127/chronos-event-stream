package consensus

import "testing"

func BenchmarkRaft_AppendEntries(b *testing.B) {
	node := NewRaftNodeState()
	req := AppendEntriesRequest{Term: 2, LeaderID: "node-1"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = node.ProcessAppendEntries(req)
	}
}
