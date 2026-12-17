package main

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func tarBytes(t *testing.T, build func(*tar.Writer)) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	build(tw)
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar writer: %v", err)
	}
	return buf.Bytes()
}

func addFile(tw *tar.Writer, name, body string) error {
	hdr := &tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg}
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	_, err := tw.Write([]byte(body))
	return err
}

func TestSanitizePathRejectsUnsafeNames(t *testing.T) {
	cases := []string{"../escape", "/etc/passwd", "a/../../b", "", "C:/ssh/config"}
	for _, name := range cases {
		if _, err := sanitizePath(name); !errors.Is(err, errUnsafePath) {
			t.Fatalf("sanitizePath(%q) = %v, want errUnsafePath", name, err)
		}
	}
}

func TestSanitizePathAllowsNestedNames(t *testing.T) {
	got, err := sanitizePath("etc/ssh/sshd_config")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "etc/ssh/sshd_config" {
		t.Fatalf("got %q", got)
	}
}

func TestExtractWritesRegularFiles(t *testing.T) {
	dir := t.TempDir()
	data := tarBytes(t, func(tw *tar.Writer) {
		if err := addFile(tw, "etc/ssh/sshd_config", "PermitRootLogin no\n"); err != nil {
			t.Fatalf("add file: %v", err)
		}
	})
	entries, err := NewExtractor(dir).Extract(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if len(entries) != 1 || entries[0].Type != "file" {
		t.Fatalf("unexpected entries: %+v", entries)
	}
	body, err := os.ReadFile(filepath.Join(dir, "etc", "ssh", "sshd_config"))
	if err != nil {
		t.Fatalf("read extracted file: %v", err)
	}
	if string(body) != "PermitRootLogin no\n" {
		t.Fatalf("unexpected body %q", string(body))
	}
}

func TestExtractRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	data := tarBytes(t, func(tw *tar.Writer) {
		if err := addFile(tw, "../escape.txt", "nope"); err != nil {
			t.Fatalf("add file: %v", err)
		}
	})
	if _, err := NewExtractor(dir).Extract(bytes.NewReader(data)); !errors.Is(err, errUnsafePath) {
		t.Fatalf("got %v, want errUnsafePath", err)
	}
}

func TestExtractRejectsLinkEntries(t *testing.T) {
	dir := t.TempDir()
	data := tarBytes(t, func(tw *tar.Writer) {
		hdr := &tar.Header{Name: "keys/link", Mode: 0o777, Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("write header: %v", err)
		}
	})
	if _, err := NewExtractor(dir).Extract(bytes.NewReader(data)); !errors.Is(err, errUnsupportedEntry) {
		t.Fatalf("got %v, want errUnsupportedEntry", err)
	}
}

func TestBuildReportCounts(t *testing.T) {
	entries := []Entry{{Name: "a", Type: "file", Size: 3}, {Name: "b", Type: "dir"}}
	rep := BuildReport("out", entries)
	if rep.Files != 1 || rep.Dirs != 1 || rep.Bytes != 3 {
		t.Fatalf("unexpected report: %+v", rep)
	}
}

func TestWriteReportJSON(t *testing.T) {
	rep := BuildReport("out", []Entry{{Name: "a", Type: "file", Size: 5}})
	var buf bytes.Buffer
	if err := WriteReport(&buf, rep); err != nil {
		t.Fatalf("write report: %v", err)
	}
	var decoded Report
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if decoded.Target != "out" || len(decoded.Entries) != 1 {
		t.Fatalf("unexpected decoded report: %+v", decoded)
	}
}
