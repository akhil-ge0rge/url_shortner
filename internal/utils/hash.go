package utils

import (
	"crypto/md5"
	"encoding/hex"
)

func GenerateShortURL(original string) string {
	hasher := md5.New()
	hasher.Write([]byte(original))

	hash := hex.EncodeToString(hasher.Sum(nil))
	return hash[:8]
}
