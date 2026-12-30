package password

import (
	"crypto/sha256"
	"encoding/hex"
)

func decodeLegacyHash(encodedHash string) ([]byte, bool) {
	if len(encodedHash) != sha256.Size*2 {
		return nil, false
	}
	decodedHash, err := hex.DecodeString(encodedHash)
	return decodedHash, err == nil
}
