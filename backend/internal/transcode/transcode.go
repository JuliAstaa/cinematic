// Package transcode converts films with FFmpeg while they are being watched. Only the
// part around the viewer exists on disk, and nothing is kept afterwards.
package transcode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	// SegmentSeconds is the length of one piece of converted film.
	SegmentSeconds = 4

	ahead   = 12               // segments made beyond the last one asked for
	behind  = 6                // segments kept for short jumps back
	reach   = 4                // segments worth waiting for rather than starting again
	expires = 90 * time.Second // without requests, the viewer has paused or gone
	spare   = 15 * time.Second // idle time after which a busy server takes the slot
	patient = 60 * time.Second // longest wait for one segment
)

var (
	// ErrBusy means as many films are being converted as the server allows.
	ErrBusy = errors.New("too many films are being converted")
	// ErrSuperseded means the same viewer has since jumped elsewhere.
	ErrSuperseded = errors.New("a newer request replaced this one")
)

// Quality limits a conversion. Films are never enlarged.
type Quality struct {
	Height int // of a 16:9 frame that the picture must fit inside
	Kbps   int // most video data per second
}

// Info is what FFprobe says about a file.
type Info struct {
	Duration float64 // seconds
	Height   int     // as Quality.Height, so a 1920×800 film counts as 1080
}

// Job says what to convert, and for whom.
type Job struct {
	Viewer  string // one viewer has one conversion at a time
	Key     string // identifies the file
	Quality Quality
	// Link returns an address FFmpeg can read the file from.
	Link func(context.Context) (string, error)
}

type Transcoder struct {
	dir   string
	limit int
	log   *slog.Logger
	done  chan struct{}

	mu    sync.Mutex
	runs  map[string]*run
	infos map[string]Info
	next  int
}

// run is one FFmpeg process, writing segments from start onwards into its own directory.
type run struct {
	job     Job
	dir     string
	start   int
	newest  int // last finished segment, start-1 before the first
	wanted  int
	asked   time.Time
	cmd     *exec.Cmd
	exited  chan struct{}
	failed  error // set before exited closes
	held    bool
	message *strings.Builder
}

// New checks that FFmpeg is installed. It empties dir, which must belong to it alone.
func New(dir string, limit int, log *slog.Logger) (*Transcoder, error) {
	for _, name := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(name); err != nil {
			return nil, err
		}
	}
	// Its own folder, so clearing leftovers can never touch anything else.
	dir = filepath.Join(dir, "cinematheque-segments")
	if err := errors.Join(os.RemoveAll(dir), os.MkdirAll(dir, 0o700)); err != nil {
		return nil, err
	}
	t := &Transcoder{dir: dir, limit: max(1, limit), log: log, done: make(chan struct{}), runs: map[string]*run{}, infos: map[string]Info{}}
	go t.watch()
	return t, nil
}

// Close stops every conversion.
func (t *Transcoder) Close() {
	close(t.done)
	t.mu.Lock()
	defer t.mu.Unlock()
	for viewer := range t.runs {
		t.stop(viewer)
	}
	_ = os.RemoveAll(t.dir)
}

