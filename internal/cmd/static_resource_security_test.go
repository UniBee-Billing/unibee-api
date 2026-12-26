package cmd

import (
	"github.com/stretchr/testify/require"
	"path/filepath"
	"testing"
)

func TestSecurityEmbeddedPathRejectsTraversal(t *testing.T) {
	for _, path := range []string{"/embedded/../../config.yaml", "/config.yaml", "/embedded/..\\config.yaml", "/embedded/file\x00.png"} {
		_, ok := safeEmbeddedResourcePath("resource", path)
		require.False(t, ok, path)
	}
	got, ok := safeEmbeddedResourcePath("resource", "/embedded/static/logo.png")
	require.True(t, ok)
	require.Equal(t, filepath.ToSlash(filepath.Join("resource", "embedded/static/logo.png")), got)
}
