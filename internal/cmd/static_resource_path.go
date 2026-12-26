package cmd

import (
	"path"
	"path/filepath"
	"strings"
)

func safeEmbeddedResourcePath(root string, urlPath string) (string, bool) {
	root = strings.TrimSpace(root)
	if len(root) == 0 || strings.ContainsRune(urlPath, 0) || strings.Contains(urlPath, "\\") {
		return "", false
	}
	cleanPath := path.Clean("/" + strings.TrimLeft(urlPath, "/"))
	if !strings.HasPrefix(cleanPath, "/embedded/") {
		return "", false
	}
	return filepath.ToSlash(filepath.Join(root, strings.TrimLeft(cleanPath, "/"))), true
}
