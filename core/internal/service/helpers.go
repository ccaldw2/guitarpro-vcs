package service

import (
	"context"
	"errors"
	"fmt"
	"guitarpro-vcs/core/internal/store"
	"strings"
)

func normalizeBranch(branch string) string {
	b := strings.TrimSpace(branch)
	if b == "" {
		return "main"
	}
	return b
}

func (s *Service) GetScore(ctx context.Context, blobSHA256 string) (store.ScoreRecord, error) {
	if strings.TrimSpace(blobSHA256) == "" {
		return store.ScoreRecord{}, fmt.Errorf("%w: empty blob sha256", store.ErrInvalidInput)
	}
	return s.store.GetScore(ctx, blobSHA256)
}

func (s *Service) GetXML(ctx context.Context, blobSHA256 string) ([]byte, error) {
	rec, err := s.GetScore(ctx, blobSHA256)
	if err != nil {
		return nil, err
	}
	return s.blobs.Get(rec.XMLRelPath, rec.XMLSHA256)
}

// Adjust ListRevisions / ListBranches / SetBranch to match your store.Store methods.
func (s *Service) ListRevisions(ctx context.Context, branch string, limit int) ([]store.Revision, error) {
	return s.store.ListRevisions(ctx, normalizeBranch(branch), limit)
}

func (s *Service) ListBranches(ctx context.Context) ([]store.Branch, error) {
	return s.store.ListBranches(ctx)
}

func (s *Service) SetBranch(ctx context.Context, branch, targetRevID string, allowNonFastForward bool) (store.Branch, error) {
	name := normalizeBranch(branch)
	if strings.TrimSpace(targetRevID) == "" {
		return store.Branch{}, fmt.Errorf("%w: empty target revision id", store.ErrInvalidInput)
	}
	return s.store.SetBranch(ctx, name, targetRevID, allowNonFastForward)
}

type CheckoutResult struct {
	Branch   string
	Revision store.Revision
	Score    store.ScoreRecord
	RawGP    []byte
}

// Checkout resolves a branch (or revision ID) and loads the verified .gp archive.
func (s *Service) Checkout(ctx context.Context, branchOrRev string) (CheckoutResult, error) {
	ref := strings.TrimSpace(branchOrRev)
	if ref == "" {
		ref = "main"
	}

	var (
		rev store.Revision
		err error
	)
	if br, brErr := s.store.GetBranch(ctx, ref); brErr == nil {
		rev, err = s.store.GetRevision(ctx, br.HeadRevisionID)
	} else if errors.Is(brErr, store.ErrNotFound) {
		rev, err = s.store.GetRevision(ctx, ref)
	} else {
		return CheckoutResult{}, brErr
	}
	if err != nil {
		return CheckoutResult{}, err
	}

	rec, err := s.store.GetScore(ctx, rev.BlobSHA256)
	if err != nil {
		return CheckoutResult{}, err
	}

	rawGP, err := s.blobs.Get(rec.GPRelPath, rec.BlobSHA256)
	if err != nil {
		return CheckoutResult{}, err
	}

	return CheckoutResult{
		Branch:   ref,
		Revision: rev,
		Score:    rec,
		RawGP:    rawGP,
	}, nil
}
