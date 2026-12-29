package router_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cinematheque/internal/transcode"
)

func (f *memoryFiles) Link(_ context.Context, key string) (string, error) { return "mem:" + key, nil }

// fakeConverter answers for a ten-second film that is 1920×800.
type fakeConverter struct {
	t        *testing.T
	broken   bool
	err      error
	last     transcode.Job
	released []string
	left     string
}

func (f *fakeConverter) Probe(context.Context, string, func(context.Context) (string, error)) (transcode.Info, error) {
	if f.broken {
		return transcode.Info{}, errors.New("not a film")
	}
	return transcode.Info{Duration: 10, Height: 1080}, nil
}

func (f *fakeConverter) Segment(_ context.Context, job transcode.Job, _ int) (*os.File, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.last = job
	name := filepath.Join(f.t.TempDir(), "piece")
	if err := os.WriteFile(name, []byte("piece"), 0o600); err != nil {
		return nil, err
	}
	return os.Open(name)
}

func (f *fakeConverter) Release(key string) { f.released = append(f.released, key) }

func (f *fakeConverter) Leave(viewer string) { f.left = viewer }

func TestConvertedQualities(t *testing.T) {
	a := newFileAPI(t)
	made := into[movie](t, a.want(201, "POST", "/api/v1/admin/movies", valid))
	base := "/api/v1/movies/" + made.ID
	a.want(409, "GET", base+"/converted/p1/720-4000/index.m3u8", "")
	a.want(200, "PUT", "/api/v1/admin/movies/"+made.ID+"/file?filename=film.mp4", mp4, "Content-Type", "application/octet-stream")

	type playback struct {
		Duration  float64
		Source    struct{ ConvertedURL string }
		Qualities []struct{ ID string }
	}
	p := into[playback](t, a.want(200, "GET", base+"/playback", ""))
	var ids []string
	for _, q := range p.Qualities {
		ids = append(ids, q.ID)
	}
	if got := strings.Join(ids, " "); got != "original 1080-8000 720-4000 480-1500 360-800" || p.Duration != 10 || p.Source.ConvertedURL != base+"/converted" {
		t.Errorf("playback: %s, %+v", got, p)
	}

	list := a.want(200, "GET", base+"/converted/p1/720-4000/index.m3u8", "").Body.String()
	if !strings.Contains(list, "\n2.ts\n") || strings.Contains(list, "3.ts") || !strings.Contains(list, "#EXTINF:2.000,") {
		t.Errorf("playlist:\n%s", list)
	}
	r := a.want(200, "GET", base+"/converted/p1/600-2500/1.ts", "")
	if r.Body.String() != "piece" || a.made.last.Quality != (transcode.Quality{Height: 600, Kbps: 2500}) || !strings.HasSuffix(a.made.last.Viewer, "/p1") {
		t.Errorf("piece %q for %+v", r.Body, a.made.last)
	}
	for _, bad := range []string{"720-4000/3.ts", "720-4000/-1.ts", "720-4000/x.ts", "720-4000/own.m3u8", "9999-4000/0.ts", "720-9999999/0.ts", "720/0.ts", "original/0.ts"} {
		a.want(404, "GET", base+"/converted/p1/"+bad, "")
	}
	a.want(401, "GET", base+"/converted/p1/720-4000/0.ts", "", "Cookie", "")
	a.want(204, "DELETE", base+"/converted/p1", "")
	if a.made.left != a.made.last.Viewer {
		t.Errorf("left %q", a.made.left)
	}
	a.made.err = transcode.ErrBusy
	a.want(503, "GET", base+"/converted/p1/720-4000/0.ts", "")

	a.made.broken = true
	if p := into[playback](t, a.want(200, "GET", base+"/playback", "")); len(p.Qualities) != 1 || p.Source.ConvertedURL != "" {
		t.Errorf("a file that cannot be examined: %+v", p)
	}
	a.want(204, "DELETE", "/api/v1/admin/movies/"+made.ID, "")
	if len(a.made.released) != 1 {
		t.Errorf("released %q", a.made.released)
	}
}
