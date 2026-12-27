package store

import (
	"time"
)

type ScoreRecord struct {
	BlobSHA256 string
	XMLSHA256  string
	GPRelPath  string
	XMLRelPath string
	GPBytes    int64
	XMLBytes   int64
	ScoreJSON  string
	CreatedAt  time.Time
}

type Revision struct {
	ID         string
	BlobSHA256 string
	ParentID   *string
	Message    string
	Author     string
	CreatedAt  time.Time
}

type Branch struct {
	Name           string
	HeadRevisionID string
	UpdatedAt      time.Time
}
