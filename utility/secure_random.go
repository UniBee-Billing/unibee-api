package utility

import (
	"crypto/rand"
	"fmt"
)

// GenerateSecureRandomAlphanumeric preserves the credential alphabet and length.
// Rejection sampling avoids bias when mapping random bytes to 62 characters.
func GenerateSecureRandomAlphanumeric(length int) string {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	const limit = 256 - 256%len(alphabet)
	var buffer [128]byte
	for written := 0; written < length; {
		if _, err := rand.Read(buffer[:]); err != nil {
			panic(fmt.Errorf("generate secure random credential: %w", err))
		}
		for _, value := range buffer {
			if int(value) >= limit {
				continue
			}
			result[written] = alphabet[int(value)%len(alphabet)]
			written++
			if written == length {
				break
			}
		}
	}
	return string(result)
}
