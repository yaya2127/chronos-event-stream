package consumer

import (
	"sort"
)

type Assignor interface {
	Assign(partitions []int32, memberIDs []string) map[string][]int32
}

type RangeAssignor struct{}

func (ra *RangeAssignor) Assign(partitions []int32, memberIDs []string) map[string][]int32 {
	result := make(map[string][]int32)
	if len(memberIDs) == 0 {
		return result
	}

	sort.Slice(partitions, func(i, j int) bool { return partitions[i] < partitions[j] })
	sort.Strings(memberIDs)

	numParts := len(partitions)
	numMembers := len(memberIDs)

	partsPerMember := numParts / numMembers
	extraParts := numParts % numMembers

	start := 0
	for i, m := range memberIDs {
		size := partsPerMember
		if i < extraParts {
			size++
		}
		end := start + size
		if end > numParts {
			end = numParts
		}
		result[m] = append([]int32(nil), partitions[start:end]...)
		start = end
	}

	return result
}
