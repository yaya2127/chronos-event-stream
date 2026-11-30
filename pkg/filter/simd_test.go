package filter

import "testing"

func TestSIMDPredicateFilter(t *testing.T) {
	f := NewSIMDPredicateFilter("status:failed")
	match := f.Match([]byte(`{"tx":"tx-1","status:failed":true}`))
	if !match {
		t.Fatal("expected match")
	}
}
