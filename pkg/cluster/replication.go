package cluster

type FetchRequest struct {
	Topic       string
	PartitionID int
	FetchOffset uint64
	MaxBytes    int
}

type FetchResponse struct {
	HighWatermark uint64
	Records       [][]byte
	Error         error
}
