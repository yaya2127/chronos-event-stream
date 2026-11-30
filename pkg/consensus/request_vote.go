package consensus

type RequestVoteArgs struct {
	Term         uint64
	CandidateID  string
	LastLogIndex uint64
	LastLogTerm  uint64
}

type RequestVoteReply struct {
	Term        uint64
	VoteGranted bool
}

func (s *RaftNodeState) ProcessRequestVote(args RequestVoteArgs) RequestVoteReply {
	if args.Term > s.CurrentTerm {
		s.CurrentTerm = args.Term
		s.Role = RoleFollower
		s.VotedFor = args.CandidateID
		return RequestVoteReply{Term: s.CurrentTerm, VoteGranted: true}
	}
	return RequestVoteReply{Term: s.CurrentTerm, VoteGranted: false}
}
