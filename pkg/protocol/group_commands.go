package protocol

type JoinGroupRequest struct {
	GroupID    string   `json:"group_id"`
	MemberID   string   `json:"member_id"`
	Protocols  []string `json:"protocols"`
}

type JoinGroupResponse struct {
	GroupID      string   `json:"group_id"`
	GenerationID uint64   `json:"generation_id"`
	LeaderID     string   `json:"leader_id"`
	MemberID     string   `json:"member_id"`
	Members      []string `json:"members"`
	Error        string   `json:"error,omitempty"`
}