// Probe reads a file's length and size. The answer is remembered under key.
func (t *Transcoder) Probe(ctx context.Context, key string, link func(context.Context) (string, error)) (Info, error) {
	t.mu.Lock()
	info, known := t.infos[key]
	t.mu.Unlock()
	if known {
		return info, nil
	}
	url, err := link(ctx)
	if err != nil {
		return Info{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-select_streams", "V:0", "-show_entries", "format=duration:stream=width,height", "-of", "json", url).Output()
	if err != nil {
		return Info{}, fmt.Errorf("ffprobe: %w", err)
	}
	if info, err = parseInfo(out); err != nil {
		return Info{}, err
	}
	t.mu.Lock()
	t.infos[key] = info
	t.mu.Unlock()
	return info, nil
}

func parseInfo(out []byte) (Info, error) {
	var p struct {
		Streams []struct{ Width, Height int }
		Format  struct{ Duration string }
	}
	if err := json.Unmarshal(out, &p); err != nil {
		return Info{}, err
	}
	seconds, _ := strconv.ParseFloat(p.Format.Duration, 64)
	if len(p.Streams) == 0 || !(seconds > 0) {
		return Info{}, errors.New("ffprobe: no picture or no length")
	}
	return Info{Duration: seconds, Height: max(p.Streams[0].Height, p.Streams[0].Width*9/16)}, nil
}

// Segments is how many pieces a film of this length has. A sliver at the end is left out,
// since the picture can stop a moment before the sound does.
func Segments(duration float64) int { return max(1, int((duration+SegmentSeconds-0.5)/SegmentSeconds)) }

// Playlist lists every piece of the film, including those not made yet.
func Playlist(duration float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:%d\n#EXT-X-MEDIA-SEQUENCE:0\n#EXT-X-PLAYLIST-TYPE:VOD\n#EXT-X-INDEPENDENT-SEGMENTS\n", SegmentSeconds+1)
	n := Segments(duration)
	for i := range n {
		length := float64(SegmentSeconds)
		if i == n-1 {
			length = duration - float64(i*SegmentSeconds)
		}
		fmt.Fprintf(&b, "#EXTINF:%.3f,\n%d.ts\n", length, i)
	}
	b.WriteString("#EXT-X-ENDLIST\n")
	return b.String()
}

// Segment returns piece n, starting or moving the viewer's conversion when needed.
// The caller closes the file.
func (t *Transcoder) Segment(ctx context.Context, job Job, n int) (*os.File, error) {
	ctx, cancel := context.WithTimeout(ctx, patient)
	defer cancel()
	r, err := t.claim(ctx, job, n)
	if err != nil {
		return nil, err
	}
	retried := false
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		exited := false
		select {
		case <-r.exited:
			exited = true // look for the file once more: it may have been the last one
		default:
		}
		if f, err := os.Open(r.file(n)); err == nil {
			return f, nil
		}
		t.mu.Lock()
		current := t.runs[job.Viewer] == r
		t.mu.Unlock()
		if !current {
			return nil, ErrSuperseded
		}
		if exited {
			if retried {
				return nil, fmt.Errorf("ffmpeg made no segment %d: %w: %s", n, r.failed, r.message)
			}
			// For example, storage dropped the connection during a long pause.
			retried = true
			if r, err = t.restart(ctx, job, n, r); err != nil {
				return nil, err
			}
			continue
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-t.done:
			return nil, ErrSuperseded
		case <-tick.C:
		}
	}
}

// Release stops everything that reads a file, so that it can be deleted.
func (t *Transcoder) Release(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.infos, key)
	for viewer, r := range t.runs {
		if r.job.Key == key {
			t.stop(viewer)
		}
	}
}

// Leave ends a viewer's conversion, making room for others at once.
func (t *Transcoder) Leave(viewer string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.stop(viewer)
}

// claim finds the run that will produce segment n, or starts one.
func (t *Transcoder) claim(ctx context.Context, job Job, n int) (*run, error) {
	t.mu.Lock()
	if r := t.runs[job.Viewer]; r != nil && r.job.Key == job.Key && r.job.Quality == job.Quality {
		r.advance()
		if _, err := os.Stat(r.file(n)); err == nil || n > r.newest && n <= r.newest+reach {
			r.wanted, r.asked = n, time.Now()
			r.hold(false)
			t.mu.Unlock()
			return r, nil
		}
	}
	old := t.runs[job.Viewer]
	t.mu.Unlock()
	return t.restart(ctx, job, n, old)
}

