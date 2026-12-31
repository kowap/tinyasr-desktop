package config

import (
	"strings"
	"unicode"
)

// Format's zero value gives existing installations an initial capital and a period.
type Format struct {
	Lowercase bool `json:"lowercase,omitempty"`
	NoPeriod  bool `json:"noPeriod,omitempty"`
}

// Apply formats a whole utterance. Streaming drafts never get a final period.
func (f Format) Apply(text string, final bool) string {
	r := []rune(text)
	for i, c := range r {
		if unicode.IsLetter(c) {
			if f.Lowercase {
				r[i] = unicode.ToLower(c)
			} else {
				r[i] = unicode.ToUpper(c)
			}
			break
		}
	}
	last := len(r) - 1
	for last >= 0 && unicode.IsSpace(r[last]) {
		last--
	}
	end := last
	for end >= 0 && (unicode.IsSpace(r[end]) || strings.ContainsRune("»”’\"')]}」』", r[end])) {
		end--
	}
	if end < 0 {
		return text
	}
	wantPeriod := final && !f.NoPeriod
	switch {
	case !wantPeriod && r[end] == '.' && (end == 0 || r[end-1] != '.'):
		r = append(r[:end], r[end+1:]...)
	case wantPeriod && (unicode.IsLetter(r[end]) || unicode.IsNumber(r[end]) || unicode.IsMark(r[end])):
		return string(r[:last+1]) + "." + string(r[last+1:])
	}
	return string(r)
}
