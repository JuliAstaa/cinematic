package wikipedia

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

// These replies are cut down from real ones.
const (
	articles = `{"query":{"pages":[
		{"index":3,"title":"Diary of a Wimpy Kid (novel)","extract":"A novel.","pageprops":{"wikibase_item":"Q3"}},
		{"index":1,"title":"Diary of a Wimpy Kid (2021 film)","extract":"Diary of a Wimpy Kid is a 2021 animated comedy film.","pageprops":{"wikibase_item":"Q2"}},
		{"index":4,"title":"Diary of a Wimpy Kid (film series)","extract":"A series.","pageprops":{"wikibase_item":"Q4"}},
		{"index":2,"title":"Diary of a Wimpy Kid (2010 film)","extract":"Diary of a Wimpy Kid is a 2010 American comedy film.\nMore.","pageprops":{"wikibase_item":"Q1"},
			"original":{"source":"https://upload.wikimedia.org/p.jpg?utm_source=x","width":260}}]}}`
	claims = `{"entities":{"Q3":{"claims":{}},"Q2":{"claims":{"P57":[]  ,"P31":[{"rank":"normal","mainsnak":{"datavalue":{"value":{"id":"Q11424"}}}}]}},
		"Q4":{"claims":{"P57":[{"rank":"normal","mainsnak":{"datavalue":{"value":{"id":"Q10"}}}}]}},
		"Q1":{"claims":{"P57":[{"rank":"normal","mainsnak":{"datavalue":{"value":{"id":"Q10"}}}}],"P161":[{"rank":"normal","mainsnak":{"datavalue":{"value":{"id":"Q11"}}}},{"rank":"normal","mainsnak":{"snaktype":"somevalue"}}],
			"P136":[{"rank":"normal","mainsnak":{"datavalue":{"value":{"id":"Q12"}}}}],"P2047":[{"rank":"normal","mainsnak":{"datavalue":{"value":{"amount":"+92","unit":"http://www.wikidata.org/entity/Q7727"}}}}],
			"P444":[{"rank":"normal","mainsnak":{"datavalue":{"value":"54%"}}},{"rank":"normal","mainsnak":{"datavalue":{"value":"5.5/10"}}}]}}}}`
	labels = `{"entities":{"Q10":{"labels":{"en":{"value":"Thor Freudenthal"}}},"Q11":{"labels":{"en":{"value":"Zachary Gordon"}}},"Q12":{"labels":{"en":{"value":"family film"}}}}}`
)

func serve(t *testing.T, h http.HandlerFunc) *Client {
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := New()
	c.Articles, c.Facts = srv.URL, srv.URL
	return c
}

func TestSearch(t *testing.T) {
	var asked []string
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.FormValue("generator") != "":
			asked = append(asked, r.FormValue("gsrsearch"))
			if strings.Contains(r.FormValue("gsrsearch"), "1999") {
				fmt.Fprint(w, `{"batchcomplete":true}`)
				return
			}
			fmt.Fprint(w, articles)
		case r.FormValue("props") == "claims":
			fmt.Fprint(w, claims)
		default:
			fmt.Fprint(w, labels)
		}
	})
	got, err := c.Search(context.Background(), "Diary of a Wimpy Kid 2010")
	if err != nil || len(got) != 2 {
		t.Fatalf("%+v, %v", got, err)
	}
	want := model.MetadataResult{ExternalID: 1, Title: "Diary of a Wimpy Kid", OriginalTitle: "Diary of a Wimpy Kid", Overview: "Diary of a Wimpy Kid is a 2010 American comedy film.",
		ReleaseYear: 2010, Runtime: 92, Rating: 5.5, Genres: []string{"Comedy", "Family"}, Director: "Thor Freudenthal", Cast: []string{"Zachary Gordon"}, PosterURL: "https://upload.wikimedia.org/p.jpg"}
	if !reflect.DeepEqual(got[0], want) {
		t.Errorf("got  %+v\nwant %+v", got[0], want)
	}
	if got, err := c.Search(context.Background(), "Diary of a Wimpy Kid 1999"); err != nil || len(got) != 2 || asked[len(asked)-1] != "Diary of a Wimpy Kid film" {
		t.Errorf("a wrong year should be dropped: %d results, %v, asked %q", len(got), err, asked)
	}
}

func TestFailures(t *testing.T) {
	for name, h := range map[string]http.HandlerFunc{
		"busy":      func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(429) },
		"api error": func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `{"error":{"info":"nope"}}`) },
		"not JSON":  func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `<html>`) },
	} {
		if _, err := serve(t, h).Search(context.Background(), "x"); !errors.Is(err, repository.ErrLookupUnavailable) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSummaryKeepsWholeSentences(t *testing.T) {
	if got := summary(strings.Repeat("Ten chars. ", 100)); len(got) > maxOverview || !strings.HasSuffix(got, "chars.") {
		t.Errorf("%d characters, ending %q", len(got), got[len(got)-10:])
	}
}
