package consensus

type AppendEntriesRequest struct {
	Term         uint64
	LeaderID     string
	PrevLogIndex uint64
	PrevLogTerm  uint64
	Entries      [][]byte
	LeaderCommit uint64
}

type AppendEntriesResponse struct {
	Term    uint64
	Success bool
}

func (s *RaftNodeState) ProcessAppendEntries(req AppendEntriesRequest) AppendEntriesResponse {
	if req.Term < s.CurrentTerm {
		return AppendEntriesResponse{Term: s.CurrentTerm, Success: false}
	}
	s.CurrentTerm = req.Term
	s.Role = RoleFollower
	return AppendEntriesResponse{Term: s.CurrentTerm, Success: true}
}
