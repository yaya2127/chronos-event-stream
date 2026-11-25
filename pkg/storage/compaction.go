package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

type Compactor struct {
	partition *Partition
	mu        sync.Mutex
}

func NewCompactor(p *Partition) *Compactor {
	return &Compactor{partition: p}
}
