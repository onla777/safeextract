package main

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

var errUnsupportedEntry = errors.New("unsupported archive entry")

// Entry records one extracted archive member.
type Entry struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Size int64  `json:"size"`
}

// Extractor writes archive members below a fixed destination directory.
type Extractor struct {
	Dir string
}

func NewExtractor(dir string) *Extractor {
	return &Extractor{Dir: dir}
}

// Extract reads a tar stream and writes each regular file or directory.
// Any unsafe name or link entry aborts the run before later members are read.
func (e *Extractor) Extract(r io.Reader) ([]Entry, error) {
	tr := tar.NewReader(r)
	entries := make([]Entry, 0, 16)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		rel, err := sanitizePath(hdr.Name)
		if err != nil {
			return nil, fmt.Errorf("%q: %w", hdr.Name, err)
		}
		target := filepath.Join(e.Dir, filepath.FromSlash(rel))
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return nil, err
			}
			entries = append(entries, Entry{Name: rel, Type: "dir"})
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return nil, err
			}
			written, err := writeEntry(target, tr, hdr.Size)
			if err != nil {
				return nil, err
			}
			entries = append(entries, Entry{Name: rel, Type: "file", Size: written})
		default:
			return nil, fmt.Errorf("%q: %w", hdr.Name, errUnsupportedEntry)
		}
	}
	return entries, nil
}

func writeEntry(target string, r io.Reader, size int64) (int64, error) {
	f, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	n, err := io.Copy(f, io.LimitReader(r, size))
	if err != nil {
		return n, err
	}
	if n != size {
		return n, fmt.Errorf("short write: %d of %d bytes", n, size)
	}
	return n, nil
}
