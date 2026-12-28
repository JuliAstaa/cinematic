package model

import "time"

type Subtitle struct {
	ID       string    `json:"id"`
	MovieID  string    `json:"movieId"`
	Language string    `json:"language"` // BCP 47, such as "id" or "pt-BR"
	Filename string    `json:"filename"`
	OnlineID string    `json:"onlineId"` // empty when uploaded
	AddedAt  time.Time `json:"addedAt"`
}

// SubtitleEntry adds the name of the language in English.
type SubtitleEntry struct {
	Subtitle
	Label string `json:"label"`
}

// Cue is one piece of dialogue. Text is plain, with line breaks.
type Cue struct {
	Start float64 `json:"start"` // seconds
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}

// FilmMatch is the film an online search was made for.
type FilmMatch struct {
	IMDbID string `json:"imdbId"`
	Title  string `json:"title"`
	Year   int    `json:"year"`
}

type OnlineSubtitle struct {
	ID       string `json:"id"`
	Language string `json:"language"`
	Label    string `json:"label"`
	Release  string `json:"release"` // the copy of the film it was timed for
}

type SubtitleSearch struct {
	Film    *FilmMatch       `json:"film"` // null when the film was not recognised
	Results []OnlineSubtitle `json:"results"`
}
