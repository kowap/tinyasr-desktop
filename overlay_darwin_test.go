package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestOverlayPlacement(t *testing.T) {
	area := mygo.Rectangle{X: -1440, Y: -200, Width: 1440, Height: 900}
	for _, live := range []bool{false, true} {
		w := overlayWidth(live)
		x, y := placeOverlay(area, w, -500, 200, 280)
		if x+w/2 != -500 || 200-(y+overlayH-margin) != 10 {
			t.Errorf("above field: %d,%d", x, y)
		}
		x, y = placeOverlay(area, w, -1439, -190, -130)
		if x != area.X || y+margin-(-130) != 10 {
			t.Errorf("top left: %d,%d", x, y)
		}
		x, y = placeOverlay(area, w, -1, 680, 700)
		if x+w != 0 || y+overlayH > 700 {
			t.Errorf("bottom right: %d,%d", x, y)
		}
	}
}

func TestOverlayOnlyShowsPreviewWords(t *testing.T) {
	for _, glass := range []bool{true, false} {
		wave := newWaveView()
		view := ui.NewTester(wave.build, float32(overlayWidth(true)), overlayH)
		view.SetNativeGlass(glass)
		wave.reset(func() float32 { return .65 }, true)
		wave.visible.Set(true)
		view.Advance(time.Second)
		if view.HasText("Speak…") || len(view.Texts()) != 0 {
			t.Fatal(view.Texts())
		}
		wave.words.Set("Буду за десять хвилин")
		view.Frame()
		r, ok := view.Find(wave.words.Peek())
		if !ok || r.W > textW || r.H > pillH {
			t.Fatal(r, view.Texts())
		}
		wave.live.Set(false)
		view.Frame()
		if view.HasText(wave.words.Peek()) {
			t.Fatal(view.Texts())
		}
		view.Close()
	}
}
