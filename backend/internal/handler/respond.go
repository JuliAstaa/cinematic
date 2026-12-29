package handler

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"cinematheque/internal/repository"
	"cinematheque/internal/service"
	"cinematheque/internal/transcode"
)

// Successful responses are {"data": ..., "meta": ...}.
// Failures are {"error": {"code", "message", "fields"}}.

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body) // the client has gone if this fails
}

func ok(w http.ResponseWriter, data any) { writeJSON(w, http.StatusOK, map[string]any{"data": data}) }
func created(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusCreated, map[string]any{"data": data})
}

// WriteError sends the standard error envelope.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": errorBody{Code: code, Message: message}})
}

type badRequest struct{ message string }

func (e badRequest) Error() string { return e.message }

// fail translates domain errors into HTTP. Anything unexpected is logged and hidden.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var invalid *service.ValidationError
	var bad badRequest
	switch {
	case errors.As(err, &invalid):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": errorBody{"validation_failed", "Some details need attention.", invalid.Fields}})
	case errors.As(err, &bad):
		WriteError(w, http.StatusBadRequest, "bad_request", bad.message)
	case errors.Is(err, repository.ErrNotFound):
		WriteError(w, http.StatusNotFound, "not_found", "That record is not in the archive.")
	case errors.Is(err, repository.ErrConflict):
		WriteError(w, http.StatusConflict, "conflict", "That record already exists.")
	case errors.Is(err, service.ErrBadCredentials):
		WriteError(w, http.StatusUnauthorized, "bad_credentials", "That username and password do not match.")
	case errors.Is(err, service.ErrThrottled):
		w.Header().Set("Retry-After", "900")
		WriteError(w, http.StatusTooManyRequests, "too_many_attempts", "Too many failed attempts. Wait 15 minutes, then try again.")
	case errors.Is(err, service.ErrProtected):
		WriteError(w, http.StatusConflict, "protected_account", "An admin account cannot be deleted.")
	case errors.Is(err, repository.ErrLookupUnavailable):
		h.log.Warn("film lookup failed", "error", err)
		WriteError(w, http.StatusBadGateway, "lookup_unavailable", "Wikipedia is not answering. Try again in a minute, or fill in the form by hand.")
	case errors.Is(err, repository.ErrSubtitlesUnavailable):
		h.log.Warn("subtitle search failed", "error", err)
		WriteError(w, http.StatusBadGateway, "subtitles_unavailable", "The subtitle service is not answering. Try again in a minute, or upload a file.")
	case errors.Is(err, service.ErrNoOnlineSubtitles):
		WriteError(w, http.StatusNotImplemented, "no_online_subtitles", "Online subtitles are not set up on this server.")
	case errors.Is(err, service.ErrNoStorage):
		WriteError(w, http.StatusNotImplemented, "no_storage", "File storage is not set up on this server.")
	case errors.Is(err, transcode.ErrBusy):
		w.Header().Set("Retry-After", "15")
		WriteError(w, http.StatusServiceUnavailable, "converter_busy", "The server is already converting as many films as it can. Choose Original quality, or try again later.")
	case errors.Is(err, transcode.ErrSuperseded):
		WriteError(w, http.StatusServiceUnavailable, "superseded", "A newer request replaced this one.")
	case errors.Is(err, service.ErrNotReady):
		WriteError(w, http.StatusConflict, "media_not_ready", "This film's media file is not ready to play yet.")
	default:
		h.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		WriteError(w, http.StatusInternalServerError, "internal_error", "Something went wrong on the server.")
	}
}

const maxBody = 1 << 20

// decode reads one JSON object, rejecting unknown fields and oversized bodies.
func decode(w http.ResponseWriter, r *http.Request, into any) error {
	if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); ct != "application/json" {
		return badRequest{"Send the request body as application/json."}
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return badRequest{"The request body is not valid: " + err.Error()}
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return badRequest{"The request body must hold a single JSON object."}
	}
	return nil
}
