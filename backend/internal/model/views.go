package model

import "time"

// The types below are read models: entities joined for one screen.

type MovieDetail struct {
	Movie
	Media *MediaFile `json:"media"`
}

type MediaEntry struct {
	MediaFile
	MovieTitle string `json:"movieTitle"`
}

type WatchlistEntry struct {
	WatchlistItem
	Movie Movie `json:"movie"`
}

type ProgressEntry struct {
	WatchProgress
	Completed bool  `json:"completed"`
	Movie     Movie `json:"movie"`
}

type Genre struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type Storage struct {
	UsedBytes     int64 `json:"usedBytes"`
	CapacityBytes int64 `json:"capacityBytes"`
}

type Dashboard struct {
	TotalMovies  int                 `json:"totalMovies"`
	TotalUsers   int                 `json:"totalUsers"`
	TotalRuntime int                 `json:"totalRuntime"` // minutes
	Storage      Storage             `json:"storage"`
	MediaStatus  map[MediaStatus]int `json:"mediaStatus"`
	RecentMovies []MovieDetail       `json:"recentMovies"`
	Activities   []Activity          `json:"activities"`
}

// Track is one selectable subtitle, audio or quality option.
type Track struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Language string `json:"language,omitempty"` // stored subtitles only
}

type StreamSource struct {
	Type string `json:"type"` // demo | direct
	URL  string `json:"url"`
	// ConvertedURL is set when smaller versions can be made. A player adds
	// /{player}/{quality}/index.m3u8, where player is an ID it makes up for itself.
	ConvertedURL string `json:"convertedUrl,omitempty"`
}

// Playback is everything the player needs to start. The client picks an engine
// from Source.Type, so other kinds of source do not change this contract.
type Playback struct {
	Movie          Movie        `json:"movie"`
	Source         StreamSource `json:"source"`
	Duration       float64      `json:"duration"`       // seconds
	ResumePosition float64      `json:"resumePosition"` // seconds; 0 when starting fresh
	Subtitles      []Track      `json:"subtitles"`
	AudioTracks    []Track      `json:"audioTracks"`
	Qualities      []Track      `json:"qualities"`
}

// MetadataResult is a match from an external film database.
type MetadataResult struct {
	ExternalID    int      `json:"externalId"`
	Title         string   `json:"title"`
	OriginalTitle string   `json:"originalTitle"`
	Overview      string   `json:"overview"`
	ReleaseYear   int      `json:"releaseYear"`
	Runtime       int      `json:"runtime"`
	Genres        []string `json:"genres"`
	Director      string   `json:"director"`
	Cast          []string `json:"cast"`
	Rating        float64  `json:"rating"`
	PosterURL     string   `json:"posterUrl"`
	BackdropURL   string   `json:"backdropUrl"`
}

type MovieSort string

const (
	SortAdded   MovieSort = "added"
	SortTitle   MovieSort = "title"
	SortYear    MovieSort = "year"
	SortPopular MovieSort = "popular"
)

// MovieFilter describes a catalogue query. Zero values mean "no constraint".
type MovieFilter struct {
	Query  string
	Genre  string
	Year   int
	Sort   MovieSort
	Limit  int
	Offset int
}

type MoviePage struct {
	Movies []Movie
	Total  int
	Years  []int // every release year in the catalogue, for filter menus
}

// MovieInput is the admin create/update payload.
type MovieInput struct {
	Title         string     `json:"title"`
	OriginalTitle string     `json:"originalTitle"`
	Overview      string     `json:"overview"`
	ReleaseYear   int        `json:"releaseYear"`
	Runtime       int        `json:"runtime"`
	Genres        []string   `json:"genres"`
	Director      string     `json:"director"`
	Cast          []string   `json:"cast"`
	Rating        float64    `json:"rating"`
	PosterURL     string     `json:"posterUrl"`
	BackdropURL   string     `json:"backdropUrl"`
	Featured      bool       `json:"featured"`
	Media         MediaInput `json:"media"`
}

// UserInput is the admin's form for a new account.
type UserInput struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type MediaInput struct {
	Filename string `json:"filename"`
	Format   string `json:"format"`
	FileSize int64  `json:"fileSize"`
}

// Clock lets tests and the mock store control time.
type Clock func() time.Time
