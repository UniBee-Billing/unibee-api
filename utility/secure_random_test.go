package utility

import (
	"strings"
	"testing"
)

func TestSecurityBatchSecureRandomFormat(t *testing.T) {
	for _, length := range []int{0, 1, 15, 32, 40, 128, 257} {
		value := GenerateSecureRandomAlphanumeric(length)
		if len(value) != length {
			t.Fatal("length changed")
		}
		for _, c := range value {
			if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789", c) {
				t.Fatal("alphabet changed")
			}
		}
	}
	for _, length := range []int{0, 1, 32, 40} {
		value, err := GenerateRandomOpenApiKey(length)
		if err != nil || len(value) != length {
			t.Fatalf("key format: len=%d err=%v", len(value), err)
		}
		for _, c := range value {
			if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_=", c) {
				t.Fatal("key alphabet changed")
			}
		}
	}
}
