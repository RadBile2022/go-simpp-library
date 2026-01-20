package utils

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/blake2b"
)

func ComputeSHA256(data []byte) string {
	hash := sha256.New()
	hash.Write(data)
	return hex.EncodeToString(hash.Sum(nil))
}

func HashStruct[T any](s T) string {
	var buf bytes.Buffer
	gob.NewEncoder(&buf).Encode(s)
	return HashBytes(buf.Bytes())
}

func HashBytes(b []byte) string {
	h := sha256.New()
	h.Write(b)
	return fmt.Sprintf("%x", h.Sum(nil))
}

func HashString(s string) string {
	return HashBytes([]byte(s))
}

func HashBLAKE2b(data []byte) (string, error) {
	hasher, err := blake2b.New256(nil)
	if err != nil {
		return "", err
	}
	hasher.Write(data)
	hash := hasher.Sum(nil)
	return hex.EncodeToString(hash), nil
}
