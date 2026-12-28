package subtitle

import (
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

// OpenSubtitles has a few codes of its own.
var special = map[string]string{"pob": "pt-BR", "zht": "zh-Hant", "zhe": "zh", "spl": "es-419"}

// Language tidies a language code, so "ind" becomes "id". It returns "" for unknown ones.
func Language(code string) string {
	if s, ok := special[code]; ok {
		return s
	}
	t, err := language.Parse(code)
	if err != nil || t == language.Und || Label(t.String()) == "" {
		return ""
	}
	return t.String()
}

// Label names a language in English.
func Label(code string) string {
	t, err := language.Parse(code)
	if err != nil {
		return ""
	}
	return display.English.Tags().Name(t)
}
