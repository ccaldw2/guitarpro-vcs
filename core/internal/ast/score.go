package ast

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

type TimeSignature struct {
	Numerator   int `json:"numerator"`
	Denominator int `json:"denominator"`
}

type MasterBar struct {
	BarIndex      int           `json:"barIndex"`
	TimeSignature TimeSignature `json:"timeSignature"`
	TempoBPM      int           `json:"tempoBpm,omitempty"`
	SectionMarker string        `json:"sectionMarker,omitempty"`
}

type Note struct {
	String     int      `json:"string"`
	Fret       int      `json:"fret"`
	MIDI       int      `json:"midi"`
	Tied       bool     `json:"tied"`
	Techniques []string `json:"techniques"`
}

type Beat struct {
	TickOffset    int    `json:"tickOffset"`
	DurationTicks int    `json:"durationTicks"`
	IsRest        bool   `json:"isRest"`
	Notes         []Note `json:"notes"`
}

type Voice struct {
	VoiceIndex int    `json:"voiceIndex"`
	Beats      []Beat `json:"beats"`
}

type Bar struct {
	BarIndex int     `json:"barIndex"`
	BarHash  string  `json:"barHash"`
	Voices   []Voice `json:"voices"`
}

type Score struct {
	SchemaVersion int         `json:"schemaVersion"`
	Title         string      `json:"title"`
	Tracks        []Track     `json:"tracks"`
	MasterBars    []MasterBar `json:"masterBars"`
	ASTHash       string      `json:"astHash"`
}

type Track struct {
	TrackKey   string `json:"trackKey"`
	Name       string `json:"name"`
	TuningMIDI []int  `json:"tuningMidi"`
	Capo       int    `json:"capo"`
	TrackHash  string `json:"trackHash"`
	Bars       []Bar  `json:"bars"`
}

func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// ComputeHash relies on Go's encoding/json producing deterministic field order for structs.
func ComputeHash(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return SHA256Hex(b), nil
}
