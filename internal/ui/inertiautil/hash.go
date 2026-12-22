package inertiautil

import (
	"crypto/sha256"
	"encoding/hex"
)

func Hash(bundle []byte) string {
	sum := sha256.Sum256(bundle)
	return hex.EncodeToString(sum[:8])
}
