// Package handler translates HTTP requests into service calls.
package handler

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"cinematheque/internal/config"
	"cinematheque/internal/middleware"
	"cinematheque/internal/model"
	"cinematheque/internal/service"
)

type Handler struct {
	svc           *service.Service
	log           *slog.Logger
	secureCookies bool
	trustProxy    bool
	realLookup    bool
}

func New(svc *service.Service, cfg config.Config, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log, secureCookies: cfg.SecureCookies, trustProxy: cfg.TrustProxy, realLookup: cfg.Database.Host != ""}
}

// Service exposes the services to the router for session lookup.
func (h *Handler) Service() *service.Service { return h.svc }

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	ok(w, map[string]string{"status": "ok"})
}

// ---- Catalogue ----

func parseFilter(r *http.Request) (model.MovieFilter, error) {
	q := r.URL.Query()
	f := model.MovieFilter{Query: strings.TrimSpace(q.Get("q")), Genre: q.Get("genre"), Sort: model.MovieSort(q.Get("sort"))}
	switch f.Sort {
	case "":
		f.Sort = model.SortAdded
	case model.SortAdded, model.SortTitle, model.SortYear, model.SortPopular:
	default:
		return f, badRequest{"sort must be one of added, title, year or popular."}
	}
	for name, into := range map[string]*int{"year": &f.Year, "limit": &f.Limit, "offset": &f.Offset} {
		if v := q.Get(name); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				return f, badRequest{name + " must be a positive whole number."}
			}
			*into = n
		}
	}
	return f, nil
}

func writePage(w http.ResponseWriter, movies any, page model.MoviePage) {
	writeJSON(w, http.StatusOK, map[string]any{"data": movies, "meta": map[string]any{"total": page.Total, "years": page.Years}})
}

func (h *Handler) ListMovies(w http.ResponseWriter, r *http.Request) {
	f, err := parseFilter(r)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	page, err := h.svc.ListMovies(r.Context(), f)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writePage(w, page.Movies, page)
}

func (h *Handler) GetMovie(w http.ResponseWriter, r *http.Request) {
	m, err := h.svc.Movie(r.Context(), r.PathValue("id"))
	h.reply(w, r, m, err)
}

func (h *Handler) FeaturedMovie(w http.ResponseWriter, r *http.Request) {
	m, err := h.svc.Featured(r.Context())
	h.reply(w, r, m, err)
}

func (h *Handler) Genres(w http.ResponseWriter, r *http.Request) {
	g, err := h.svc.ListGenres(r.Context())
	h.reply(w, r, g, err)
}

func (h *Handler) Users(w http.ResponseWriter, r *http.Request) {
	u, err := h.svc.ListUsers(r.Context())
	h.reply(w, r, u, err)
}

// reply sends data with 200, or the translated error.
func (h *Handler) reply(w http.ResponseWriter, r *http.Request, data any, err error) {
	if err != nil {
		h.fail(w, r, err)
		return
	}
	ok(w, data)
}

func (h *Handler) empty(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- Viewing ----

func (h *Handler) Watchlist(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.MyList(r.Context(), middleware.User(r.Context()))
	h.reply(w, r, items, err)
}

func (h *Handler) AddToWatchlist(w http.ResponseWriter, r *http.Request) {
	var in struct {
		MovieID string `json:"movieId"`
	}
	if err := decode(w, r, &in); err != nil {
		h.fail(w, r, err)
		return
	}
	item, err := h.svc.AddToList(r.Context(), middleware.User(r.Context()), in.MovieID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	created(w, item)
}

func (h *Handler) RemoveFromWatchlist(w http.ResponseWriter, r *http.Request) {
	h.empty(w, r, h.svc.RemoveFromList(r.Context(), middleware.User(r.Context()), r.PathValue("movieId")))
}

func (h *Handler) Progress(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.History(r.Context(), middleware.User(r.Context()))
	h.reply(w, r, items, err)
}

func (h *Handler) SaveProgress(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CurrentPosition float64 `json:"currentPosition"`
		Duration        float64 `json:"duration"`
	}
	if err := decode(w, r, &in); err != nil {
		h.fail(w, r, err)
		return
	}
	p, err := h.svc.SaveProgress(r.Context(), middleware.User(r.Context()), r.PathValue("movieId"), in.CurrentPosition, in.Duration)
	h.reply(w, r, p, err)
}

func (h *Handler) ClearProgress(w http.ResponseWriter, r *http.Request) {
	h.empty(w, r, h.svc.ClearProgress(r.Context(), middleware.User(r.Context()), r.PathValue("movieId")))
}

func (h *Handler) Playback(w http.ResponseWriter, r *http.Request) {
	p, err := h.svc.Playback(r.Context(), middleware.User(r.Context()), r.PathValue("id"))
	h.reply(w, r, p, err)
}

// ---- Administration ----

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	d, err := h.svc.Dashboard(r.Context())
	h.reply(w, r, d, err)
}

func (h *Handler) AdminMovies(w http.ResponseWriter, r *http.Request) {
	f, err := parseFilter(r)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	movies, page, err := h.svc.AdminMovies(r.Context(), f)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writePage(w, movies, page)
}

func (h *Handler) CreateMovie(w http.ResponseWriter, r *http.Request) {
	var in model.MovieInput
	if err := decode(w, r, &in); err != nil {
		h.fail(w, r, err)
		return
	}
	m, err := h.svc.CreateMovie(r.Context(), middleware.User(r.Context()), in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/v1/movies/"+m.ID)
	created(w, m)
}

func (h *Handler) UpdateMovie(w http.ResponseWriter, r *http.Request) {
	var in model.MovieInput
	if err := decode(w, r, &in); err != nil {
		h.fail(w, r, err)
		return
	}
	m, err := h.svc.UpdateMovie(r.Context(), middleware.User(r.Context()), r.PathValue("id"), in)
	h.reply(w, r, m, err)
}

func (h *Handler) DeleteMovie(w http.ResponseWriter, r *http.Request) {
	h.empty(w, r, h.svc.DeleteMovie(r.Context(), middleware.User(r.Context()), r.PathValue("id")))
}

func (h *Handler) Media(w http.ResponseWriter, r *http.Request) {
	files, err := h.svc.MediaFiles(r.Context())
	h.reply(w, r, files, err)
}

func (h *Handler) SearchMetadata(w http.ResponseWriter, r *http.Request) {
	results, err := h.svc.SearchMetadata(r.Context(), r.URL.Query().Get("q"))
	h.reply(w, r, results, err)
}
