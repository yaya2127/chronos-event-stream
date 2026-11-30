package storage

import "sync"

const DefaultSlabSize = 64 * 1024 // 64KB

type SlabPool struct {
	pool sync.Pool
}

func NewSlabPool() *SlabPool {
	return &SlabPool{
		pool: sync.Pool{
			New: func() interface{} {
				buf := make([]byte, DefaultSlabSize)
				return &buf
			},
		},
	}
}

func (p *SlabPool) Acquire() *[]byte {
	return p.pool.Get().(*[]byte)
}

func (p *SlabPool) Release(buf *[]byte) {
	p.pool.Put(buf)
}
