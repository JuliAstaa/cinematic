package router_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"cinematheque/internal/config"
	"cinematheque/internal/handler"
	"cinematheque/internal/middleware"
	"cinematheque/internal/repository/file"
	"cinematheque/internal/repository/mock"
	"cinematheque/internal/router"
	"cinematheque/internal/service"
)

type api struct {
	t   *testing.T
	h   http.Handler
	now time.Time
	svc *service.Service
	// token is the session sent by default: the admin's.
	token string
	files *memoryFiles
	made  *fakeConverter
}

const adminPassword, viewerPassword = "correct horse", "battery staple"

// newAPI serves the mock data. With CINEMATHEQUE_TEST_DATABASE_URL set, the same
// records are copied into a fresh PostgreSQL schema and served from there instead.
func newAPI(t *testing.T) *api { return start(t, false) }

// newFileAPI also has working file storage.
func newFileAPI(t *testing.T) *api { return start(t, true) }

func start(t *testing.T, storage bool) *api {
	t.Helper()
	a := &api{t: t, now: time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)}
	clock := func() time.Time { return a.now }
	s := mock.NewStore(clock)
	users, err := file.OpenUsers("")
	if err != nil {
		t.Fatal(err)
	}
	deps := service.Deps{Movies: s.Movies(), Media: s.Media(), Subtitles: s.Subtitles(), OnlineSubtitles: onlineSubtitles{}, Users: users, Watchlist: s.Watchlist(), Progress: s.Progress(),
		Activity: s.Activity(), Metadata: mock.NewMetadata(), Streams: service.DemoReel{}, Now: clock, StorageCapacity: 2e12, HashIterations: 1000}
	if testDatabase != "" {
		db := freshDatabase(t)
		deps.Movies, deps.Media, deps.Subtitles, deps.Users, deps.Watchlist, deps.Progress, deps.Activity = db.Movies(), db.Media(), db.Subtitles(), db.Users(), db.Watchlist(), db.Progress(), db.Activity()
	}
	if storage {
		a.files, a.made = &memoryFiles{all: map[string][]byte{}}, &fakeConverter{t: t}
		deps.Files, deps.Converter = a.files, a.made
		deps.Streams = service.StoredFiles{Files: a.files, Converter: deps.Converter}
	}
	svc := service.New(deps)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{AllowedOrigins: []string{"http://localhost:5180"}}
	if a.h, err = router.New(handler.New(svc, cfg, log), cfg, log); err != nil {
		t.Fatal(err)
	}
	a.svc = svc
	if _, err := svc.CreateFirstAdmin(t.Context(), mock.FirstUserID, "herbst", adminPassword); err != nil {
		t.Fatal(err)
	}
	if testDatabase != "" {
		copyRecords(t, s, deps)
	}
	a.token = a.login("herbst", adminPassword)
	return a
}

// login signs in over HTTP and returns the session token.
func (a *api) login(username, password string) string {
	a.t.Helper()
	r := a.want(200, "POST", "/api/v1/auth/login", `{"username":"`+username+`","password":"`+password+`"}`, "Cookie", "")
	c := r.Result().Cookies()
	if len(c) != 1 || !c[0].HttpOnly || c[0].SameSite != http.SameSiteStrictMode || c[0].Value == "" {
		a.t.Fatalf("unexpected session cookie: %+v", c)
	}
	return c[0].Value
}

func as(token string) string { return middleware.SessionCookie + "=" + token }

// viewer creates an ordinary account and returns its ID and session token.
func (a *api) viewer(username string) (id, token string) {
	a.t.Helper()
	u := into[struct{ ID, Role string }](a.t, a.want(201, "POST", "/api/v1/admin/users", `{"username":"`+username+`","name":"","email":"","password":"`+viewerPassword+`"}`))
	if u.Role != "viewer" {
		a.t.Fatalf("new accounts should be viewers, got %q", u.Role)
	}
	return u.ID, a.login(username, viewerPassword)
}

type reply struct {
	*httptest.ResponseRecorder
	Data  json.RawMessage
	Meta  struct{ Total int }
	Error struct {
		Code   string
		Fields map[string]string
	}
}

