package router_test

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cinematheque/internal/model"
	"cinematheque/internal/repository/file"
	"cinematheque/internal/service"
)

func TestEverythingNeedsASession(t *testing.T) {
	a := newAPI(t)
	for _, path := range []string{"/api/v1/movies", "/api/v1/auth/me", "/api/v1/users", "/api/v1/admin/dashboard", "/assets/reel/demo-reel.mp4", "/assets/posters/m-1931.webp"} {
		for _, cookie := range []string{"", as(""), as("forged")} {
			if r := a.want(401, "GET", path, "", "Cookie", cookie); r.Error.Code != "signed_out" {
				t.Errorf("%s: code %q", path, r.Error.Code)
			}
		}
	}
	a.want(200, "GET", "/api/v1/health", "", "Cookie", "")
	// The header that used to choose a mock account must no longer do anything.
	a.want(401, "GET", "/api/v1/movies", "", "Cookie", "", "X-Mock-User", "user-1")
}

func TestLoginAndLogout(t *testing.T) {
	a := newAPI(t)
	for _, body := range []string{`{"username":"herbst","password":"wrong password"}`, `{"username":"nobody","password":"correct horse"}`, `{"username":"","password":""}`} {
		if r := a.want(401, "POST", "/api/v1/auth/login", body, "Cookie", ""); r.Error.Code != "bad_credentials" || r.Header().Get("Set-Cookie") != "" {
			t.Errorf("%s: %+v", body, r.Error)
		}
	}
	if r := a.want(200, "GET", "/api/v1/admin/users", ""); strings.Contains(r.Body.String(), "pbkdf2") || strings.Contains(r.Body.String(), "passwordHash") {
		t.Error("password hashes must never leave the server")
	}
	other := a.login(" HERBST ", adminPassword)
	a.want(204, "POST", "/api/v1/auth/logout", "")
	a.want(401, "GET", "/api/v1/auth/me", "")
	a.want(200, "GET", "/api/v1/auth/me", "", "Cookie", as(other))
	a.now = a.now.Add(service.SessionLength)
	a.want(401, "GET", "/api/v1/auth/me", "", "Cookie", as(other))
}

func TestGuessingIsThrottled(t *testing.T) {
	a := newAPI(t)
	bad := `{"username":"herbst","password":"wrong password"}`
	good := `{"username":"herbst","password":"` + adminPassword + `"}`
	for range 8 {
		a.want(401, "POST", "/api/v1/auth/login", bad)
	}
	a.want(429, "POST", "/api/v1/auth/login", good)
	a.now = a.now.Add(16 * time.Minute)
	a.want(200, "POST", "/api/v1/auth/login", good)
}

func TestCrossSiteChangesAreRefused(t *testing.T) {
	a := newAPI(t)
	body := `{"movieId":"stalker-1979"}`
	if r := a.want(403, "POST", "/api/v1/watchlist", body, "Origin", "http://evil.example"); r.Error.Code != "cross_origin" {
		t.Errorf("code %q", r.Error.Code)
	}
	a.want(403, "DELETE", "/api/v1/admin/movies/stalker-1979", "", "Sec-Fetch-Site", "same-site", "Origin", "http://example.com:9000")
	a.want(201, "POST", "/api/v1/watchlist", body, "Origin", "http://localhost:5180", "Sec-Fetch-Site", "cross-site")
}

func TestChangePassword(t *testing.T) {
	a := newAPI(t)
	elsewhere := a.login("herbst", adminPassword)
	path := "/api/v1/auth/password"
	a.want(422, "PUT", path, `{"currentPassword":"nope","newPassword":"a new password"}`)
	a.want(422, "PUT", path, `{"currentPassword":"`+adminPassword+`","newPassword":"short"}`)
	r := a.want(204, "PUT", path, `{"currentPassword":"`+adminPassword+`","newPassword":"a new password"}`)
	a.want(401, "GET", "/api/v1/auth/me", "", "Cookie", as(elsewhere))
	a.want(200, "GET", "/api/v1/auth/me", "", "Cookie", as(r.Result().Cookies()[0].Value))
	a.login("herbst", "a new password")
}

func TestAdminManagesUsers(t *testing.T) {
	a := newAPI(t)
	id, token := a.viewer("friend.one")
	if r := a.want(422, "POST", "/api/v1/admin/users", `{"username":"Friend.One","password":"12345678"}`); r.Error.Fields["username"] == "" {
		t.Error("a taken username should be reported, whatever its case")
	}
	r := a.want(422, "POST", "/api/v1/admin/users", `{"username":"a b","email":"x","password":"1"}`)
	for _, f := range []string{"username", "email", "password"} {
		if r.Error.Fields[f] == "" {
			t.Errorf("no message for %s", f)
		}
	}
	a.want(400, "POST", "/api/v1/admin/users", `{"username":"boss","password":"12345678","role":"admin"}`)

	user := "/api/v1/admin/users/" + id
	a.want(204, "PUT", user+"/password", `{"password":"brand new one"}`)
	a.want(401, "GET", "/api/v1/auth/me", "", "Cookie", as(token))
	token = a.login("friend.one", "brand new one")

	a.want(204, "DELETE", user, "")
	a.want(401, "GET", "/api/v1/auth/me", "", "Cookie", as(token))
	a.want(404, "DELETE", user, "")
	a.want(409, "DELETE", "/api/v1/admin/users/user-1", "")
}

func TestAccountsSurviveRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "users.json")
	first, err := file.OpenUsers(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Create(t.Context(), model.Account{User: model.User{ID: "u", Username: "herbst"}, PasswordHash: "h"}); err != nil {
		t.Fatal(err)
	}
	second, err := file.OpenUsers(path)
	if err != nil {
		t.Fatal(err)
	}
	if a, err := second.ByUsername(t.Context(), "herbst"); err != nil || a.PasswordHash != "h" {
		t.Errorf("got %+v, %v", a, err)
	}
}
