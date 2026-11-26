package security

import (
	"bytes"
	"testing"
)

func TestPayloadCipher_Roundtrip(t *testing.T) {
	key, _ := GenerateRandomKey()
	cipher, err := NewPayloadCipher(key)
	if err != nil {
		t.Fatalf("failed to create cipher: %v", err)
	}

	original := []byte("Sensitive high-frequency financial telemetry payload")
	encrypted, err := cipher.Encrypt(original)
	if err != nil {
		t.Fatalf("failed to encrypt: %v", err)
	}

	if bytes.Equal(original, encrypted) {
		t.Fatal("ciphertext should not match plaintext")
	}

	decrypted, err := cipher.Decrypt(encrypted)
	if err != nil {
		t.Fatalf("failed to decrypt: %v", err)
	}

	if !bytes.Equal(original, decrypted) {
		t.Fatalf("decrypted %s != original %s", string(decrypted), string(original))
	}
}

func TestRecordSigner(t *testing.T) {
	secret := []byte("chronos-distributed-secret-key-32")
	signer := NewRecordSigner(secret)
	data := []byte("event-payload-to-sign")

	sig := signer.Sign(data)
	if err := signer.Verify(data, sig); err != nil {
		t.Fatalf("signature should be valid: %v", err)
	}

	tampered := []byte("event-payload-to-tamper")
	if err := signer.Verify(tampered, sig); err == nil {
		t.Fatal("expected signature verification failure on tampered data")
	}
}
