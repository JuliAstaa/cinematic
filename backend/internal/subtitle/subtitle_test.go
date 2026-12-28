package subtitle

import (
	"reflect"
	"testing"

	"cinematheque/internal/model"
)

func TestParse(t *testing.T) {
	want := []model.Cue{{Start: 1.5, End: 3, Text: "Selamat pagi\n- Pagi & siang"}, {Start: 3661.25, End: 3662, Text: "<3 kamu"}}
	for name, in := range map[string]string{
		"srt":      "1\r\n00:00:01,500 --> 00:00:03,000\r\n<i>Selamat pagi</i>\r\n{\\an8}- Pagi & siang\r\n\r\n2\r\n01:01:01,250 --> 01:01:02,000\r\n<3 kamu\r\n",
		"vtt":      "WEBVTT\n\nNOTE hello\n\n00:01.500 --> 00:03.000 align:start\n<v Ann>Selamat pagi\n- Pagi &amp; siang\n\n01:01:01.250 --> 01:01:02.000\n&lt;3 kamu\n",
		"bom":      "\xEF\xBB\xBF1\n00:00:01,500 --> 00:00:03,000\nSelamat pagi\n- Pagi & siang\n\n2\n01:01:01,250 --> 01:01:02,000\n<3 kamu",
		"disorder": "2\n01:01:01,250 --> 01:01:02,000\n<3 kamu\n\n1\n00:00:01,500 --> 00:00:03,000\nSelamat pagi\n- Pagi & siang\n\n3\n00:00:09,000 --> 00:00:08,000\nbackwards\n\n4\n00:00:09,000 --> 00:00:10,000\n<b></b>\n",
	} {
		if got := Parse([]byte(in)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %+v", name, got)
		}
	}
	for name, in := range map[string]string{"cp1252": "1\n00:00:01,000 --> 00:00:02,000\ncaf\xe9\n", "utf16": "\xff\xfe" + utf16("1\n00:00:01,000 --> 00:00:02,000\ncafé\n")} {
		if got := Parse([]byte(in)); len(got) != 1 || got[0].Text != "café" {
			t.Errorf("%s: %+v", name, got)
		}
	}
	for _, in := range []string{"", "<html>Not found</html>", "[Script Info]\nTitle: x"} {
		if got := Parse([]byte(in)); len(got) != 0 {
			t.Errorf("%q: %+v", in, got)
		}
	}
}

func utf16(s string) string {
	var b []byte
	for _, r := range s {
		b = append(b, byte(r), byte(r>>8))
	}
	return string(b)
}

func TestLanguage(t *testing.T) {
	for in, want := range map[string][2]string{"ind": {"id", "Indonesian"}, "id": {"id", "Indonesian"}, "eng": {"en", "English"}, "pob": {"pt-BR", "Brazilian Portuguese"},
		"zht": {"zh-Hant", "Traditional Chinese"}, "msa": {"ms", "Malay"}, "": {"", ""}, "???": {"", ""}, "und": {"", ""}} {
		if got := Language(in); got != want[0] || got != "" && Label(got) != want[1] {
			t.Errorf("%q: %q %q", in, got, Label(got))
		}
	}
}
