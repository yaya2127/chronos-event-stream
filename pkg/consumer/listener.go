package consumer

type RebalanceListener interface {
	OnPartitionsRevoked(revoked []int32)
	OnPartitionsAssigned(assigned []int32)
}

type DefaultRebalanceListener struct {
	OnRevoked  func(revoked []int32)
	OnAssigned func(assigned []int32)
}

func (d *DefaultRebalanceListener) OnPartitionsRevoked(revoked []int32) {
	if d.OnRevoked != nil {
		d.OnRevoked(revoked)
	}
}

func (d *DefaultRebalanceListener) OnPartitionsAssigned(assigned []int32) {
	if d.OnAssigned != nil {
		d.OnAssigned(assigned)
	}
}
