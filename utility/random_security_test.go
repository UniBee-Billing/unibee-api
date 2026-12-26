package utility

import (
	"github.com/stretchr/testify/require"
	"sync"
	"testing"
)

// The previous shared math/rand.Source raced under simultaneous OTP requests.
func TestSecurityConcurrentOTPGeneration(t *testing.T) {
	var workers sync.WaitGroup
	generated := make(chan string, 128)
	for i := 0; i < 128; i++ {
		workers.Add(1)
		go func() { defer workers.Done(); generated <- GenerateRandomCode(32) }()
	}
	workers.Wait()
	close(generated)
	seen := map[string]bool{}
	for code := range generated {
		require.Len(t, code, 32)
		require.False(t, seen[code])
		seen[code] = true
	}
}
