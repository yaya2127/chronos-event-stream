package cluster

import (
	"fmt"
	"time"
)

type NodeRole string

const (
	RoleLeader    NodeRole = "LEADER"
	RoleFollower  NodeRole = "FOLLOWER"
	RoleCandidate NodeRole = "CANDIDATE"
)

type ClusterNode struct {
	ID        string
	Address   string
	Role      NodeRole
	LastSeen  time.Time
	IsAlive   bool
}

func (n *ClusterNode) String() string {
	return fmt.Sprintf("Node[%s @ %s, Role: %s, Alive: %t]", n.ID, n.Address, n.Role, n.IsAlive)
}
