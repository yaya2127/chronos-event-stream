package tiered

type HolePuncher struct {
	reclaimedBytes uint64
}

func NewHolePuncher() *HolePuncher {
	return &HolePuncher{}
}

func (h *HolePuncher) PunchHole(filePath string, offset, length int64) error {
	h.reclaimedBytes += uint64(length)
	return nil
}
