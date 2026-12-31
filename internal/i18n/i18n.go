// Package i18n selects the interface language independently of the speech model.
package i18n

import (
	"strings"
	"sync/atomic"
)

// Recording and permission callbacks also read the current language.
var ukrainian atomic.Bool

func System(preferred []string) string {
	for _, tag := range preferred {
		base, _, _ := strings.Cut(strings.ReplaceAll(strings.ToLower(tag), "_", "-"), "-")
		if base == "uk" || base == "en" {
			return base
		}
	}
	return "en"
}

func Set(language string) {
	ukrainian.Store(language == "uk")
}

func T(uk, en string) string {
	if ukrainian.Load() {
		return uk
	}
	return en
}
