package handler

import (
	"net/http"
	"time"

	"cinematheque/internal/middleware"
)

// Capabilities tells the admin pages whether files and film lookup are real or simulated.
func (h *Handler) Capabilities(w http.ResponseWriter, _ *http.Request) {
	ok(w, map[string]bool{"uploads": h.svc.Files != nil, "lookup": h.realLookup})
}

// UploadFile takes the raw file as the request body, so nothing is held on disk or in memory.
func (h *Handler) UploadFile(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength < 0 {
		h.fail(w, r, badRequest{"Send the file with a Content-Length."})
		return
	}
	m, err := h.svc.UploadFile(r.Context(), middleware.User(r.Context()), r.PathValue("id"), r.URL.Query().Get("filename"), r.Body, r.ContentLength)
	h.reply(w, r, m, err)
}

// Stream serves the film; http.ServeContent answers the byte ranges used for seeking.
func (h *Handler) Stream(w http.ResponseWriter, r *http.Request) {
	f, err := h.svc.OpenFile(r.Context(), r.PathValue("id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", f.ContentType)
	w.Header().Set("ETag", f.ETag)
	w.Header().Set("Cache-Control", "private, no-cache")
	http.ServeContent(w, r, "", time.Time{}, f)
}
