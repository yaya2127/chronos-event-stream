package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
)

type RecordSigner struct {
	secret []byte
}

func NewRecordSigner(secret []byte) *RecordSigner {
	return &RecordSigner{secret: secret}
}

func (s *RecordSigner) Sign(payload []byte) []byte {
	h := hmac.New(sha256.New, s.secret)
	h.Write(payload)
	return h.Sum(nil)
}

func (s *RecordSigner) Verify(payload, signature []byte) error {
	expected := s.Sign(payload)
	if !hmac.Equal(expected, signature) {
		return errors.New("record signature verification failed: payload tampered")
	}
	return nil
}
