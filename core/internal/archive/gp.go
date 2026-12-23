package archive

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"strings"

	"guitarpro-vcs/core/internal/ast"
)

const MaxArchiveBytes = 25 * 1024 * 1024

type ExtractedScore struct {
	BlobSHA256 string
	GPIFXML    []byte
}

func ExtractGPIF(gpBytes []byte) (*ExtractedScore, error) {
	if len(gpBytes) == 0 || len(gpBytes) > MaxArchiveBytes {
		return nil, errors.New("invalid or oversized .gp archive")
	}

	zr, err := zip.NewReader(bytes.NewReader(gpBytes), int64(len(gpBytes)))
	if err != nil {
		return nil, errors.New("unsupported or non-ZIP .gp container")
	}

	for _, f := range zr.File {
		if strings.EqualFold(f.Name, "Content/score.gpif") {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()

			xmlBytes, err := io.ReadAll(io.LimitReader(rc, MaxArchiveBytes))
			if err != nil {
				return nil, err
			}

			return &ExtractedScore{
				BlobSHA256: ast.SHA256Hex(gpBytes),
				GPIFXML:    xmlBytes,
			}, nil
		}
	}

	return nil, errors.New("missing Content/score.gpif inside archive")
}
