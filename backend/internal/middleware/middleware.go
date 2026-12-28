// Package middleware holds cross-cutting HTTP concerns.
package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"time"

	"cinematheque/internal/model"
)

type Middleware func(http.Handler) http.Handler

// ErrorWriter lets middleware use the handlers' error envelope without importing them.
type ErrorWriter func(w http.ResponseWriter, status int, code, message string)

// Chain applies middleware so that the first one listed runs first.
func Chain(h http.Handler, ms ...Middleware) http.Handler {
	for _, m := range slices.Backward(ms) {
		h = m(h)
	}
	return h
}

type recorder struct {
	http.ResponseWriter
	status, bytes int
}

func (r *recorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *recorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

// Unwrap gives http.ResponseController access to the original writer.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// Log writes one line per request and turns panics into a 500.
func Log(log *slog.Logger, fail ErrorWriter) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start, rec := time.Now(), &recorder{ResponseWriter: w}
			defer func() {
				if v := recover(); v != nil {
					if v == http.ErrAbortHandler {
						panic(v)
					}
					log.Error("panic", "value", v, "stack", string(debug.Stack()))
					if rec.status == 0 {
						fail(rec, http.StatusInternalServerError, "internal_error", "Something went wrong on the server.")
					}
				}
				log.Info("request", "method", r.Method, "path", r.URL.Path, "status", rec.status, "bytes", rec.bytes, "duration", time.Since(start).Round(time.Microsecond))
			}()
			next.ServeHTTP(rec, r)
		})
	}
}

// CORS allows the listed browser origins and answers preflight requests.
func CORS(origins []string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add("Vary", "Origin")
			if origin := r.Header.Get("Origin"); slices.Contains(origins, origin) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Max-Age", "600")
			}
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// SessionCookie holds the session token. Scripts cannot read it.
const SessionCookie = "cinematheque_session"

type userKey struct{}

// RequireSession admits only signed-in accounts and attaches the account to the request.
func RequireSession(lookup func(ctx context.Context, token string) (model.User, error), fail ErrorWriter) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var token string
			if c, err := r.Cookie(SessionCookie); err == nil {
				token = c.Value
			}
			u, err := lookup(r.Context(), token)
			if err != nil {
				fail(w, http.StatusUnauthorized, "signed_out", "Sign in to continue.")
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
		})
	}
}

// SameOrigin rejects changes requested by other websites (CSRF).
func SameOrigin(trusted []string, fail ErrorWriter) (Middleware, error) {
	guard := http.NewCrossOriginProtection()
	for _, origin := range trusted {
		if err := guard.AddTrustedOrigin(origin); err != nil {
			return nil, err
		}
	}
	guard.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fail(w, http.StatusForbidden, "cross_origin", "That request came from another site.")
	}))
	return guard.Handler, nil
}

// User returns the account attached by MockUser.
func User(ctx context.Context) model.User {
	u, _ := ctx.Value(userKey{}).(model.User)
	return u
}

// RequireAdmin rejects accounts without the admin role.
func RequireAdmin(fail ErrorWriter) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if User(r.Context()).Role != model.RoleAdmin {
				fail(w, http.StatusForbidden, "forbidden", "Only an admin can do that.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