func (a *api) do(method, path, body string, headers ...string) reply {
	a.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Cookie", as(a.token))
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	out := reply{ResponseRecorder: httptest.NewRecorder()}
	a.h.ServeHTTP(out, req)
	if strings.HasPrefix(out.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(out.Body.Bytes(), &out); err != nil {
			a.t.Fatalf("%s %s: invalid JSON: %v", method, path, err)
		}
	}
	return out
}

func (a *api) want(status int, method, path, body string, headers ...string) reply {
	a.t.Helper()
	r := a.do(method, path, body, headers...)
	if r.Code != status {
		a.t.Fatalf("%s %s: got %d, want %d: %s", method, path, r.Code, status, r.Body)
	}
	return r
}

func into[T any](t *testing.T, r reply) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(r.Data, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

type movie struct {
	ID, Title   string
	ReleaseYear int
	Featured    bool
	PlayCount   int
	Media       struct{ Status, Resolution, Filename string }
}

const valid = `{"title":"Rear Window","originalTitle":"","overview":"A photographer watches.","releaseYear":1954,"runtime":112,
"genres":["Mystery"],"director":"Alfred Hitchcock","cast":[],"rating":8.5,"posterUrl":"","backdropUrl":"","featured":false,
"media":{"filename":"rear-window.mkv","format":"MKV","fileSize":21000000000}}`

func TestReadEndpoints(t *testing.T) {
	a := newAPI(t)
	for _, p := range []string{"health", "movies", "movies/featured", "movies/metropolis-1927", "movies/metropolis-1927/playback", "genres", "users", "auth/me", "admin/users",
		"watchlist", "progress", "admin/dashboard", "admin/movies", "admin/media", "admin/metadata/search?q=window"} {
		if r := a.want(200, "GET", "/api/v1/"+p, ""); len(r.Data) == 0 || string(r.Data) == "null" {
			t.Errorf("%s returned no data", p)
		}
	}
}

func TestCatalogueQueries(t *testing.T) {
	a := newAPI(t)
	for path, want := range map[string]int{"": 18, "?q=KUROSAWA": 1, "?q=mifune": 1, "?q=東京": 1, "?genre=Horror": 1, "?genre=horror": 1, "?year=1956": 2, "?q=zzz": 0, "?limit=5": 18} {
		if r := a.want(200, "GET", "/api/v1/movies"+path, ""); r.Meta.Total != want {
			t.Errorf("%q: total %d, want %d", path, r.Meta.Total, want)
		}
	}
	for sort, want := range map[string]string{"added": "metropolis-1927", "title": "2001-a-space-odyssey-1968", "year": "in-the-mood-for-love-2000", "popular": "casablanca-1942"} {
		if got := into[[]movie](t, a.want(200, "GET", "/api/v1/movies?limit=1&sort="+sort, "")); len(got) != 1 || got[0].ID != want {
			t.Errorf("sort %s: got %+v, want %s", sort, got, want)
		}
	}
	a.want(400, "GET", "/api/v1/movies?sort=nope", "")
	a.want(400, "GET", "/api/v1/movies?year=abc", "")
	a.want(400, "GET", "/api/v1/movies?limit=-1", "")
	if got := into[[]movie](t, a.want(200, "GET", "/api/v1/movies?offset=99", "")); len(got) != 0 {
		t.Errorf("offset past the end returned %d films", len(got))
	}
}

func TestErrorsUseTheEnvelope(t *testing.T) {
	a := newAPI(t)
	for _, c := range []struct {
		status       int
		method, path string
		code         string
	}{
		{404, "GET", "/api/v1/movies/nope", "not_found"}, {404, "GET", "/api/v1/nope", "not_found"}, {404, "GET", "/nope", "not_found"},
		{404, "GET", "/api/v1/admin/nope", "not_found"}, {405, "POST", "/api/v1/movies", "method_not_allowed"}, {405, "PATCH", "/api/v1/admin/movies", "method_not_allowed"},
		{409, "GET", "/api/v1/movies/nosferatu-1922/playback", "media_not_ready"}, {404, "GET", "/assets/posters/", "not_found"},
	} {
		if r := a.want(c.status, c.method, c.path, ""); r.Error.Code != c.code {
			t.Errorf("%s %s: code %q, want %q", c.method, c.path, r.Error.Code, c.code)
		}
	}
}

func TestWatchlist(t *testing.T) {
	a := newAPI(t)
	_, viewer := a.viewer("viewer")
	count := func(token string) int {
		return len(into[[]any](t, a.want(200, "GET", "/api/v1/watchlist", "", "Cookie", as(token))))
	}
	before, other := count(a.token), count(viewer)
	a.want(201, "POST", "/api/v1/watchlist", `{"movieId":"stalker-1979"}`)
	a.want(409, "POST", "/api/v1/watchlist", `{"movieId":"stalker-1979"}`)
	a.want(404, "POST", "/api/v1/watchlist", `{"movieId":"nope"}`)
	a.want(422, "POST", "/api/v1/watchlist", `{}`)
	a.want(400, "POST", "/api/v1/watchlist", `{"wrong":1}`)
	a.want(400, "POST", "/api/v1/watchlist", `{"movieId":"stalker-1979"}`, "Content-Type", "text/plain")
	if count(a.token) != before+1 || count(viewer) != other {
		t.Error("the list should grow for one user only")
	}
	a.want(204, "DELETE", "/api/v1/watchlist/stalker-1979", "")
	a.want(404, "DELETE", "/api/v1/watchlist/stalker-1979", "")
}

func TestProgressDrivesResumeAndPlays(t *testing.T) {
	a := newAPI(t)
	type playback struct{ ResumePosition, Duration float64 }
	path := "/api/v1/progress/metropolis-1927"
	plays := func() int { return into[movie](t, a.want(200, "GET", "/api/v1/movies/metropolis-1927", "")).PlayCount }
	resume := func() float64 {
		return into[playback](t, a.want(200, "GET", "/api/v1/movies/metropolis-1927/playback", "")).ResumePosition
	}
	start := plays()
	a.want(200, "PUT", path, `{"currentPosition":600,"duration":9180}`)
	a.want(200, "PUT", path, `{"currentPosition":620,"duration":9180}`)
	if resume() != 620 || plays() != start+1 {
		t.Errorf("resume %v, plays %d; want 620 and %d", resume(), plays(), start+1)
	}
	a.want(200, "PUT", path, `{"currentPosition":9180,"duration":9180}`)
	if resume() != 0 {
		t.Error("a finished film should start from the beginning")
	}
	a.want(422, "PUT", path, `{"currentPosition":-1,"duration":9180}`)
	a.want(422, "PUT", path, `{"currentPosition":10,"duration":0}`)
	a.want(404, "PUT", "/api/v1/progress/nope", `{"currentPosition":1,"duration":2}`)
	a.want(204, "DELETE", path, "")
}

func TestAdminCRUDAndProcessing(t *testing.T) {
	a := newAPI(t)
	made := into[movie](t, a.want(201, "POST", "/api/v1/admin/movies", valid))
	if made.ID != "rear-window-1954" || made.Media.Status != "queued" {
		t.Fatalf("unexpected film: %+v", made)
	}
	if again := into[movie](t, a.want(201, "POST", "/api/v1/admin/movies", valid)); again.ID != "rear-window-1954-2" {
		t.Errorf("duplicate title got ID %q", again.ID)
	}
	path := "/api/v1/admin/movies/" + made.ID
	get := func() movie { return into[movie](t, a.want(200, "GET", "/api/v1/movies/"+made.ID, "")) }
	if testDatabase == "" { // only the mock store simulates processing
		a.now = a.now.Add(10 * time.Second)
		if s := get().Media.Status; s != "processing" {
			t.Errorf("status after 10s is %q", s)
		}
		a.now = a.now.Add(time.Minute)
		if m := get().Media; m.Status != "ready" || m.Resolution == "" {
			t.Errorf("media after a minute is %+v", m)
		}
	}
	settled := get().Media.Status

	edited := strings.Replace(strings.Replace(valid, "Rear Window", "Fenêtre sur cour", 1), `"featured":false`, `"featured":true`, 1)
	if m := into[movie](t, a.want(200, "PUT", path, edited)); m.Title != "Fenêtre sur cour" || m.Media.Status != settled {
		t.Errorf("metadata edit gave %+v", m)
	}
	if f := into[movie](t, a.want(200, "GET", "/api/v1/movies/featured", "")); f.ID != made.ID {
		t.Errorf("featured film is %s", f.ID)
	}
	if into[movie](t, a.want(200, "GET", "/api/v1/movies/metropolis-1927", "")).Featured {
		t.Error("only one film may be featured")
	}
	if m := into[movie](t, a.want(200, "PUT", path, strings.Replace(valid, "rear-window.mkv", "new.mkv", 1))); m.Media.Status != "queued" {
		t.Errorf("a replaced file should be queued, got %+v", m.Media)
	}

	a.want(201, "POST", "/api/v1/watchlist", `{"movieId":"`+made.ID+`"}`)
	a.want(204, "DELETE", path, "")
	a.want(404, "DELETE", path, "")
	a.want(404, "PUT", path, valid)
	if r := a.want(200, "GET", "/api/v1/watchlist", ""); strings.Contains(string(r.Data), `"rear-window-1954"`) {
		t.Error("deleting a film should clear it from watchlists")
	}
}

func TestAdminValidation(t *testing.T) {
	a := newAPI(t)
	r := a.want(422, "POST", "/api/v1/admin/movies", `{"posterUrl":"javascript:alert(1)","rating":11,"media":{"filename":"../x.avi","format":"AVI"}}`)
	for _, f := range []string{"title", "overview", "director", "releaseYear", "runtime", "genres", "rating", "posterUrl", "media.filename", "media.format", "media.fileSize"} {
		if r.Error.Fields[f] == "" {
			t.Errorf("no message for %s", f)
		}
	}
	a.want(422, "POST", "/api/v1/admin/movies", strings.Replace(valid, `"format":"MKV"`, `"format":"MP4"`, 1))
}

func TestRolesAndCORS(t *testing.T) {
	a := newAPI(t)
	_, viewer := a.viewer("viewer")
	for _, path := range []string{"/api/v1/admin/dashboard", "/api/v1/admin/users", "/api/v1/users"} {
		a.want(403, "GET", path, "", "Cookie", as(viewer))
	}
	a.want(403, "POST", "/api/v1/admin/users", `{"username":"sneaky","password":"12345678"}`, "Cookie", as(viewer))
	r := a.want(204, "OPTIONS", "/api/v1/admin/movies", "", "Origin", "http://localhost:5180", "Access-Control-Request-Method", "POST")
	if r.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5180" {
		t.Error("the frontend origin should be allowed")
	}
	if r := a.want(200, "GET", "/api/v1/movies", "", "Origin", "http://evil.example"); r.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("unknown origins should not be allowed")
	}
}

