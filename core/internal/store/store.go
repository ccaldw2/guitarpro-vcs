package store

import (
	"context"
	"errors"
)

var (
	ErrNotFound     = errors.New("store: not found")
	ErrConflict     = errors.New("store: conflict")
	ErrNonFastFwd   = errors.New("store: non-fast-forward update requires force")
	ErrInvalidInput = errors.New("store: invalid input")
)

type Store interface {
	PutScore(ctx context.Context, rec ScoreRecord) error
	GetScore(ctx context.Context, blobSHA256 string) (ScoreRecord, error)

	CreateRevision(ctx context.Context, rev Revision, branch string, allowNonFastForward bool) (Revision, error)
	GetRevision(ctx context.Context, id string) (Revision, error)
	ListRevisions(ctx context.Context, branch string, limit int) ([]Revision, error)

	SetBranch(ctx context.Context, name, targetRevID string, force bool) (Branch, error)
	GetBranch(ctx context.Context, name string) (Branch, error)
	ListBranches(ctx context.Context) ([]Branch, error)

	Close() error
}
