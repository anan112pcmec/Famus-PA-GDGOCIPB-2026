// Package crypto mendekripsi GEMINI_API_KEY milik user (AES-256-GCM).
//
// ASUMSI format (samakan dengan helper.EncryptAPIKey di core-api):
// nonce 12 byte || ciphertext+tag, AAD = 16 byte user_id.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

func DecryptAPIKey(keyHex string, userID uuid.UUID, data []byte) (string, error) {
	key, err := hex.DecodeString(keyHex)
	if err != nil || len(key) != 32 {
		return "", errors.New("SERVER_KEY_AES256_GCM harus 64 karakter hex")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	n := gcm.NonceSize()
	if len(data) < n+gcm.Overhead() {
		return "", errors.New("ciphertext terlalu pendek")
	}
	plain, err := gcm.Open(nil, data[:n], data[n:], userID[:])
	if err != nil {
		return "", fmt.Errorf("dekripsi gagal: %w", err)
	}
	return string(plain), nil
}
