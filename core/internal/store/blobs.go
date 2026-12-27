package store

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type BlobStore struct {
	root string
}

func NewBlobStore(root string) (*BlobStore, error) {
	if strings.TrimSpace(root) == "" {
		return nil, fmt.Errorf("%w: empty blob root", ErrInvalidInput)
	}
	for _, sub := range []string{"gp", "xml", "tmp"} {
		if err := os.MkdirAll(filepath.Join(root, sub), 0o755); err != nil {
			return nil, fmt.Errorf("store: mkdir %s: %w", sub, err)
		}
	}
	return &BlobStore{root: root}, nil
}

func (b *BlobStore) RelPath(kind, digest, ext string) (string, error) {
	h := strings.ToLower(strings.TrimSpace(digest))
	if len(h) < 4 {
		return "", fmt.Errorf("%w: invalid sha256 %q", ErrInvalidInput, digest)
	}
	return filepath.ToSlash(filepath.Join(kind, h[:2], h[2:4], h+ext)), nil
}

func (b *BlobStore) Put(kind, ext string, data []byte) (digest string, relPath string, err error) {
	sum := sha256.Sum256(data)
	digest = hex.EncodeToString(sum[:])

	relPath, err = b.RelPath(kind, digest, ext)
	if err != nil {
		return "", "", err
	}
	fullPath := filepath.Join(b.root, filepath.FromSlash(relPath))

	if _, err := os.Stat(fullPath); err == nil {
		return digest, relPath, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", "", fmt.Errorf("store: stat blob: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return "", "", fmt.Errorf("store: mkdir shard: %w", err)
	}

	tmpFile, err := os.CreateTemp(filepath.Join(b.root, "tmp"), "blob-*.part")
	if err != nil {
		return "", "", fmt.Errorf("store: create temp: %w", err)
	}
	tmpName := tmpFile.Name()
	cleanup := func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpName)
	}

	if _, err := tmpFile.Write(data); err != nil {
		cleanup()
		return "", "", fmt.Errorf("store: write temp: %w", err)
	}
	if err := tmpFile.Sync(); err != nil {
		cleanup()
		return "", "", fmt.Errorf("store: sync temp: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpName)
		return "", "", fmt.Errorf("store: close temp: %w", err)
	}

	if err := os.Rename(tmpName, fullPath); err != nil {
		_ = os.Remove(tmpName)
		if _, statErr := os.Stat(fullPath); statErr == nil {
			return digest, relPath, nil
		}
		return "", "", fmt.Errorf("store: rename blob: %w", err)
	}

	return digest, relPath, nil
}

func (b *BlobStore) Get(relPath string, expectedDigest string) ([]byte, error) {
	if strings.TrimSpace(relPath) == "" {
		return nil, fmt.Errorf("%w: empty relPath", ErrInvalidInput)
	}
	cleanRel := filepath.Clean(filepath.FromSlash(relPath))
	cleanRoot := filepath.Clean(b.root)
	fullPath := filepath.Join(cleanRoot, cleanRel)
	if !strings.HasPrefix(fullPath, cleanRoot+string(filepath.Separator)) {
		return nil, fmt.Errorf("%w: path escapes blob root", ErrInvalidInput)
	}

	f, err := os.Open(fullPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: blob %s", ErrNotFound, relPath)
		}
		return nil, fmt.Errorf("store: open blob: %w", err)
	}
	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("store: read blob: %w", err)
	}

	if expectedDigest != "" {
		sum := sha256.Sum256(data)
		actual := hex.EncodeToString(sum[:])
		if !strings.EqualFold(actual, expectedDigest) {
			return nil, fmt.Errorf("%w: checksum mismatch for %s", ErrConflict, relPath)
		}
	}

	return data, nil
}

func (b *BlobStore) SweepTemp() error {
	tmpDir := filepath.Join(b.root, "tmp")
	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("store: read tmp dir: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		_ = os.Remove(filepath.Join(tmpDir, entry.Name()))
	}
	return nil
}
