package main

import (
	"sort"
	"time"
)

type LatencyStats struct {
	P50  time.Duration
	P90  time.Duration
	P99  time.Duration
	P999 time.Duration
}

func CalculatePercentiles(samples []time.Duration) LatencyStats {
	if len(samples) == 0 {
		return LatencyStats{}
	}
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })

	return LatencyStats{
		P50:  samples[len(samples)*50/100],
		P90:  samples[len(samples)*90/100],
		P99:  samples[len(samples)*99/100],
		P999: samples[len(samples)*999/1000],
	}
}
