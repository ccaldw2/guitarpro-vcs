package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

type SQLiteStore struct{ db *sql.DB }

func OpenSQLite(ctx context.Context, path string) (*SQLiteStore, error) {
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, q := range []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA busy_timeout=5000;",
		schemaSQL,
	} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	return &SQLiteStore{db: db}, nil
}

func (s *SQLiteStore) Close() error { return s.db.Close() }

func (s *SQLiteStore) PutScore(ctx context.Context, r ScoreRecord) error {
	ts := nonZeroUTC(r.CreatedAt).Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO scores (blob_sha256, xml_sha256, gp_rel_path, xml_rel_path, gp_bytes, xml_bytes, score_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(blob_sha256) DO UPDATE SET
			xml_sha256=excluded.xml_sha256, gp_rel_path=excluded.gp_rel_path,
			xml_rel_path=excluded.xml_rel_path, gp_bytes=excluded.gp_bytes,
			xml_bytes=excluded.xml_bytes, score_json=excluded.score_json`,
		r.BlobSHA256, r.XMLSHA256, r.GPRelPath, r.XMLRelPath, r.GPBytes, r.XMLBytes, r.ScoreJSON, ts,
	)
	return err
}

func (s *SQLiteStore) GetScore(ctx context.Context, sha string) (ScoreRecord, error) {
	var r ScoreRecord
	var ts string
	err := s.db.QueryRowContext(ctx, `
		SELECT blob_sha256, xml_sha256, gp_rel_path, xml_rel_path, gp_bytes, xml_bytes, score_json, created_at
		FROM scores WHERE blob_sha256 = ?`, sha,
	).Scan(&r.BlobSHA256, &r.XMLSHA256, &r.GPRelPath, &r.XMLRelPath, &r.GPBytes, &r.XMLBytes, &r.ScoreJSON, &ts)
	if errors.Is(err, sql.ErrNoRows) {
		return ScoreRecord{}, fmt.Errorf("%w: %s", ErrNotFound, sha)
	}
	r.CreatedAt, _ = time.Parse(time.RFC3339Nano, ts)
	return r, err
}

func (s *SQLiteStore) CreateRevision(ctx context.Context, rev Revision, branch string, allowNonFF bool) (Revision, error) {
	if strings.TrimSpace(branch) == "" {
		branch = "main"
	}
	ts := nonZeroUTC(rev.CreatedAt).Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Revision{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var head string
	err = tx.QueryRowContext(ctx, `SELECT head_revision_id FROM branches WHERE name = ?`, branch).Scan(&head)
	hasBranch := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Revision{}, err
	}

	parent := rev.ParentID
	if parent == nil && hasBranch {
		p := head
		parent = &p
	}
	if hasBranch && !allowNonFF && (parent == nil || *parent != head) {
		return Revision{}, ErrNonFastFwd
	}

	var parentArg any
	if parent != nil && *parent != "" {
		parentArg = *parent
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO revisions (id, blob_sha256, parent_id, message, author, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		rev.ID, rev.BlobSHA256, parentArg, rev.Message, rev.Author, ts,
	); err != nil {
		return Revision{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO branches (name, head_revision_id, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET head_revision_id=excluded.head_revision_id, updated_at=excluded.updated_at`,
		branch, rev.ID, ts,
	); err != nil {
		return Revision{}, err
	}
	if err := tx.Commit(); err != nil {
		return Revision{}, err
	}
	rev.ParentID = parent
	rev.CreatedAt, _ = time.Parse(time.RFC3339Nano, ts)
	return rev, nil
}

func (s *SQLiteStore) GetRevision(ctx context.Context, id string) (Revision, error) {
	var r Revision
	var parent sql.NullString
	var ts string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, blob_sha256, parent_id, message, author, created_at FROM revisions WHERE id = ?`, id,
	).Scan(&r.ID, &r.BlobSHA256, &parent, &r.Message, &r.Author, &ts)
	if errors.Is(err, sql.ErrNoRows) {
		return Revision{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if parent.Valid {
		p := parent.String
		r.ParentID = &p
	}
	r.CreatedAt, _ = time.Parse(time.RFC3339Nano, ts)
	return r, err
}

func (s *SQLiteStore) ListRevisions(ctx context.Context, branch string, limit int) ([]Revision, error) {
	if strings.TrimSpace(branch) == "" {
		branch = "main"
	}
	var head string
	if err := s.db.QueryRowContext(ctx, `SELECT head_revision_id FROM branches WHERE name = ?`, branch).Scan(&head); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, branch)
		}
		return nil, err
	}
	q := `
		WITH RECURSIVE c(id, blob_sha256, parent_id, message, author, created_at, d) AS (
			SELECT id, blob_sha256, parent_id, message, author, created_at, 0 FROM revisions WHERE id = ?
			UNION ALL
			SELECT r.id, r.blob_sha256, r.parent_id, r.message, r.author, r.created_at, c.d+1
			FROM revisions r JOIN c ON r.id = c.parent_id
		)
		SELECT id, blob_sha256, parent_id, message, author, created_at FROM c ORDER BY d ASC`
	args := []any{head}
	if limit > 0 {
		q += " LIMIT ?"
		args = append(args, limit)
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []Revision
	for rows.Next() {
		var r Revision
		var parent sql.NullString
		var ts string
		if err := rows.Scan(&r.ID, &r.BlobSHA256, &parent, &r.Message, &r.Author, &ts); err != nil {
			return nil, err
		}
		if parent.Valid {
			p := parent.String
			r.ParentID = &p
		}
		r.CreatedAt, _ = time.Parse(time.RFC3339Nano, ts)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) SetBranch(ctx context.Context, name, targetRevID string, _ bool) (Branch, error) {
	ts := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO branches (name, head_revision_id, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET head_revision_id=excluded.head_revision_id, updated_at=excluded.updated_at`,
		name, targetRevID, ts,
	); err != nil {
		return Branch{}, err
	}
	return s.GetBranch(ctx, name)
}

func (s *SQLiteStore) GetBranch(ctx context.Context, name string) (Branch, error) {
	var b Branch
	var ts string
	err := s.db.QueryRowContext(ctx, `SELECT name, head_revision_id, updated_at FROM branches WHERE name = ?`, name).
		Scan(&b.Name, &b.HeadRevisionID, &ts)
	if errors.Is(err, sql.ErrNoRows) {
		return Branch{}, fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	b.UpdatedAt, _ = time.Parse(time.RFC3339Nano, ts)
	return b, err
}

func (s *SQLiteStore) ListBranches(ctx context.Context) ([]Branch, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name, head_revision_id, updated_at FROM branches ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Branch
	for rows.Next() {
		var b Branch
		var ts string
		if err := rows.Scan(&b.Name, &b.HeadRevisionID, &ts); err != nil {
			return nil, err
		}
		b.UpdatedAt, _ = time.Parse(time.RFC3339Nano, ts)
		out = append(out, b)
	}
	return out, rows.Err()
}

func nonZeroUTC(t time.Time) time.Time {
	if t.IsZero() {
		return time.Now().UTC()
	}
	return t.UTC()
}
