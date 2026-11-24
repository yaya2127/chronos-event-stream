package broker

type TopicMetadata struct {
	Name       string  `json:"name"`
	Partitions []int32 `json:"partitions"`
}

func (b *Broker) ListTopics() []TopicMetadata {
	b.mu.RLock()
	defer b.mu.RUnlock()

	var list []TopicMetadata
	for name, topic := range b.topics {
		parts := make([]int32, 0, topic.numPartitions)
		for pID := range topic.partitions {
			parts = append(parts, pID)
		}
		list = append(list, TopicMetadata{Name: name, Partitions: parts})
	}
	return list
}
