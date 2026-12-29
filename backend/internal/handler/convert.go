package handler

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"cinematheque/internal/middleware"
	"cinematheque/internal/repository"
)

// Converted serves a smaller version of the film as HLS: index.m3u8, then 0.ts, 1.ts and so on.
func (h *Handler) Converted(w http.ResponseWriter, r *http.Request) {
	movie, quality, name := r.PathValue("id"), r.PathValue("quality"), r.PathValue("name")
	w.Header().Set("Cache-Control", "private, no-store")
	if name == "index.m3u8" {
		list, err := h.svc.Playlist(r.Context(), movie, quality)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		_, _ = io.WriteString(w, list)
		return
	}
	number, isSegment := strings.CutSuffix(name, ".ts")
	n, err := strconv.Atoi(number)
	if !isSegment || err != nil {
		h.fail(w, r, repository.ErrNotFound)
		return
	}
	f, err := h.svc.Segment(r.Context(), middleware.User(r.Context()), movie, r.PathValue("player"), quality, n)
	if err != nil {
		if r.Context().Err() == nil { // otherwise the viewer jumped elsewhere or left
			h.fail(w, r, err)
		}
		return
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil {
		w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	}
	w.Header().Set("Content-Type", "video/mp2t")
	_, _ = io.Copy(w, f)
}

func (h *Handler) LeaveConverted(w http.ResponseWriter, r *http.Request) {
	h.svc.LeaveConversion(middleware.User(r.Context()), r.PathValue("player"))
	w.WriteHeader(http.StatusNoContent)
}
