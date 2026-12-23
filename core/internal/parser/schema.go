package parser

import (
	"encoding/xml"
	"guitarpro-vcs/core/internal/ast"
)

type gpifDoc struct {
	XMLName     xml.Name        `xml:"GPIF"`
	Score       gpifScore       `xml:"Score"`
	MasterTrack gpifMasterTrack `xml:"MasterTrack"`
	Tracks      gpifTracks      `xml:"Tracks"`
	MasterBars  gpifMasterBars  `xml:"MasterBars"`
	Bars        gpifBars        `xml:"Bars"`
	Voices      gpifVoices      `xml:"Voices"`
	Beats       gpifBeats       `xml:"Beats"`
	Notes       gpifNotes       `xml:"Notes"`
	Rhythms     gpifRhythms     `xml:"Rhythms"`
}

type gpifScore struct {
	Title string `xml:"Title"`
}

type gpifMasterTrack struct {
	Automations struct {
		Automation []struct {
			Type  string `xml:"Type"`
			Value string `xml:"Value"`
		} `xml:"Automation"`
	} `xml:"Automations"`
}

type gpifMasterBars struct {
	Items []gpifMasterBar `xml:"MasterBar"`
}

type gpifMasterBar struct {
	Time    string `xml:"Time"`
	Tempo   string `xml:"Tempo"`
	Bars    string `xml:"Bars"`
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
	Number  string `xml:"Number"`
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

type gpifVoices struct {
	Items []gpifVoice `xml:"Voice"`
}

type gpifVoice struct {
	ID    string `xml:"id,attr"`
	Beats string `xml:"Beats"`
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
