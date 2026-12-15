package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "safeextract:", err)
		os.Exit(1)
	}
}

// splitArgs pulls the first non-flag argument out as the archive path so that
// flags may appear before or after it on the command line.
func splitArgs(args []string) (string, []string) {
	for i, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			rest := make([]string, 0, len(args)-1)
			rest = append(rest, args[:i]...)
			rest = append(rest, args[i+1:]...)
			return arg, rest
		}
	}
	return "", args
}

func run(args []string, stdout io.Writer) error {
	archive, rest := splitArgs(args)
	fs := flag.NewFlagSet("safeextract", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("dir", ".", "destination directory")
	reportPath := fs.String("report", "", "write a JSON report to this path")
	if err := fs.Parse(rest); err != nil {
		return err
	}
	if archive == "" {
		return fmt.Errorf("usage: safeextract <archive.tar> [--dir DIR] [--report FILE]")
	}
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	entries, err := NewExtractor(*dir).Extract(f)
	if err != nil {
		return err
	}
	if *reportPath != "" {
		out, err := os.Create(*reportPath)
		if err != nil {
			return err
		}
		defer out.Close()
		if err := WriteReport(out, BuildReport(*dir, entries)); err != nil {
			return err
		}
	}
	fmt.Fprintf(stdout, "extracted %d entries into %s\n", len(entries), *dir)
	return nil
}
