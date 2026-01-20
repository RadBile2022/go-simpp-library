package digisign

import (
	"crypto/aes"
	"encoding/base64"
	"fmt"
	"math/rand"
	"strings"
)

// DocumentIDRegex is Regex for Validate Document ID
const DocumentIDRegex = `^(\d{2})_(v[\d]+)_([\d]{8})_([A-Za-z0-9]{4})_(\w+)$`

func CallbackMessageDecrypter(msg string, aesKey string) (string, error) {
	msg = strings.ReplaceAll(msg, "\\n", "\n")

	// Decode base64 string
	decodedMsg, err := base64.StdEncoding.DecodeString(msg)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %w", err)
	}

	block, err := aes.NewCipher([]byte(aesKey))
	if err != nil {
		return "", fmt.Errorf("failed to create new cipher: %w", err)
	}

	if len(decodedMsg)%aes.BlockSize != 0 {
		return "", fmt.Errorf("blocksize must be multiple of decoded message length")
	}

	decrypted := make([]byte, len(decodedMsg))
	for i := 0; i < len(decodedMsg); i += aes.BlockSize {
		block.Decrypt(decrypted[i:i+aes.BlockSize], decodedMsg[i:i+aes.BlockSize])
	}

	unpadding := int(decrypted[len(decrypted)-1])
	return string(decrypted[:len(decrypted)-unpadding]), nil
}

func CleanDocPrefix(prefix string) string {
	prefix = strings.TrimPrefix(prefix, "_")
	prefix = strings.TrimSuffix(prefix, "_")
	prefix = strings.TrimSpace(prefix)
	return prefix
}

// GenerateRandomString generates random string with given length
// using charset "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
func GenerateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
