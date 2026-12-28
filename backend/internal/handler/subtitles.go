package handler

import (
	"io"
	"net/http"

	"cinematheque/internal/middleware"
)

const maxSubtitle = 5 << 20

func (h *Handler) Subtitles(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.MovieSubtitles(r.Context(), r.PathValue("id"))
	h.reply(w, r, list, err)
}

func (h *Handler) SubtitleCues(w http.ResponseWriter, r *http.Request) {
	cues, err := h.svc.SubtitleCues(r.Context(), r.PathValue("id"), r.PathValue("subtitle"))
	h.reply(w, r, cues, err)
}

// UploadSubtitle takes the raw SRT or VTT file as the request body.
func (h *Handler) UploadSubtitle(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxSubtitle))
	if err != nil {
		h.fail(w, r, badRequest{"Choose a subtitle file under 5 MB."})
		return
	}
	q := r.URL.Query()
	s, err := h.svc.UploadSubtitle(r.Context(), middleware.User(r.Context()), r.PathValue("id"), q.Get("filename"), q.Get("language"), data)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	created(w, s)
}

func (h *Handler) FindSubtitles(w http.ResponseWriter, r *http.Request) {
	found, err := h.svc.FindSubtitles(r.Context(), r.PathValue("id"), r.URL.Query().Get("imdb"))
	h.reply(w, r, found, err)
}

func (h *Handler) FetchSubtitle(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IMDbID string `json:"imdbId"`
		ID     string `json:"id"`
	}
	if err := decode(w, r, &in); err != nil {
		h.fail(w, r, err)
		return
	}
	s, err := h.svc.FetchSubtitle(r.Context(), middleware.User(r.Context()), r.PathValue("id"), in.IMDbID, in.ID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	created(w, s)
}

func (h *Handler) RemoveSubtitle(w http.ResponseWriter, r *http.Request) {
	h.empty(w, r, h.svc.RemoveSubtitle(r.Context(), r.PathValue("id"), r.PathValue("subtitle")))
}
