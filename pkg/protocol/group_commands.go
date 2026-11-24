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

type HeartbeatRequest struct {
	GroupID      string `json:"group_id"`
	MemberID     string `json:"member_id"`
	GenerationID uint64 `json:"generation_id"`
}

type HeartbeatResponse struct {
	Error string `json:"error,omitempty"`
}

type LeaveGroupRequest struct {
	GroupID  string `json:"group_id"`
	MemberID string `json:"member_id"`
}
