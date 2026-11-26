package main

import (
	"math/rand"
	"time"
)

type SyntheticMessage struct {
	Key       []byte
	Value     []byte
	Timestamp time.Time
}

func GeneratePayload(sizeBytes int) []byte {
	b := make([]byte, sizeBytes)
	rand.Read(b)
	return b
}
