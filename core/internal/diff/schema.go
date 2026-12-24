package diff

import "guitarpro-vcs/core/internal/ast"

type ScoreDiff struct {
	OldASTHash       string            `json:"oldAstHash"`
	NewASTHash       string            `json:"newAstHash"`
	Changed          bool              `json:"changed"`
	TitleChanged     bool              `json:"titleChanged"`
	OldTitle         string            `json:"oldTitle"`
	NewTitle         string            `json:"newTitle"`
	MasterBarChanges []MasterBarChange `json:"masterBarChanges"`
	AddedTracks      []string          `json:"addedTracks"`
	RemovedTracks    []string          `json:"removedTracks"`
	TrackDiffs       []TrackDiff       `json:"trackDiffs"`
}

type MasterBarChange struct {
	BarIndex int            `json:"barIndex"`
	Old      *ast.MasterBar `json:"old,omitempty"`
	New      *ast.MasterBar `json:"new,omitempty"`
	Kind     string         `json:"kind"`
}

type TrackDiff struct {
	TrackKey      string    `json:"trackKey"`
	Name          string    `json:"name"`
	OldTrackHash  string    `json:"oldTrackHash"`
	NewTrackHash  string    `json:"newTrackHash"`
	TuningChanged bool      `json:"tuningChanged"`
	CapoChanged   bool      `json:"capoChanged"`
	BarDiffs      []BarDiff `json:"barDiffs"`
}

type BarDiff struct {
	BarIndex   int    `json:"barIndex"`
	OldBarHash string `json:"oldBarHash,omitempty"`
	NewBarHash string `json:"newBarHash,omitempty"`
	Kind       string `json:"kind"`
}
