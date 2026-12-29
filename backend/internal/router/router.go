// Package router maps URLs to handlers.
package router

import (
	"log/slog"
	"net/http"
	"strings"

	"cinematheque/internal/assets"
	"cinematheque/internal/config"
	"cinematheque/internal/handler"
	"cinematheque/internal/middleware"
)

func New(h *handler.Handler, cfg config.Config, log *slog.Logger) (http.Handler, error) {
	admin := http.NewServeMux()
	admin.HandleFunc("GET /api/v1/admin/dashboard", h.Dashboard)
	admin.HandleFunc("GET /api/v1/admin/movies", h.AdminMovies)
	admin.HandleFunc("POST /api/v1/admin/movies", h.CreateMovie)
	admin.HandleFunc("PUT /api/v1/admin/movies/{id}", h.UpdateMovie)
	admin.HandleFunc("DELETE /api/v1/admin/movies/{id}", h.DeleteMovie)
	admin.HandleFunc("GET /api/v1/admin/media", h.Media)
	admin.HandleFunc("GET /api/v1/admin/capabilities", h.Capabilities)
	admin.HandleFunc("PUT /api/v1/admin/movies/{id}/file", h.UploadFile)
	admin.HandleFunc("GET /api/v1/admin/metadata/search", h.SearchMetadata)
	admin.HandleFunc("GET /api/v1/admin/movies/{id}/subtitles", h.Subtitles)
	admin.HandleFunc("POST /api/v1/admin/movies/{id}/subtitles", h.UploadSubtitle)
	admin.HandleFunc("GET /api/v1/admin/movies/{id}/subtitles/search", h.FindSubtitles)
	admin.HandleFunc("POST /api/v1/admin/movies/{id}/subtitles/online", h.FetchSubtitle)
	admin.HandleFunc("DELETE /api/v1/admin/movies/{id}/subtitles/{subtitle}", h.RemoveSubtitle)

	admin.HandleFunc("GET /api/v1/admin/users", h.Users)
	admin.HandleFunc("POST /api/v1/admin/users", h.CreateUser)
	admin.HandleFunc("PUT /api/v1/admin/users/{id}/password", h.ResetPassword)
	admin.HandleFunc("DELETE /api/v1/admin/users/{id}", h.DeleteUser)
	requireAdmin := middleware.RequireAdmin(handler.WriteError)

	api := http.NewServeMux()
	api.HandleFunc("GET /api/v1/auth/me", h.Me)
	api.HandleFunc("PUT /api/v1/auth/password", h.ChangePassword)
	api.HandleFunc("GET /api/v1/movies", h.ListMovies)
	api.HandleFunc("GET /api/v1/movies/featured", h.FeaturedMovie)
	api.HandleFunc("GET /api/v1/movies/{id}", h.GetMovie)
	api.HandleFunc("GET /api/v1/movies/{id}/playback", h.Playback)
	api.HandleFunc("GET /api/v1/movies/{id}/stream", h.Stream)
	api.HandleFunc("GET /api/v1/movies/{id}/converted/{player}/{quality}/{name}", h.Converted)
	api.HandleFunc("DELETE /api/v1/movies/{id}/converted/{player}", h.LeaveConverted)
	api.HandleFunc("GET /api/v1/movies/{id}/subtitles/{subtitle}", h.SubtitleCues)
	api.HandleFunc("GET /api/v1/genres", h.Genres)
	api.Handle("GET /api/v1/users", requireAdmin(http.HandlerFunc(h.Users)))
	api.HandleFunc("GET /api/v1/watchlist", h.Watchlist)
	api.HandleFunc("POST /api/v1/watchlist", h.AddToWatchlist)
	api.HandleFunc("DELETE /api/v1/watchlist/{movieId}", h.RemoveFromWatchlist)
	api.HandleFunc("GET /api/v1/progress", h.Progress)
	api.HandleFunc("PUT /api/v1/progress/{movieId}", h.SaveProgress)
	api.HandleFunc("DELETE /api/v1/progress/{movieId}", h.ClearProgress)
	api.Handle("/api/v1/admin/", requireAdmin(jsonErrors(admin)))

	sameOrigin, err := middleware.SameOrigin(cfg.AllowedOrigins, handler.WriteError)
	if err != nil {
		return nil, err
	}
	signedIn := middleware.RequireSession(h.Service().SessionUser, handler.WriteError)

	root := http.NewServeMux()
	root.HandleFunc("POST /api/v1/auth/login", h.Login)
	root.HandleFunc("POST /api/v1/auth/logout", h.Logout)
	root.HandleFunc("GET /api/v1/health", h.Health)
	root.Handle("/api/v1/", signedIn(jsonErrors(api)))
	root.Handle("GET /assets/", signedIn(staticFiles()))

	return middleware.Chain(jsonErrors(root), middleware.Log(log, handler.WriteError), middleware.CORS(cfg.AllowedOrigins), sameOrigin), nil
}

// jsonErrors replaces ServeMux's plain-text 404 and 405 replies with the error envelope.
func jsonErrors(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		probe := &headerProbe{header: http.Header{}}
		mux.ServeHTTP(probe, r)
		if probe.status == http.StatusMethodNotAllowed {
			w.Header().Set("Allow", probe.header.Get("Allow"))
			handler.WriteError(w, probe.status, "method_not_allowed", "That method is not supported here.")
			return
		}
		handler.WriteError(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	})
}

type headerProbe struct {
	header http.Header
	status int
}

func (p *headerProbe) Header() http.Header         { return p.header }
func (p *headerProbe) Write(b []byte) (int, error) { return len(b), nil }
func (p *headerProbe) WriteHeader(status int)      { p.status = status }

// staticFiles serves embedded assets. http.FileServer handles byte ranges, which
// the video element needs for seeking.
func staticFiles() http.Handler {
	files := http.StripPrefix("/assets/", http.FileServerFS(assets.Files))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			handler.WriteError(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
			return
		}
		w.Header().Set("Cache-Control", "private, max-age=3600")
		files.ServeHTTP(w, r)
	})
}
