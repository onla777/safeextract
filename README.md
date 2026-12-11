# safeextract

Safe tar extractor that rejects absolute paths, parent traversal, and link entries before writing anything to disk.

```sh
go run . bundle.tar --dir out/
```

Every entry name is cleaned and checked against the destination root; a rejection aborts the run with a non-zero exit code. Passing `--report out.json` writes a JSON summary of the extracted entries.

Limits: symlink and hardlink entries are refused, existing files are overwritten, and the archive is read sequentially from a file path.

Tests: `go test ./...`