// restart replaces the viewer's run, unless another request already did.
func (t *Transcoder) restart(ctx context.Context, job Job, n int, old *run) (*run, error) {
	url, err := job.Link(ctx)
	if err != nil {
		return nil, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	select {
	case <-t.done:
		return nil, ErrSuperseded
	default:
	}
	if t.runs[job.Viewer] != old {
		return nil, ErrSuperseded
	}
	t.stop(job.Viewer)
	if len(t.runs) >= t.limit && !t.makeRoom() {
		return nil, ErrBusy
	}
	t.next++
	r := &run{job: job, dir: filepath.Join(t.dir, strconv.Itoa(t.next)), start: n, newest: n - 1, wanted: n, asked: time.Now(), exited: make(chan struct{}), message: &strings.Builder{}}
	if err := os.Mkdir(r.dir, 0o700); err != nil {
		return nil, err
	}
	r.cmd = exec.Command("ffmpeg", arguments(url, r.dir, n, job.Quality)...)
	r.cmd.Stderr = &limited{b: r.message, left: 2000}
	if err := r.cmd.Start(); err != nil {
		_ = os.RemoveAll(r.dir)
		return nil, err
	}
	go func() {
		r.failed = r.cmd.Wait()
		close(r.exited)
	}()
	t.runs[job.Viewer] = r
	t.log.Info("converting", "file", job.Key, "height", job.Quality.Height, "kbps", job.Quality.Kbps, "from", n*SegmentSeconds)
	return r, nil
}

func arguments(url, dir string, n int, q Quality) []string {
	from, rate := strconv.Itoa(n*SegmentSeconds), strconv.Itoa(q.Kbps)+"k"
	args := []string{"-nostdin", "-hide_banner", "-v", "error", "-ss", from}
	if strings.HasPrefix(url, "http") {
		args = append(args, "-reconnect", "1")
	}
	return append(args, "-i", url,
		"-map", "0:V:0", "-map", "0:a:0?", "-sn", "-dn",
		"-vf", fmt.Sprintf("scale='min(iw,%d)':'min(ih,%d)':force_original_aspect_ratio=decrease:force_divisible_by=2,format=yuv420p", (q.Height*16/9+1)/2*2, q.Height),
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "21", "-maxrate", rate, "-bufsize", strconv.Itoa(2*q.Kbps)+"k",
		"-force_key_frames", fmt.Sprintf("expr:gte(t,n_forced*%d)", SegmentSeconds),
		"-c:a", "aac", "-ac", "2", "-ar", "48000", "-b:a", "160k",
		// Every run stamps its pieces with film time, so they join up after a jump. The
		// extra seconds keep the first ones above zero, or FFmpeg would shift that run.
		"-output_ts_offset", strconv.Itoa(n*SegmentSeconds+10),
		"-f", "hls", "-hls_time", strconv.Itoa(SegmentSeconds), "-hls_list_size", "3", "-hls_flags", "temp_file",
		"-start_number", strconv.Itoa(n), "-hls_segment_filename", filepath.Join(dir, "%d.ts"), filepath.Join(dir, "own.m3u8"))
}

// makeRoom ends the conversion that has gone unused the longest. Its viewer, if still
// there, gets a new one on their next request.
func (t *Transcoder) makeRoom() bool {
	var idlest string
	since := time.Now().Add(-spare)
	for viewer, r := range t.runs {
		if r.asked.Before(since) {
			idlest, since = viewer, r.asked
		}
	}
	if idlest == "" {
		return false
	}
	t.stop(idlest)
	return true
}

// stop ends a viewer's run and removes its files. The caller holds the lock.
func (t *Transcoder) stop(viewer string) {
	r := t.runs[viewer]
	if r == nil {
		return
	}
	delete(t.runs, viewer)
	_ = r.cmd.Process.Kill() // works on a held process too
	<-r.exited
	_ = os.RemoveAll(r.dir)
}

// watch keeps each run a little ahead of its viewer, and ends abandoned ones.
func (t *Transcoder) watch() {
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-t.done:
			return
		case <-tick.C:
		}
		t.mu.Lock()
		for viewer, r := range t.runs {
			if time.Since(r.asked) > expires {
				t.stop(viewer)
				continue
			}
			r.advance()
			r.hold(r.newest >= r.wanted+ahead)
			r.trim()
		}
		t.mu.Unlock()
	}
}

func (r *run) file(n int) string { return filepath.Join(r.dir, strconv.Itoa(n)+".ts") }

func (r *run) advance() {
	for {
		if _, err := os.Stat(r.file(r.newest + 1)); err != nil {
			return
		}
		r.newest++
	}
}

// hold pauses or continues FFmpeg.
func (r *run) hold(on bool) {
	if r.held == on {
		return
	}
	signal := syscall.SIGCONT
	if on {
		signal = syscall.SIGSTOP
	}
	if r.cmd.Process.Signal(signal) == nil {
		r.held = on
	}
}

func (r *run) trim() {
	_ = filepath.WalkDir(r.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if n, err := strconv.Atoi(strings.TrimSuffix(d.Name(), ".ts")); err == nil && n < r.wanted-behind {
			_ = os.Remove(path)
		}
		return nil
	})
}

// limited keeps the start of FFmpeg's messages and drops the rest.
type limited struct {
	b    *strings.Builder
	left int
}

func (l *limited) Write(p []byte) (int, error) {
	take := min(len(p), l.left)
	l.b.Write(p[:take])
	l.left -= take
	return len(p), nil
}
