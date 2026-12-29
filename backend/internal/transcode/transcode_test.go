package transcode

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPlaylist(t *testing.T) {
	for duration, want := range map[float64]int{1: 1, 4: 1, 4.3: 1, 4.6: 2, 8: 2, 7200: 1800} {
		if got := Segments(duration); got != want {
			t.Errorf("%v s: %d segments, want %d", duration, got, want)
		}
	}
	if list := Playlist(8.3); !strings.Contains(list, "#EXTINF:4.300,\n1.ts\n#EXT-X-ENDLIST") {
		t.Error(list)
	}
}

func TestParseInfo(t *testing.T) {
	got, err := parseInfo([]byte(`{"streams":[{"width":1920,"height":800}],"format":{"duration":"61.5"}}`))
	if err != nil || got != (Info{61.5, 1080}) {
		t.Errorf("%+v, %v", got, err)
	}
	if _, err := parseInfo([]byte(`{"streams":[],"format":{"duration":"61.5"}}`)); err == nil {
		t.Error("sound alone was accepted")
	}
}

// TestConversion runs the real FFmpeg on a short film it draws itself.
func TestConversion(t *testing.T) {
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	tr, err := New(t.TempDir(), 1, quiet)
	if err != nil {
		t.Skip("FFmpeg is not installed")
	}
	defer tr.Close()
	film := filepath.Join(t.TempDir(), "film.mkv")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc=s=640x268:r=10:d=130", "-f", "lavfi", "-i", "sine=d=130", "-c:v", "libx264", "-preset", "ultrafast", "-c:a", "ac3", film).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	ctx := t.Context()
	link := func(context.Context) (string, error) { return film, nil }
	info, err := tr.Probe(ctx, "film", link)
	if err != nil || info.Height != 360 || info.Duration < 129 || info.Duration > 131 {
		t.Fatalf("%+v, %v", info, err)
	}

	job := Job{Viewer: "a", Key: "film", Quality: Quality{240, 500}, Link: link}
	begins := func(n int) string {
		t.Helper()
		f, err := tr.Segment(ctx, job, n)
		if err != nil {
			t.Fatalf("segment %d: %v", n, err)
		}
		defer f.Close()
		out, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "v", "-show_entries", "packet=pts_time,flags:stream=height", "-of", "csv=p=0", f.Name()).Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.SplitN(string(out), "\n", 2)[0]
	}
	first := begins(0)
	if !strings.Contains(first, "K") {
		t.Errorf("segment 0 does not begin with a key frame: %s", first)
	}
	// Reached by playing on, and by jumping there, a piece must carry the same film time.
	played := begins(1)
	if jumped := begins(20); jumped == played {
		t.Error("segments 1 and 20 begin at the same time")
	}
	if again := begins(1); again != played {
		t.Errorf("segment 1 begins at %s after a jump, %s before", again, played)
	}
	begins(Segments(info.Duration) - 1)

	begins(0)
	time.Sleep(2 * time.Second)
	tr.mu.Lock()
	r := tr.runs["a"]
	r.advance()
	if newest := r.newest; newest > 30 {
		t.Errorf("ran %d segments ahead", newest)
	}
	tr.mu.Unlock()

	other := job
	other.Viewer = "b"
	if _, err := tr.Segment(ctx, other, 0); !errors.Is(err, ErrBusy) {
		t.Errorf("second viewer: %v", err)
	}
	tr.mu.Lock()
	r.asked = time.Now().Add(-spare - time.Second)
	tr.mu.Unlock()
	if f, err := tr.Segment(ctx, other, 0); err != nil {
		t.Errorf("an idle conversion should give way: %v", err)
	} else {
		f.Close()
	}
	tr.Release("film")
	if len(tr.runs) != 0 {
		t.Error("still reading a released file")
	}
}
