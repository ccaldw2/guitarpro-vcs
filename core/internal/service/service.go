package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"guitarpro-vcs/core/internal/archive"
	"guitarpro-vcs/core/internal/parser"
	"guitarpro-vcs/core/internal/store"
)

type Config struct {
	DBPath  string
	DataDir string
}

func ConfigFromEnv() Config {
	dbPath := os.Getenv("GPVCS_DB")
	if dbPath == "" {
		dbPath = filepath.Join(".gpvcs", "gpvcs.db")
	}
	dataDir := os.Getenv("GPVCS_DATA_DIR")
	if dataDir == "" {
		dataDir = filepath.Join(".gpvcs", "objects")
	}
	return Config{DBPath: dbPath, DataDir: dataDir}
}

type Service struct {
	store store.Store
	blobs *store.BlobStore
}

func New(ctx context.Context, cfg Config) (*Service, error) {
	blobs, err := store.NewBlobStore(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	_ = blobs.SweepTemp()

	st, err := store.OpenSQLite(ctx, cfg.DBPath)
	if err != nil {
		return nil, err
	}
	return &Service{store: st, blobs: blobs}, nil
}

func (s *Service) Close() error {
	if s == nil || s.store == nil {
		return nil
	}
	return s.store.Close()
}

type CommitInput struct {
	RevisionID          string
	RawGP               []byte
	Branch              string
	Message             string
	Author              string
	AllowNonFastForward bool
}

func (s *Service) Commit(ctx context.Context, in CommitInput) (store.Revision, store.ScoreRecord, error) {
	if len(in.RawGP) == 0 {
		return store.Revision{}, store.ScoreRecord{}, fmt.Errorf("%w: empty raw gp payload", store.ErrInvalidInput)
	}

	// 1. Write raw .gp blob first.
	blobSHA, gpRelPath, err := s.blobs.Put("gp", ".gp", in.RawGP)
	if err != nil {
		return store.Revision{}, store.ScoreRecord{}, err
	}

	// 2. Extract GPIF XML, write XML blob, and parse score AST/JSON.
	extracted, err := archive.ExtractGPIF(in.RawGP)
	if err != nil {
		return store.Revision{}, store.ScoreRecord{}, fmt.Errorf("service: extract gpif: %w", err)
	}

	xmlSHA, xmlRelPath, err := s.blobs.Put("xml", ".gpif.xml", extracted.GPIFXML)
	if err != nil {
		return store.Revision{}, store.ScoreRecord{}, err
	}

	parsedScore, err := parser.ParseGPIF(extracted.GPIFXML)
	if err != nil {
		return store.Revision{}, store.ScoreRecord{}, fmt.Errorf("service: parse gpif: %w", err)
	}
	scoreJSONBytes, err := json.Marshal(parsedScore)
	if err != nil {
		return store.Revision{}, store.ScoreRecord{}, fmt.Errorf("service: marshal score json: %w", err)
	}

	now := time.Now().UTC()
	rec := store.ScoreRecord{
		BlobSHA256: blobSHA,
		XMLSHA256:  xmlSHA,
		GPRelPath:  gpRelPath,
		XMLRelPath: xmlRelPath,
		GPBytes:    int64(len(in.RawGP)),
		XMLBytes:   int64(len(extracted.GPIFXML)),
		ScoreJSON:  string(scoreJSONBytes),
		CreatedAt:  now,
	}

	// 3. Persist score metadata and create revision + advance branch atomically.
	if err := s.store.PutScore(ctx, rec); err != nil {
		return store.Revision{}, store.ScoreRecord{}, err
	}

	revID := in.RevisionID
	if revID == "" {
		sum := sha256.Sum256([]byte(blobSHA + ":" + now.Format(time.RFC3339Nano)))
		revID = hex.EncodeToString(sum[:12])
	}

	rev, err := s.store.CreateRevision(ctx, store.Revision{
		ID:         revID,
		BlobSHA256: blobSHA,
		Message:    in.Message,
		Author:     in.Author,
		CreatedAt:  now,
	}, in.Branch, in.AllowNonFastForward)
	if err != nil {
		return store.Revision{}, store.ScoreRecord{}, err
	}

	return rev, rec, nil
}

func (s *Service) GetRawGP(ctx context.Context, blobSHA256 string) ([]byte, error) {
	rec, err := s.store.GetScore(ctx, blobSHA256)
	if err != nil {
		return nil, err
	}
	return s.blobs.Get(rec.GPRelPath, rec.BlobSHA256)
}
