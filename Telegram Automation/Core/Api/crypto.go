package api

import (
	"crypto/sha512"
	"encoding/base64"
)

func FormatUUID(uuid string) string {
	hasher := sha512.New()
	hasher.Write([]byte(uuid))
	hashedBytes := hasher.Sum(nil)

	encoded := base64.StdEncoding.EncodeToString(hashedBytes)

	return encoded
}
