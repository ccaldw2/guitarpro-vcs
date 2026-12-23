package main

import (
	"encoding/json"
	"fmt"
	"os"

	"guitarpro-vcs/core/internal/archive"
	"guitarpro-vcs/core/internal/ast"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: gpcore inspect <file.gp>")
		os.Exit(1)
	}

	cmd, path := os.Args[1], os.Args[2]
	if cmd != "inspect" {
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		os.Exit(1)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	extracted, err := archive.ExtractGPIF(raw)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// TODO: replace placeholder with full XML ->  mapper
	score := ast.Score{
		SchemaVersion: 1,
		Title:         "Untitled",
		Tracks:        []ast.Track{},
	}
	h, _ := ast.ComputeHash(score)
	score.ASTHash = h

	out := map[string]any{
		"blobSha256": extracted.BlobSHA256,
		"xmlBytes":   len(extracted.GPIFXML),
		"score":      score,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(out)
}
