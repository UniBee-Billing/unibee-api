package oss

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSecurityPublicImageAllowlistMatchesInternalExtensions(t *testing.T) {
	for _, name := range []string{"users.csv", "users.xlsx", "backup.sql", "logo.png.exe"} {
		require.False(t, IsPublicImageFileName(name), name)
	}
	for _, name := range []string{"logo.png", "logo.SVG", "brand.webp"} {
		require.True(t, IsPublicImageFileName(name), name)
	}
}
