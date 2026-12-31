package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"tinyasr-desktop/internal/config"
)

func TestCancelRecordingButton(t *testing.T) {
	p := newPanel(config.Config{Lang: "en"})
	view := ui.NewTester(p.header, panelW, 60)
	defer view.Close()
	view.Frame()
	const label = "Cancel recording"
	if view.HasText(label) {
		t.Fatal("cancel button visible while idle")
	}
	for range 2 {
		cancel := make(chan struct{}, 1)
		p.cancelRecording.Set(cancel)
		view.Frame()
		if err := view.Click(label); err != nil {
			t.Fatal(err, view.Texts())
		}
		select {
		case <-cancel:
		default:
			t.Fatal("cancel was not sent to the current recording")
		}
		p.cancelRecording.Set(nil)
		view.Frame()
		if view.HasText(label) {
			t.Fatal("cancel button visible after stop")
		}
	}
}
