package main

import (
	"errors"
	"path"
	"strings"
)

var errUnsafePath = errors.New("unsafe archive path")

// sanitizePath normalizes an archive entry name and rejects anything that
// could escape the extraction root: absolute names, parent traversal and
// Windows-style volume prefixes.
func sanitizePath(name string) (string, error) {
	cleaned := path.Clean(strings.ReplaceAll(name, "\\", "/"))
	if cleaned == "." || cleaned == ".." {
		return "", errUnsafePath
	}
	if strings.HasPrefix(cleaned, "/") || strings.HasPrefix(cleaned, "../") {
		return "", errUnsafePath
	}
	if len(cleaned) >= 2 && cleaned[1] == ':' {
		return "", errUnsafePath
	}
	return cleaned, nil
}
