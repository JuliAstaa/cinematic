package router_test

import (
	"strings"
	"testing"
)

const (
	mp4 = "\x00\x00\x00\x20ftypisom first film"
	mkv = "\x1A\x45\xDF\xA3 a second, different film"
)

func TestUploadStreamReplaceDelete(t *testing.T) {
	a := newFileAPI(t)
	made := into[movie](t, a.want(201, "POST", "/api/v1/admin/movies", valid))
	base := "/api/v1/movies/" + made.ID
	upload := "/api/v1/admin/movies/" + made.ID + "/file?filename="
	a.want(409, "GET", base+"/playback", "")
	a.want(409, "GET", base+"/stream", "")

	binary := []string{"Content-Type", "application/octet-stream"}
	m := into[movie](t, a.want(200, "PUT", upload+"film.mp4", mp4, binary...))
	if m.Media.Status != "ready" || m.Media.Filename != "film.mp4" || len(a.files.all) != 1 {
		t.Fatalf("after upload: %+v, %d files", m.Media, len(a.files.all))
	}
	type playback struct{ Source struct{ Type, URL string } }
	if p := into[playback](t, a.want(200, "GET", base+"/playback", "")); p.Source.Type != "direct" || p.Source.URL != base+"/stream" {
		t.Errorf("source: %+v", p.Source)
	}
	r := a.want(206, "GET", base+"/stream", "", "Range", "bytes=4-7")
	if r.Body.String() != "ftyp" || r.Header().Get("Content-Type") != "video/mp4" {
		t.Errorf("range: %q as %s", r.Body, r.Header().Get("Content-Type"))
	}
	a.want(401, "GET", base+"/stream", "", "Cookie", "")

	// Editing details must not detach the stored file.
	edited := into[movie](t, a.want(200, "PUT", "/api/v1/admin/movies/"+made.ID, strings.Replace(valid, "rear-window.mkv", "other.mkv", 1)))
	if edited.Media.Status != "ready" || edited.Media.Filename != "film.mp4" {
		t.Errorf("after edit: %+v", edited.Media)
	}

	a.want(200, "PUT", upload+"better.mkv", mkv, binary...)
	if r := a.want(200, "GET", base+"/stream", ""); r.Body.String() != mkv || len(a.files.all) != 1 {
		t.Errorf("replacement: %q, %d files", r.Body, len(a.files.all))
	}
	a.want(204, "DELETE", "/api/v1/admin/movies/"+made.ID, "")
	if len(a.files.all) != 0 {
		t.Error("deleting a film should delete its file")
	}
}

func TestUploadRejections(t *testing.T) {
	a := newFileAPI(t)
	base := "/api/v1/admin/movies/stalker-1979/file?filename="
	a.want(422, "PUT", base+"film.mp4", "<html>not a film</html>")
	a.want(422, "PUT", base+"film.mkv", mp4)
	a.want(422, "PUT", base+"film.avi", mp4)
	a.want(422, "PUT", base+"..%2Ffilm.mp4", mp4)
	a.want(422, "PUT", base+"film.mp4", "")
	a.want(404, "PUT", "/api/v1/admin/movies/nope/file?filename=film.mp4", mp4)
	_, viewer := a.viewer("viewer")
	a.want(403, "PUT", base+"film.mp4", mp4, "Cookie", as(viewer))
	if len(a.files.all) != 0 {
		t.Error("rejected uploads should store nothing")
	}
	newAPI(t).want(501, "PUT", base+"film.mp4", mp4)
}
