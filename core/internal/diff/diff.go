package diff

import (
	"reflect"

	"guitarpro-vcs/core/internal/ast"
)

func DiffScores(oldScore, newScore *ast.Score) *ScoreDiff {
	if oldScore == nil {
		oldScore = &ast.Score{}
	}
	if newScore == nil {
		newScore = &ast.Score{}
	}

	report := &ScoreDiff{
		OldASTHash:       oldScore.ASTHash,
		NewASTHash:       newScore.ASTHash,
		Changed:          oldScore.ASTHash != newScore.ASTHash,
		TitleChanged:     oldScore.Title != newScore.Title,
		OldTitle:         oldScore.Title,
		NewTitle:         newScore.Title,
		MasterBarChanges: diffMasterBars(oldScore.MasterBars, newScore.MasterBars),
		AddedTracks:      make([]string, 0),
		RemovedTracks:    make([]string, 0),
		TrackDiffs:       make([]TrackDiff, 0),
	}

	oldByKey := make(map[string]ast.Track, len(oldScore.Tracks))
	for _, tr := range oldScore.Tracks {
		oldByKey[tr.TrackKey] = tr
	}

	newByKey := make(map[string]ast.Track, len(newScore.Tracks))
	for _, tr := range newScore.Tracks {
		newByKey[tr.TrackKey] = tr
		if _, existed := oldByKey[tr.TrackKey]; !existed {
			report.AddedTracks = append(report.AddedTracks, tr.TrackKey)
		}
	}

	for _, tr := range oldScore.Tracks {
		if _, stillPresent := newByKey[tr.TrackKey]; !stillPresent {
			report.RemovedTracks = append(report.RemovedTracks, tr.TrackKey)
		}
	}

	for _, oldTr := range oldScore.Tracks {
		newTr, ok := newByKey[oldTr.TrackKey]
		if !ok {
			continue
		}
		if td, modified := diffTrack(oldTr, newTr); modified {
			report.TrackDiffs = append(report.TrackDiffs, td)
		}
	}

	return report
}

func diffMasterBars(oldMB, newMB []ast.MasterBar) []MasterBarChange {
	changes := make([]MasterBarChange, 0)
	maxLen := len(oldMB)
	if len(newMB) > maxLen {
		maxLen = len(newMB)
	}

	for i := 0; i < maxLen; i++ {
		hasOld := i < len(oldMB)
		hasNew := i < len(newMB)

		switch {
		case !hasOld && hasNew:
			n := newMB[i]
			changes = append(changes, MasterBarChange{BarIndex: i, New: &n, Kind: "added"})
		case hasOld && !hasNew:
			o := oldMB[i]
			changes = append(changes, MasterBarChange{BarIndex: i, Old: &o, Kind: "removed"})
		case !reflect.DeepEqual(oldMB[i], newMB[i]):
			o, n := oldMB[i], newMB[i]
			changes = append(changes, MasterBarChange{BarIndex: i, Old: &o, New: &n, Kind: "modified"})
		}
	}

	return changes
}

func diffTrack(oldTr, newTr ast.Track) (TrackDiff, bool) {
	tuningChanged := !reflect.DeepEqual(oldTr.TuningMIDI, newTr.TuningMIDI)
	capoChanged := oldTr.Capo != newTr.Capo
	hashChanged := oldTr.TrackHash != newTr.TrackHash

	if !tuningChanged && !capoChanged && !hashChanged {
		return TrackDiff{}, false
	}

	return TrackDiff{
		TrackKey:      newTr.TrackKey,
		Name:          newTr.Name,
		OldTrackHash:  oldTr.TrackHash,
		NewTrackHash:  newTr.TrackHash,
		TuningChanged: tuningChanged,
		CapoChanged:   capoChanged,
		BarDiffs:      diffBars(oldTr.Bars, newTr.Bars),
	}, true
}

func diffBars(oldBars, newBars []ast.Bar) []BarDiff {
	diffs := make([]BarDiff, 0)
	maxLen := len(oldBars)
	if len(newBars) > maxLen {
		maxLen = len(newBars)
	}

	for i := 0; i < maxLen; i++ {
		hasOld := i < len(oldBars)
		hasNew := i < len(newBars)

		switch {
		case !hasOld && hasNew:
			diffs = append(diffs, BarDiff{
				BarIndex:   i,
				NewBarHash: newBars[i].BarHash,
				Kind:       "added",
			})
		case hasOld && !hasNew:
			diffs = append(diffs, BarDiff{
				BarIndex:   i,
				OldBarHash: oldBars[i].BarHash,
				Kind:       "removed",
			})
		case oldBars[i].BarHash != newBars[i].BarHash:
			diffs = append(diffs, BarDiff{
				BarIndex:   i,
				OldBarHash: oldBars[i].BarHash,
				NewBarHash: newBars[i].BarHash,
				Kind:       "modified",
			})
		}
	}

	return diffs
}
