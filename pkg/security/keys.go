package security

import (
	"crypto/rand"
	"errors"
	"io"
)

type KeyManager struct {
	masterKey []byte
}

func NewKeyManager(masterKey []byte) (*KeyManager, error) {
	if len(masterKey) != 32 {
		return nil, errors.New("master key must be exactly 32 bytes (256-bit)")
	}
	return &KeyManager{masterKey: masterKey}, nil
}

func GenerateRandomKey() ([]byte, error) {
	k := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, k); err != nil {
		return nil, err
	}
	return k, nil
}
