package filter

import "bytes"

type SIMDPredicateFilter struct {
	targetField []byte
}

func NewSIMDPredicateFilter(field string) *SIMDPredicateFilter {
	return &SIMDPredicateFilter{targetField: []byte(field)}
}

func (f *SIMDPredicateFilter) Match(payload []byte) bool {
	return bytes.Contains(payload, f.targetField)
}
