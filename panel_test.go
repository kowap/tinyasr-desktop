package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"tinyasr-desktop/internal/config"
	"tinyasr-desktop/internal/i18n"
)

func TestCancelRecordingButton(t *testing.T) {
	p := newPanel(config.Config{Lang: "en"})
	view := ui.NewTester(p.recordControl, panelW, 60)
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

func TestPanelPreferences(t *testing.T) {
	defer i18n.Set("en")
	cfg := config.Config{Lang: "uk", Keys: []uint16{config.DefaultKey}, Mode: config.ModeNormal}
	a := &app{dir: t.TempDir(), panel: newPanel(cfg)}
	a.cfg.Store(&cfg)
	p := a.panel
	p.systemLanguage.Set("uk")
	v := ui.NewTester(a.panelView, panelW, 620)
	defer v.Close()
	v.Frame()
	click := func(label string) {
		t.Helper()
		if err := v.Click(label); err != nil {
			t.Fatal(err, v.Texts())
		}
		v.Frame()
	}
	if v.HasText("Режим диктування") || !v.HasText("Українська") || v.HasText("Копіювати") {
		t.Fatal(v.Texts())
	}
	click("Налаштування")
	if !v.HasText("Як у системі") || !v.HasText("Буду за десять хвилин.") {
		t.Fatal(v.Texts())
	}
	for _, tc := range []struct{ title, mode string }{{"З переглядом", "preview"}, {"Після запису", "normal"}, {"Одразу в полі", "words"}} {
		click(tc.title)
		if got := a.cfg.Load().Mode; got != tc.mode {
			t.Fatalf("mode %q, want %q", got, tc.mode)
		}
	}
	before := a.cfg.Load()
	click("Мала")
	if !v.HasText("буду за десять хвилин.") {
		t.Fatal(v.Texts())
	}
	toggle, ok := v.AccessByRole(ui.RoleSwitch, "Крапка в кінці")
	if !ok {
		t.Fatal(v.Texts())
	}
	v.ClickAt(toggle.Bounds.Center())
	v.Frame()
	if !v.HasText("буду за десять хвилин") {
		t.Fatal(v.Texts())
	}
	if before.NoPeriod || before.Lowercase {
		t.Fatal("active take's settings changed")
	}
	p.interfaceLanguage.Set("en")
	v.Frame()
	if !v.HasText("Live preview") || !v.HasText("Interface language") || v.HasText("Налаштування") {
		t.Fatal(v.Texts())
	}
	saved, err := config.Load(a.dir)
	if err != nil || saved.Mode != "words" || saved.Lang != "uk" || saved.InterfaceLanguage != "en" || !saved.NoPeriod || !saved.Lowercase || len(saved.Keys) != 1 {
		t.Fatalf("%+v, %v", saved, err)
	}
	click("Back")
	p.last.Set("це довгий текст, який не вміщається в один рядок головної панелі, але копіюється повністю")
	v.Frame()
	click("Copy")
	if v.Clipboard() != p.last.Peek() {
		t.Fatalf("clipboard %q", v.Clipboard())
	}
	click("Speech language")
	if !v.HasText("Speech languages") {
		t.Fatal(v.Texts())
	}
	v.Key(0, ui.KeyEscape)
	v.Frame()
	click("Settings")
	p.interfaceLanguage.Set("")
	v.Frame()
	if !v.HasText("Як у системі") || a.cfg.Load().Lang != "uk" {
		t.Fatal(v.Texts())
	}
	v.Key(0, ui.KeyEscape)
	v.Frame()
	if v.HasText("Режим диктування") || !v.HasText("TinyASR") {
		t.Fatal(v.Texts())
	}
	p.systemLanguage.Set("en")
	v.Frame()
	if !v.HasText("Settings") || a.cfg.Load().InterfaceLanguage != "" {
		t.Fatal("system selection did not follow the system", v.Texts())
	}
}
