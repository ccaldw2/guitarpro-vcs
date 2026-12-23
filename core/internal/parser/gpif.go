package parser

import (
	"encoding/xml"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"guitarpro-vcs/core/internal/ast"
)

const ppqn = 960

type gpifDoc struct {
	XMLName    xml.Name       `xml:"GPIF"`
	Score      gpifScore      `xml:"Score"`
	MasterBars gpifMasterBars `xml:"MasterBars"`
	Tracks     gpifTracks     `xml:"Tracks"`
	Rhythms    gpifRhythms    `xml:"Rhythms"`
	Bars       gpifBars       `xml:"Bars"`
	Beats      gpifBeats      `xml:"Beats"`
	Notes      gpifNotes      `xml:"Notes"`
}

type gpifScore struct {
	Title string `xml:"Title"`
}

type gpifMasterBars struct {
	Items []gpifMasterBar `xml:"MasterBar"`
}

type gpifMasterBar struct {
	Time    string `xml:"Time"`
	Tempo   string `xml:"Tempo"`
	Section struct {
		Title string `xml:"Title"`
		Text  string `xml:"Text"`
	} `xml:"Section"`
}

type gpifTracks struct {
	Items []gpifTrack `xml:"Track"`
}

type gpifTrack struct {
	ID         string         `xml:"id,attr"`
	Name       string         `xml:"Name"`
	Capo       int            `xml:"Capo"`
	Properties gpifProperties `xml:"Properties"`
	Staves     struct {
		Staff []struct {
			Bars string `xml:"Bars"`
		} `xml:"Staff"`
	} `xml:"Staves"`
}

type gpifProperties struct {
	Items []gpifProperty `xml:"Property"`
}

type gpifProperty struct {
	Name    string `xml:"name,attr"`
	Pitches string `xml:"Pitches"`
	String  string `xml:"String"`
	Fret    string `xml:"Fret"`
}

type gpifRhythms struct {
	Items []gpifRhythm `xml:"Rhythm"`
}

type gpifRhythm struct {
	ID              string `xml:"id,attr"`
	NoteValue       string `xml:"NoteValue"`
	AugmentationDot *struct {
		Count int `xml:"count,attr"`
	} `xml:"AugmentationDot"`
	PrimaryTuplet *struct {
		Num int `xml:"num,attr"`
		Den int `xml:"den,attr"`
	} `xml:"PrimaryTuplet"`
}

type gpifBars struct {
	Items []gpifBar `xml:"Bar"`
}

type gpifBar struct {
	ID     string `xml:"id,attr"`
	Voices string `xml:"Voices"`
}

type gpifBeats struct {
	Items []gpifBeat `xml:"Beat"`
}

type gpifBeat struct {
	ID     string `xml:"id,attr"`
	Rhythm struct {
		Ref string `xml:"ref,attr"`
	} `xml:"Rhythm"`
	Notes      string         `xml:"Notes"`
	Properties gpifProperties `xml:"Properties"`
}

type gpifNotes struct {
	Items []gpifNote `xml:"Note"`
}

type gpifNote struct {
	ID         string         `xml:"id,attr"`
	Properties gpifProperties `xml:"Properties"`
	Tie        *struct {
		Destination string `xml:"destination,attr"`
	} `xml:"Tie"`
}

type ScorePayload struct {
	SchemaVersion int             `json:"schemaVersion"`
	Title         string          `json:"title"`
	MasterBars    []ast.MasterBar `json:"masterBars"`
	Tracks        []TrackInput    `json:"tracks"`
}

type TrackInput struct {
	TrackKey   string     `json:"trackKey"`
	Name       string     `json:"name"`
	TuningMIDI []int      `json:"tuningMidi"`
	Capo       int        `json:"capo"`
	Bars       []BarInput `json:"bars"`
}

type BarInput struct {
	BarIndex int         `json:"barIndex"`
	Voices   []ast.Voice `json:"voices"`
}

