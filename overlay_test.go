package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// При первом запуске папки данных ещё нет.
func TestWriteSoundCreatesDir(t *testing.T) {
	path, err := writeSound(filepath.Join(t.TempDir(), "tinyasr-desktop"), "start.wav", startWAV)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, startWAV) {
		t.Fatalf("записано %d байт, ошибка %v", len(got), err)
	}
}

func TestDraftTail(t *testing.T) {
	fits := func(s string) bool { return len([]rune(s)) <= 8 }
	if got := draftTail("нові слова", fits); got != "…і слова" {
		t.Fatalf("tail %q", got)
	}
	if got := draftTail("Привіт", fits); got != "Привіт" {
		t.Fatalf("short %q", got)
	}
}
