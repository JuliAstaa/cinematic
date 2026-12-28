// Package subtitle reads SRT and WebVTT files.
package subtitle

import (
	"cmp"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"

	"cinematheque/internal/model"
)

var (
	timing = regexp.MustCompile(`^\s*(?:(\d+):)?(\d{1,2}):(\d{1,2})[,.](\d{1,3})\s*-->\s*(?:(\d+):)?(\d{1,2}):(\d{1,2})[,.](\d{1,3})`)
	markup = regexp.MustCompile(`</?[A-Za-z][^>]*>|<\d[\d:.]*>|\{\\[^}]*\}`) // <i>, <00:01.000>, {\an8}
)

// Parse returns the dialogue in order of time, without styling. It returns nothing
// when the data is not a subtitle file.
func Parse(data []byte) []model.Cue {
	lines := strings.Split(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(decode(data)), "\n")
	var cues []model.Cue
	for i := 0; i < len(lines); i++ {
		t := timing.FindStringSubmatch(lines[i])
		if t == nil {
			continue
		}
		var text []string
		for i+1 < len(lines) && strings.TrimSpace(lines[i+1]) != "" {
			i++
			if s := strings.TrimSpace(html.UnescapeString(markup.ReplaceAllString(lines[i], ""))); s != "" {
				text = append(text, s)
			}
		}
		c := model.Cue{Start: seconds(t[1:5]), End: seconds(t[5:9]), Text: strings.Join(text, "\n")}
		if c.Text != "" && c.End > c.Start {
			cues = append(cues, c)
		}
	}
	slices.SortStableFunc(cues, func(a, b model.Cue) int { return cmp.Compare(a.Start, b.Start) })
	return cues
}

// seconds takes hours, minutes, seconds and a decimal fraction.
func seconds(p []string) float64 {
	h, _ := strconv.Atoi(p[0])
	m, _ := strconv.Atoi(p[1])
	s, _ := strconv.ParseFloat(p[2]+"."+p[3], 64)
	return float64(h*3600+m*60) + s
}

// decode turns the encodings subtitle files come in into UTF-8. A file that is not
// Unicode is taken for Windows-1252, which suits Indonesian and Western Europe.
func decode(data []byte) string {
	out, _, err := transform.Bytes(unicode.BOMOverride(transform.Nop), data)
	if err != nil {
		out = data
	}
	if !utf8.Valid(out) {
		out, _ = charmap.Windows1252.NewDecoder().Bytes(out)
	}
	return string(out)
}
