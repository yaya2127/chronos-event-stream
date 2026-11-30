package consensus

type NodeRole string

const (
	RoleFollower  NodeRole = "FOLLOWER"
	RoleCandidate NodeRole = "CANDIDATE"
	RoleLeader    NodeRole = "LEADER"
)

type RaftNodeState struct {
	CurrentTerm uint64
	VotedFor    string
	Role        NodeRole
	CommitIndex uint64
	LastApplied uint64
}

func NewRaftNodeState() *RaftNodeState {
	return &RaftNodeState{
		CurrentTerm: 0,
		Role:        RoleFollower,
	}
}
