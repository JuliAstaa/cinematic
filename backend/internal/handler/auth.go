package handler

import (
	"net"
	"net/http"
	"net/netip"
	"strings"

	"cinematheque/internal/middleware"
	"cinematheque/internal/model"
	"cinematheque/internal/service"
)

// client identifies the caller for throttling. Behind our own proxy, the last
// X-Forwarded-For entry is the one the proxy added itself. Through Cloudflare Tunnel
// that is the tunnel for everyone, so Cloudflare's own header comes first. Visitors
// from the internet cannot forge it; someone on the home network could.
func (h *Handler) client(r *http.Request) string {
	if h.trustProxy {
		if ip, err := netip.ParseAddr(r.Header.Get("CF-Connecting-IP")); err == nil {
			ip = ip.Unmap().WithZone("")
			if ip.Is6() { // one household holds a whole /64
				return netip.PrefixFrom(ip, 64).Masked().String()
			}
			return ip.String()
		}
		if hops := strings.Split(r.Header.Get("X-Forwarded-For"), ","); hops[len(hops)-1] != "" {
			return strings.TrimSpace(hops[len(hops)-1])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// setSession stores the token in the browser; an empty token removes it.
func (h *Handler) setSession(w http.ResponseWriter, token string) {
	c := &http.Cookie{Name: middleware.SessionCookie, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Secure: h.secureCookies, MaxAge: int(service.SessionLength.Seconds())}
	if token == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decode(w, r, &in); err != nil {
		h.fail(w, r, err)
		return
	}
	user, token, err := h.svc.SignIn(r.Context(), in.Username, in.Password, h.client(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.setSession(w, token)
	ok(w, user)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(middleware.SessionCookie); err == nil {
		h.svc.SignOut(c.Value)
	}
	h.setSession(w, "")
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) { ok(w, middleware.User(r.Context())) }

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := decode(w, r, &in); err != nil {
		h.fail(w, r, err)
		return
	}
	token, err := h.svc.ChangePassword(r.Context(), middleware.User(r.Context()), in.CurrentPassword, in.NewPassword, h.client(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.setSession(w, token)
	w.WriteHeader(http.StatusNoContent)
}

// ---- Accounts, admin only ----

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var in model.UserInput
	if err := decode(w, r, &in); err != nil {
		h.fail(w, r, err)
		return
	}
	u, err := h.svc.CreateUser(r.Context(), middleware.User(r.Context()), in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	created(w, u)
}

func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string `json:"password"`
	}
	if err := decode(w, r, &in); err != nil {
		h.fail(w, r, err)
		return
	}
	h.empty(w, r, h.svc.ResetPassword(r.Context(), middleware.User(r.Context()), r.PathValue("id"), in.Password))
}

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	h.empty(w, r, h.svc.DeleteUser(r.Context(), middleware.User(r.Context()), r.PathValue("id")))
}
