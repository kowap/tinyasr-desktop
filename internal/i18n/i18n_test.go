package i18n

import "testing"

func TestLanguagePriority(t *testing.T) {
	defer Set("en")
	for _, tc := range []struct {
		pref   string
		system []string
		want   string
	}{
		{"", []string{"uk-UA", "en-US"}, "uk"},
		{"", []string{"pl", "UK_ua", "en"}, "uk"},
		{"", []string{"en-GB", "uk-UA"}, "en"},
		{"", []string{"ru"}, "en"},
		{"", nil, "en"},
		{"uk", []string{"en"}, "uk"},
		{"en", []string{"uk"}, "en"},
	} {
		if tc.pref == "" {
			tc.pref = System(tc.system)
		}
		Set(tc.pref)
		if got := T("uk", "en"); got != tc.want {
			t.Errorf("%q, %v: %s, want %s", tc.pref, tc.system, got, tc.want)
		}
	}
}
