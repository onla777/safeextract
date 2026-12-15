package main

import (
	"encoding/json"
	"io"
)

// Report summarizes one extraction run.
type Report struct {
	Target  string  `json:"target"`
	Files   int     `json:"files"`
	Dirs    int     `json:"dirs"`
	Bytes   int64   `json:"bytes"`
	Entries []Entry `json:"entries"`
}

// BuildReport counts files, directories and written bytes for a run.
func BuildReport(dir string, entries []Entry) Report {
	rep := Report{Target: dir, Entries: entries}
	for _, e := range entries {
		switch e.Type {
		case "file":
			rep.Files++
			rep.Bytes += e.Size
		case "dir":
			rep.Dirs++
		}
	}
	return rep
}

// WriteReport encodes the report as indented JSON.
func WriteReport(w io.Writer, rep Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}
