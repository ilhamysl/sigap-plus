package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
)

// Box mengenkripsi dan mendekripsi rahasia (seperti Bearer token SRIKANDI)
// menggunakan AES-256-GCM sebelum disimpan ke PostgreSQL.
type Box struct {
	aead cipher.AEAD
}

// NewBox membuat Box dari kunci bebas-panjang (di-hash SHA-256 -> 32 byte).
func NewBox(key string) (*Box, error) {
	if strings.TrimSpace(key) == "" {
		return nil, errors.New("kunci enkripsi kosong")
	}
	sum := sha256.Sum256([]byte("go-srikandi-v1:" + key))
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead: aead}, nil
}

// Seal mengenkripsi teks. String kosong dikembalikan kosong.
func (b *Box) Seal(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := b.aead.Seal(nonce, nonce, []byte(plain), nil)
	return "v1:" + base64.RawStdEncoding.EncodeToString(out), nil
}

// Open mendekripsi string hasil Seal.
func (b *Box) Open(sealed string) (string, error) {
	if sealed == "" {
		return "", nil
	}
	raw, ok := strings.CutPrefix(sealed, "v1:")
	if !ok {
		return "", errors.New("format rahasia tidak dikenal")
	}
	data, err := base64.RawStdEncoding.DecodeString(raw)
	if err != nil {
		return "", err
	}
	n := b.aead.NonceSize()
	if len(data) < n {
		return "", errors.New("data rahasia rusak")
	}
	plain, err := b.aead.Open(nil, data[:n], data[n:], nil)
	if err != nil {
		return "", errors.New("gagal membuka rahasia (kunci ENCRYPTION_KEY berubah?)")
	}
	return string(plain), nil
}
