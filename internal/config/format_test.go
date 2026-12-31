package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFormat(t *testing.T) {
	for _, tc := range []struct {
		input, upper, lower string
	}{
		{"буду за десять хвилин", "Буду за десять хвилин.", "буду за десять хвилин"},
		{"Їду до Львова.", "Їду до Львова.", "їду до Львова"},
		{"  «є час?»  ", "  «Є час?»  ", "  «є час?»  "},
		{"“hello, World.”", "“Hello, World.”", "“hello, World”"},
		{" (ґанок)\n", " (Ґанок).\n", " (ґанок)\n"},
		{"12 яблук!  ", "12 Яблук!  ", "12 яблук!  "},
		{"3.14", "3.14.", "3.14"},
		{"сьогодні…", "Сьогодні…", "сьогодні…"},
		{"ready...", "Ready...", "ready..."},
		{"план. Ще одне.", "План. Ще одне.", "план. Ще одне"},
		{"так, дякую 😊", "Так, дякую 😊", "так, дякую 😊"},
		{"你好。", "你好。", "你好。"},
		{"", "", ""}, {" \t ", " \t ", " \t "},
	} {
		for format, want := range map[Format]string{{}: tc.upper, {Lowercase: true, NoPeriod: true}: tc.lower} {
			if got := format.Apply(tc.input, true); got != want {
				t.Errorf("format %+v of %q = %q, want %q", format, tc.input, got, want)
			}
		}
	}
}

func TestFormatCombinations(t *testing.T) {
	for _, tc := range []struct {
		format       Format
		draft, final string
	}{
		{Format{}, "Hello", "Hello."},
		{Format{Lowercase: true}, "hello", "hello."},
		{Format{NoPeriod: true}, "Hello", "Hello"},
		{Format{NoPeriod: true, Lowercase: true}, "hello", "hello"},
	} {
		for _, in := range []string{"hello", "Hello."} {
			if got := tc.format.Apply(in, false); got != tc.draft {
				t.Errorf("%q draft = %q", in, got)
			}
			if got := tc.format.Apply(in, true); got != tc.final {
				t.Errorf("%q final = %q", in, got)
			}
		}
	}
}

func TestLegacySettingsAndRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"key":100,"lang":"uk","mode":"words","interfaceLanguage":"bad","paste":"ctrl-v"}`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	want := Config{Keys: []uint16{100}, Lang: "uk", Mode: ModeWords, Paste: "ctrl-v"}
	if err != nil || !reflect.DeepEqual(cfg, want) {
		t.Fatalf("migration: %+v, %v", cfg, err)
	}
	want.InterfaceLanguage = "en"
	want.Format = Format{Lowercase: true, NoPeriod: true}
	if err := Save(dir, want); err != nil {
		t.Fatal(err)
	}
	if cfg, err = Load(dir); err != nil || !reflect.DeepEqual(cfg, want) {
		t.Fatalf("round trip: %+v, %v", cfg, err)
	}
}
