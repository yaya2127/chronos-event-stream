package statestore

import (
	"errors"
	"sync"
)

type StateStore interface {
	Get(key []byte) ([]byte, error)
	Put(key, value []byte) error
	Delete(key []byte) error
}

type KTableStore struct {
	mu       sync.RWMutex
	memTable *MemTable
}

func NewKTableStore() *KTableStore {
	return &KTableStore{
		memTable: NewMemTable(),
	}
}

func (k *KTableStore) Get(key []byte) ([]byte, error) {
	val, ok := k.memTable.Get(key)
	if !ok {
		return nil, errors.New("key not found in state store")
	}
	return val, nil
}

func (k *KTableStore) Put(key, value []byte) error {
	k.memTable.Put(key, value)
	return nil
}

func (k *KTableStore) Delete(key []byte) error {
	k.memTable.Put(key, nil)
	return nil
}
