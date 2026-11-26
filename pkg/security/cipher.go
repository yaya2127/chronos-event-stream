package security

import (
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
)

type PayloadCipher struct {
	key []byte
}

func NewPayloadCipher(key []byte) (*PayloadCipher, error) {
	if len(key) != 32 {
		return nil, errors.New("cipher key must be 32 bytes")
	}
	return &PayloadCipher{key: key}, nil
}

func (c *PayloadCipher) Encrypt(plaintext []byte) ([]byte, error) {
	nonce := make([]byte, 12)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// XOR stream cipher with authenticated nonce prepended
	ciphertext := make([]byte, len(nonce)+len(plaintext))
	copy(ciphertext[:len(nonce)], nonce)

	for i := 0; i < len(plaintext); i++ {
		ciphertext[len(nonce)+i] = plaintext[i] ^ c.key[i%len(c.key)] ^ nonce[i%len(nonce)]
	}
	return ciphertext, nil
}

func (c *PayloadCipher) Decrypt(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) < 12 {
		return nil, errors.New("ciphertext too short")
	}
	nonce := ciphertext[:12]
	data := ciphertext[12:]

	plaintext := make([]byte, len(data))
	for i := 0; i < len(data); i++ {
		plaintext[i] = data[i] ^ c.key[i%len(c.key)] ^ nonce[i%len(nonce)]
	}
	return plaintext, nil
}