func ParseGPIF(xmlBytes []byte) (*ast.Score, error) {
	if len(xmlBytes) == 0 {
		return nil, errors.New("empty score.gpif xml")
	}

	var doc gpifDoc
	if err := xml.Unmarshal(xmlBytes, &doc); err != nil {
		return nil, fmt.Errorf("failed to parse score.gpif xml: %w", err)
	}

	title := strings.TrimSpace(doc.Score.Title)
	if title == "" {
		title = "Untitled"
	}

	rhythms := make(map[string]gpifRhythm, len(doc.Rhythms.Items))
	for _, r := range doc.Rhythms.Items {
		if r.ID != "" {
			rhythms[r.ID] = r
		}
	}

	barsByID := make(map[string]gpifBar, len(doc.Bars.Items))
	for _, b := range doc.Bars.Items {
		if b.ID != "" {
			barsByID[b.ID] = b
		}
	}

	beatsByID := make(map[string]gpifBeat, len(doc.Beats.Items))
	for _, b := range doc.Beats.Items {
		if b.ID != "" {
			beatsByID[b.ID] = b
		}
	}

	notesByID := make(map[string]gpifNote, len(doc.Notes.Items))
	for _, n := range doc.Notes.Items {
		if n.ID != "" {
			notesByID[n.ID] = n
		}
	}

	masterBars := make([]ast.MasterBar, 0, len(doc.MasterBars.Items))
	for i, mb := range doc.MasterBars.Items {
		num, den := parseTimeSignature(mb.Time)
		tempo := parseTempo(mb.Tempo)
		section := strings.TrimSpace(mb.Section.Title)
		if section == "" {
			section = strings.TrimSpace(mb.Section.Text)
		}

		masterBars = append(masterBars, ast.MasterBar{
			BarIndex:      i,
			TimeSignature: ast.TimeSignature{Numerator: num, Denominator: den},
			TempoBPM:      tempo,
			SectionMarker: section,
		})
	}

	trackInputs := make([]TrackInput, 0, len(doc.Tracks.Items))
	outTracks := make([]ast.Track, 0, len(doc.Tracks.Items))

	for tIdx, tr := range doc.Tracks.Items {
		name := strings.TrimSpace(tr.Name)
		if name == "" {
			name = fmt.Sprintf("Track %d", tIdx+1)
		}
		tuning := parseTuning(tr.Properties.Items)
		trackKey := fmt.Sprintf("%s::%s::%d", strings.ToLower(name), joinInts(tuning), tIdx)

		var barIDs []string
		if len(tr.Staves.Staff) > 0 {
			barIDs = strings.Fields(tr.Staves.Staff[0].Bars)
		}

		barInputs := make([]BarInput, 0, len(barIDs))
		outBars := make([]ast.Bar, 0, len(barIDs))

		for bIdx, barID := range barIDs {
			rawBar, ok := barsByID[barID]
			if !ok {
				continue
			}

			voiceIDs := strings.Fields(rawBar.Voices)
			voices := make([]ast.Voice, 0, len(voiceIDs))

			for vIdx, vID := range voiceIDs {
				beat, hasBeat := beatsByID[vID]
				if !hasBeat {
					continue
				}

				tickOffset := 0
				duration := rhythmToTicks(rhythms[beat.Rhythm.Ref])
				noteIDs := strings.Fields(beat.Notes)
				notes := make([]ast.Note, 0, len(noteIDs))

				for _, nID := range noteIDs {
					n, ok := notesByID[nID]
					if !ok {
						continue
					}
					strNum, fretNum := parseStringFret(n.Properties.Items)
					midi := openStringMIDI(tuning, strNum) + fretNum + tr.Capo
					tied := n.Tie != nil && (n.Tie.Destination == "true" || n.Tie.Destination == "")
					techs := extractTechniques(append(n.Properties.Items, beat.Properties.Items...))

					notes = append(notes, ast.Note{
						String:     strNum,
						Fret:       fretNum,
						MIDI:       midi,
						Tied:       tied,
						Techniques: techs,
					})
				}

				sort.Slice(notes, func(i, j int) bool {
					if notes[i].String != notes[j].String {
						return notes[i].String < notes[j].String
					}
					if notes[i].Fret != notes[j].Fret {
						return notes[i].Fret < notes[j].Fret
					}
					return notes[i].MIDI < notes[j].MIDI
				})

				voices = append(voices, ast.Voice{
					VoiceIndex: vIdx,
					Beats: []ast.Beat{
						{
							TickOffset:    tickOffset,
							DurationTicks: duration,
							IsRest:        len(notes) == 0,
							Notes:         notes,
						},
					},
				})
			}

			bIn := BarInput{
				BarIndex: bIdx,
				Voices:   voices,
			}
			bHash, err := ast.ComputeHash(bIn)
			if err != nil {
				return nil, err
			}

			barInputs = append(barInputs, bIn)
			outBars = append(outBars, ast.Bar{
				BarIndex: bIdx,
				BarHash:  bHash,
				Voices:   voices,
			})
		}

		tIn := TrackInput{
			TrackKey:   trackKey,
			Name:       name,
			TuningMIDI: tuning,
			Capo:       tr.Capo,
			Bars:       barInputs,
		}
		tHash, err := ast.ComputeHash(tIn)
		if err != nil {
			return nil, err
		}

		trackInputs = append(trackInputs, tIn)
		outTracks = append(outTracks, ast.Track{
			TrackKey:   trackKey,
			Name:       name,
			TuningMIDI: tuning,
			Capo:       tr.Capo,
			TrackHash:  tHash,
			Bars:       outBars,
		})
	}

	payload := ScorePayload{
		SchemaVersion: 1,
		Title:         title,
		MasterBars:    masterBars,
		Tracks:        trackInputs,
	}
	astHash, err := ast.ComputeHash(payload)
	if err != nil {
		return nil, err
	}

	return &ast.Score{
		SchemaVersion: 1,
		Title:         title,
		MasterBars:    masterBars,
		Tracks:        outTracks,
		ASTHash:       astHash,
	}, nil
}