func TestReelSupportsRanges(t *testing.T) {
	r := newAPI(t).want(206, "GET", "/assets/reel/demo-reel.mp4", "", "Range", "bytes=0-99")
	if r.Body.Len() != 100 || r.Header().Get("Content-Type") != "video/mp4" {
		t.Errorf("got %d bytes of %s", r.Body.Len(), r.Header().Get("Content-Type"))
	}
}

// Every artwork URL in the datasets must resolve to an embedded file.
func TestArtworkExists(t *testing.T) {
	a := newAPI(t)
	type art struct{ PosterURL, BackdropURL string }
	all := into[[]art](t, a.want(200, "GET", "/api/v1/movies", ""))
	for _, letter := range []string{"a", "e", "i", "m"} {
		all = append(all, into[[]art](t, a.want(200, "GET", "/api/v1/admin/metadata/search?q="+letter, ""))...)
	}
	for _, x := range all {
		a.want(200, "GET", x.PosterURL, "")
		a.want(200, "GET", x.BackdropURL, "")
	}
}

func TestConcurrentUse(t *testing.T) {
	a := newAPI(t)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			a.do("POST", "/api/v1/admin/movies", valid)
			a.do("PUT", "/api/v1/progress/metropolis-1927", `{"currentPosition":1,"duration":2}`)
			a.do("GET", "/api/v1/admin/dashboard", "")
		})
	}
	wg.Wait()
	if n := a.want(200, "GET", "/api/v1/movies", "").Meta.Total; n != 38 {
		t.Errorf("total %d, want 38", n)
	}
}
