package main

import (
	"encoding/json"
	"fmt"
	"os"

	"guitarpro-vcs/core/internal/archive"
	"guitarpro-vcs/core/internal/ast"
	"guitarpro-vcs/core/internal/diff"
	"guitarpro-vcs/core/internal/parser"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: gpcore <inspect|diff> <args>")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "inspect":
		extracted, score := loadScore(os.Args[2])
		out := map[string]any{
			"blobSha256": extracted.BlobSHA256,
			"xmlBytes":   len(extracted.GPIFXML),
			"score":      score,
		}
		writeJSON(out)

	case "diff":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "usage: gpcore diff <old.gp> <new.gp>")
			os.Exit(1)
		}
		_, oldScore := loadScore(os.Args[2])
		_, newScore := loadScore(os.Args[3])
		writeJSON(diff.DiffScores(oldScore, newScore))

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}

func loadScore(path string) (*archive.ExtractedScore, *ast.Score) {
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

	score, err := parser.ParseGPIF(extracted.GPIFXML)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	return extracted, score
}

func writeJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