func parseTimeSignature(raw string) (int, int) {
	parts := strings.Split(strings.TrimSpace(raw), "/")
	if len(parts) != 2 {
		return 4, 4
	}
	n, errN := strconv.Atoi(strings.TrimSpace(parts[0]))
	d, errD := strconv.Atoi(strings.TrimSpace(parts[1]))
	if errN != nil || errD != nil || n <= 0 || d <= 0 {
		return 4, 4
	}
	return n, d
}

func parseTempo(raw string) int {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0
	}
	if idx := strings.IndexByte(trimmed, '.'); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	val, err := strconv.Atoi(trimmed)
	if err != nil || val <= 0 {
		return 0
	}
	return val
}

func parseTuning(props []gpifProperty) []int {
	for _, p := range props {
		if strings.EqualFold(p.Name, "Tuning") && strings.TrimSpace(p.Pitches) != "" {
			fields := strings.Fields(p.Pitches)
			out := make([]int, 0, len(fields))
			for _, f := range fields {
				v, err := strconv.Atoi(f)
				if err == nil {
					out = append(out, v)
				}
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	return []int{40, 45, 50, 55, 59, 64}
}

func parseStringFret(props []gpifProperty) (int, int) {
	strNum := 1
	fretNum := 0
	for _, p := range props {
		switch strings.ToLower(p.Name) {
		case "string":
			if v, err := strconv.Atoi(strings.TrimSpace(p.String)); err == nil && v > 0 {
				strNum = v
			}
		case "fret":
			if v, err := strconv.Atoi(strings.TrimSpace(p.Fret)); err == nil && v >= 0 {
				fretNum = v
			}
		}
	}
	return strNum, fretNum
}

func openStringMIDI(tuning []int, stringNum int) int {
	if len(tuning) == 0 {
		return 40
	}
	idx := len(tuning) - stringNum
	if idx < 0 {
		idx = 0
	}
	if idx >= len(tuning) {
		idx = len(tuning) - 1
	}
	return tuning[idx]
}

func rhythmToTicks(r gpifRhythm) int {
	var base int
	switch strings.ToLower(strings.TrimSpace(r.NoteValue)) {
	case "whole":
		base = ppqn * 4
	case "half":
		base = ppqn * 2
	case "quarter":
		base = ppqn
	case "eighth":
		base = ppqn / 2
	case "sixteenth":
		base = ppqn / 4
	case "thirtysecond":
		base = ppqn / 8
	default:
		base = ppqn
	}

	total := base
	if r.AugmentationDot != nil && r.AugmentationDot.Count > 0 {
		addend := base / 2
		for i := 0; i < r.AugmentationDot.Count && addend > 0; i++ {
			total += addend
			addend /= 2
		}
	}

	if r.PrimaryTuplet != nil && r.PrimaryTuplet.Num > 0 && r.PrimaryTuplet.Den > 0 {
		if r.PrimaryTuplet.Num != 1 || r.PrimaryTuplet.Den != 1 {
			total = (total * r.PrimaryTuplet.Den) / r.PrimaryTuplet.Num
		}
	}

	return total
}

func extractTechniques(props []gpifProperty) []string {
	set := make(map[string]struct{})
	for _, p := range props {
		n := strings.ToLower(p.Name)
		switch {
		case strings.Contains(n, "palm"):
			set["palm-mute"] = struct{}{}
		case strings.Contains(n, "letring") || strings.Contains(n, "let-ring"):
			set["let-ring"] = struct{}{}
		case strings.Contains(n, "slide"):
			set["slide"] = struct{}{}
		case strings.Contains(n, "bend"):
			set["bend"] = struct{}{}
		case strings.Contains(n, "harmonic"):
			set["harmonic"] = struct{}{}
		case strings.Contains(n, "vibrato"):
			set["vibrato"] = struct{}{}
		case strings.Contains(n, "hammer") || strings.Contains(n, "pull") || strings.Contains(n, "legato"):
			set["legato"] = struct{}{}
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func joinInts(vals []int) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, ",")
}
