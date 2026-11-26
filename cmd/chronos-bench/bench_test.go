package main

import (
	"testing"
	"time"
)

func TestCalculatePercentiles(t *testing.T) {
	samples := make([]time.Duration, 100)
	for i := 0; i < 100; i++ {
		samples[i] = time.Duration(i+1) * time.Millisecond
	}

	st := CalculatePercentiles(samples)
	if st.P50 != 51*time.Millisecond {
		t.Errorf("got p50 %v, want 51ms", st.P50)
	}
	if st.P99 != 100*time.Millisecond {
		t.Errorf("got p99 %v, want 100ms", st.P99)
	}
}
