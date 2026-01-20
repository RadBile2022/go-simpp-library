package encryption

import "crypto/sha256"

// DeriveKey creates a fixed-length key from a password
// Another option is to use a proper key derivation function like argon2
func DeriveKey(key []byte, keySize int) []byte {
	hash := sha256.Sum256(key)
	return hash[:keySize]
}
