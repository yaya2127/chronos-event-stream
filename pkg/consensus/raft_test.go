package consensus

import "testing"

func TestRaftNodeState_Vote(t *testing.T) {
	node := NewRaftNodeState()
	reply := node.ProcessRequestVote(RequestVoteArgs{
		Term:        1,
		CandidateID: "node-2",
	})
	if !reply.VoteGranted {
		t.Fatal("expected vote to be granted for higher term")
	}
	if node.Role != RoleFollower {
		t.Fatalf("expected follower role, got %s", node.Role)
	}
}
