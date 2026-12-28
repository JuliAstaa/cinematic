// Package model holds the domain entities. JSON tags define the public API shape.
package model

import "time"

type Movie struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	OriginalTitle string    `json:"originalTitle"`
	Overview      string    `json:"overview"`
	ReleaseYear   int       `json:"releaseYear"`
	Runtime       int       `json:"runtime"` // minutes
	Genres        []string  `json:"genres"`
	Director      string    `json:"director"`
	Cast          []string  `json:"cast"`
	Rating        float64   `json:"rating"` // 0-10
	PosterURL     string    `json:"posterUrl"`
	BackdropURL   string    `json:"backdropUrl"`
	AddedAt       time.Time `json:"addedAt"`
	Featured      bool      `json:"featured"`
	PlayCount     int       `json:"playCount"`
}

type MediaStatus string

const (
	MediaQueued     MediaStatus = "queued"
	MediaProcessing MediaStatus = "processing"
	MediaReady      MediaStatus = "ready"
	MediaFailed     MediaStatus = "failed"
)

type MediaFile struct {
	ID          string      `json:"id"`
	MovieID     string      `json:"movieId"`
	Filename    string      `json:"filename"`
	Format      string      `json:"format"`
	Resolution  string      `json:"resolution"`
	VideoCodec  string      `json:"videoCodec"`
	AudioCodec  string      `json:"audioCodec"`
	FileSize    int64       `json:"fileSize"` // bytes
	StoragePath string      `json:"storagePath"`
	Status      MediaStatus `json:"status"`
}

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleViewer Role = "viewer"
)

type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      Role      `json:"role"`
	Avatar    string    `json:"avatar"` // initials for now; a URL later
	CreatedAt time.Time `json:"createdAt"`
}

// Account is a user with credentials. It is only for storage: handlers return User.
type Account struct {
	User
	PasswordHash string `json:"passwordHash"`
}

type WatchProgress struct {
	ID              string    `json:"id"`
	UserID          string    `json:"userId"`
	MovieID         string    `json:"movieId"`
	CurrentPosition float64   `json:"currentPosition"` // seconds
	Duration        float64   `json:"duration"`        // seconds
	LastWatchedAt   time.Time `json:"lastWatchedAt"`
}

// Completed treats the closing credits as watched.
func (p WatchProgress) Completed() bool {
	return p.Duration > 0 && p.CurrentPosition/p.Duration >= 0.95
}

type WatchlistItem struct {
	ID      string    `json:"id"`
	UserID  string    `json:"userId"`
	MovieID string    `json:"movieId"`
	AddedAt time.Time `json:"addedAt"`
}

type Activity struct {
	ID      string    `json:"id"`
	Kind    string    `json:"kind"` // added | edited | removed | watched | system
	Message string    `json:"message"`
	Actor   string    `json:"actor"`
	At      time.Time `json:"at"`
}
