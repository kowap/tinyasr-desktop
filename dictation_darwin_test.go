package main

import (
	"slices"
	"strings"
	"testing"
	"unicode"

	"tinyasr-desktop/internal/asr"
	"tinyasr-desktop/internal/config"
)

// Feed the bundled sample through the real streaming engine, recording the
// text destined for the field without sending any events to a user's editor.
func TestDictationModes(t *testing.T) {
	engine, audio := engineForTest(t), sample(t)
	for _, mode := range modeCodes {
		t.Run(mode, func(t *testing.T) {
			take := &take{cfg: config.Config{Mode: mode, Lang: "en", Format: config.Format{Lowercase: true}}}
			var field, preview []string
			if mode == config.ModeWords {
				take.typer = liveTyper(func(text string) { field = append(field, text) })
			}
			update := take.liveUpdate(func(text string) { preview = append(preview, text) })
			session, err := asr.Start(engine, take.cfg.Lang, update)
			if err != nil {
				t.Fatal(err)
			}
			take.session = session
			for chunk := range slices.Chunk(audio, sampleRate/10) {
				session.Push(chunk)
			}
			final, err := take.transcript()
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(strings.ToLower(final), "ask not what your country can do for you") ||
				!strings.HasSuffix(final, ".") || !unicode.IsLower([]rune(final)[0]) {
				t.Fatalf("final %q", final)
			}
			switch mode {
			case config.ModeNormal:
				if update != nil {
					t.Error("unexpected draft callback")
				}
			case config.ModePreview:
				if len(preview) == 0 || len(field) > 0 {
					t.Fatal("preview did not stay in the widget")
				}
			case config.ModeWords:
				if len(preview) > 0 || len(field) < 2 || field[len(field)-1] != final {
					t.Fatal("field did not receive drafts followed by the final text")
				}
				field = field[:len(field)-1]
			}
			for _, v := range append(preview, field...) {
				if strings.HasSuffix(v, ".") && !strings.HasSuffix(v, "...") {
					t.Fatalf("period before key-up: %q", v)
				}
			}
		})
	}
}
