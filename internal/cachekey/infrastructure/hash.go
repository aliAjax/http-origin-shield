package infrastructure

import (
	"crypto/sha256"
	"encoding/hex"
)

func Digest(key string) string { sum := sha256.Sum256([]byte(key)); return hex.EncodeToString(sum[:8]) }
