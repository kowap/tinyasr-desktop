package main

import (
	"bytes"
	"image/color"
	"image/png"
	"slices"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"tinyasr-desktop/internal/config"
	"tinyasr-desktop/internal/i18n"
)

const (
	panelW  = 350
	panelH  = 160 // начальная, дальше окно подгоняется под содержимое
	repoURL = "https://github.com/kowap/tinyasr-desktop"
)

var (
	modeCodes = []string{config.ModeNormal, config.ModePreview, config.ModeWords}

	gearIcon  = lineIcon(`<path d="M7.4 1.6h3.2l.45 2 1.35.8 2-.6L16 6.5l-1.5 1.4v2.2l1.5 1.4-1.6 2.7-2-.6-1.35.8-.45 2H7.4l-.45-2-1.35-.8-2 .6L2 11.5l1.5-1.4V7.9L2 6.5l1.6-2.7 2 .6 1.35-.8z"/><circle cx="9" cy="9" r="2.55"/>`)
	globeIcon = lineIcon(`<g stroke-width="1.2"><circle cx="9" cy="9" r="7.2"/><ellipse cx="9" cy="9" rx="3" ry="7.2"/><path d="M2 9h14M3 5.3q6 2.2 12 0M3 12.7q6-2.2 12 0"/></g>`)
	backIcon  = lineIcon(`<path d="M11.5 3.5 6 9l5.5 5.5"/>`)
	moreIcon  = lineIcon(`<path d="M3 9h.1M9 9h.1M15 9h.1" stroke-width="2.8"/>`)
	checkIcon = lineIcon(`<path d="M4 9.5l3 3 7-8" stroke-width="2"/>`)
	downIcon  = lineIcon(`<path d="M5 7l4 4 4-4"/>`)
	copyIcon  = lineIcon(`<rect x="6.5" y="6.5" width="8.5" height="8.5" rx="2"/><path d="M11.5 4.5v-.5a1.5 1.5 0 0 0-1.5-1.5H4A1.5 1.5 0 0 0 2.5 4v6A1.5 1.5 0 0 0 4 11.5h.5"/>`)
)

func lineIcon(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

// menuIcon — значок строки меню: волна и под ней «asr».
var menuIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 22 18" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round"><path stroke-width="1.5" d="M3 4.5v2M7 2.5v6M11 1v9M15 3v5M19 4.5v2"/><path stroke-width="1.1" d="M7.7 13.62C6.3 11.82 4.5 13.18 4.5 14.75S6.3 17.68 7.7 15.88M7.9 12.5v4.5M12.7 13.04C10.7 11.82 9.1 14.07 11.2 14.75S11.7 17.68 9.7 16.46M14.5 12.5v4.5M14.5 14.53C15.1 12.5 16.5 12.28 17.5 12.95"/></svg>`))

// trayState — то, что показывает значок.
type trayState int

const (
	stateIdle trayState = iota
	stateRecording
	stateWarning
)

// iconPNG рисует значок. Обычный — шаблон: macOS сама красит его под строку меню.
func iconPNG(state trayState) (data []byte, template bool) {
	var c color.Color = color.Black
	switch state {
	case stateRecording:
		c = color.NRGBA{R: 255, G: 69, B: 58, A: 255}
	case stateWarning:
		c = color.NRGBA{R: 255, G: 159, B: 10, A: 255}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, menuIcon.Image(44, 36, c)) // в буфер PNG пишется без ошибок
	return b.Bytes(), state == stateIdle
}

// panel — окно под значком. Сигналы меняются только на главном потоке.
type panel struct {
	win *mygo.Window

	message           *ui.Signal[string] // пусто, когда всё в порядке
	cancelRecording   *ui.Signal[chan struct{}]
	keys              *ui.Signal[[]uint16]
	capturing         *ui.Signal[bool]
	mode              *ui.Signal[int]
	lang              *ui.Signal[string]
	languages         languageManager
	settings          *ui.Signal[bool]
	interfaceLanguage *ui.Signal[string]
	systemLanguage    *ui.Signal[string]
	initial           *ui.Signal[int]
	period            *ui.Signal[bool]
	level             func() float32
	last              *ui.Signal[string]
	trigger           *ui.Signal[string] // Linux: сочетание, назначенное системой
	paste             *ui.Signal[string] // Linux: чем вставлять
	glass             *ui.Signal[bool]   // Linux: фон за окном размыт

	captured time.Time // когда закончилось назначение клавиши
	opened   int       // сколько раз открывали панель
	menuOpen bool      // открыто меню выбора: фокус у него, а не у панели
}

func newPanel(cfg config.Config) *panel {
	initial := 0
	if cfg.Lowercase {
		initial = 1
	}
	return &panel{
		message:           ui.NewSignal(""),
		cancelRecording:   ui.NewSignal[chan struct{}](nil),
		keys:              ui.NewSignalFunc(cfg.Keys, slices.Equal),
		capturing:         ui.NewSignal(false),
		mode:              ui.NewSignal(max(0, slices.Index(modeCodes, cfg.Mode))),
		settings:          ui.NewSignal(false),
		interfaceLanguage: ui.NewSignal(cfg.InterfaceLanguage),
		systemLanguage:    ui.NewSignal("en"),
		initial:           ui.NewSignal(initial),
		period:            ui.NewSignal(!cfg.NoPeriod),
		lang:              ui.NewSignal(cfg.Lang),
		languages:         newLanguageManager(),
		last:              ui.NewSignal(""),
		trigger:           ui.NewSignal(""),
		paste:             ui.NewSignal(cfg.Paste),
		glass:             ui.NewSignal(false),
	}
}

// keyCaptured вызывается на главном потоке, когда клавиша назначена или отменена.
func (p *panel) keyCaptured(codes []uint16) {
	p.keys.Set(codes)
	p.capturing.Set(false)
	p.captured = time.Now()
}

func (a *app) showPanel() {
	if a.panel.win == nil {
		a.togglePanel()
	}
}

func (a *app) togglePanel() {
	p := a.panel
	if p.win != nil {
		p.win.Close()
		return
	}
	p.opened++
	p.win = a.newPanelWindow()
	p.win.OnClosed(func() {
		p.win = nil
		p.settings.Set(false)
		p.languages.close()
		// Иначе следующий нажатый модификатор молча стал бы клавишей записи.
		if p.capturing.Peek() {
			p.capturing.Set(false)
			a.cancelCapture()
		}
	})
}

var (
	box     = s.Of(s.Width(panelW), s.NoShrink(true), s.PaddingX(18), s.PaddingY(16), s.FontSize(14))
	row     = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(9))
	card    = s.Of(s.Padding(4), s.Radius(10), s.Background(s.RGBA(127, 127, 127, 0.1)))
	setting = s.Of(row, s.MinHeight(44))
	grow    = s.Grow(1)
	label   = s.Of(grow, s.FontWeight(500))
	heading = s.Of(s.FontSize(16), s.FontWeight(s.Semibold))
	hint    = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))

	badge      = s.Of(s.Width(33), s.Height(33), s.Radius(10), s.Align(s.Center), s.Justify(s.Center))
	iconButton = s.Of(s.Width(31), s.Height(31), s.Radius(16), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.RGBA(128, 128, 128, 0.09)), hoverRow)
	picker     = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Padding(4), s.Radius(8), hoverRow)
	keyRow     = s.Of(s.Direction(s.Horizontal), s.Gap(3), s.Padding(2), s.Radius(8), hoverRow)
	updateLink = s.Of(s.Padding(3), s.Radius(6), s.FontSize(11), s.TextColor(s.Palette.Accent),
		s.Hover(s.Background(s.RGBA(10, 132, 255, 0.18))))
	keycap = s.Of(s.Direction(s.Horizontal), s.Height(23), s.Align(s.Center), s.Justify(s.Center), s.Gap(4),
		s.PaddingX(6), s.Radius(6), s.Background(s.RGBA(127, 127, 127, 0.1)),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.FontWeight(s.Semibold), s.FontSize(13))
	side = s.FontSize(12)
)

func iconBtn(icon *ui.SVG, name string, click func()) {
	ui.ButtonBase().Label(name).Tooltip(name).Style(iconButton).OnClick(click).Children(func() {
		ui.Icon(icon).Style(s.Width(18), s.Height(18))
	})
}

func (p *panel) locale() string {
	if lang := p.interfaceLanguage.Get(); lang != "" {
		return lang
	}
	return p.systemLanguage.Get()
}

func (p *panel) format() config.Format {
	return config.Format{Lowercase: p.initial.Get() == 1, NoPeriod: !p.period.Get()}
}

// Captured keys can arrive after the window closes, so their handler saves them directly.
func (p *panel) config() config.Config {
	return config.Config{
		Keys: p.keys.Peek(), Lang: p.lang.Get(), Mode: modeCodes[p.mode.Get()], Paste: p.paste.Get(),
		InterfaceLanguage: p.interfaceLanguage.Get(), Format: p.format(),
	}
}

func (a *app) panelView() {
	p := a.panel
	c := ui.Current()
	panelTheme(c)
	c.Root().Style(s.Background(s.Transparent))
	vibrant := c.Vibrancy()

	// One writer for the entire snapshot, even while waiting for keyboard access.
	first := true
	ui.Effect(func() {
		cfg := p.config()
		if !first {
			a.save(cfg)
		}
		first = false
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		if p.capturing.Peek() || time.Since(p.captured) < 300*time.Millisecond {
			return
		}
		switch {
		case p.languages.open.Peek():
			p.languages.close()
		case p.settings.Peek():
			p.settings.Set(false)
		case p.win != nil:
			p.win.Close()
		}
	})

	content := ui.Column().Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return box
		}
		return s.Of(box, p.background())
	})).Children(func() {
		ui.DynamicOn(p.locale, func(code string) {
			i18n.Set(code)
			ui.Show(p.languages.open, func() {
				ui.Column().Style(s.Gap(10), s.Height(390)).Children(a.languageView)
			}, func() {
				ui.Show(p.settings, a.settingsView, p.home)
			})
		})
	})
	a.fitPanel(content)
}

func (p *panel) home() {
	ui.Row().Style(row).Children(func() {
		ui.Column().Style(badge).Draw(func(dc *ui.Painter, r ui.Rect) {
			dc.FillGradient(r, ui.LinearGradient{From: s.RGB(66, 180, 255), To: s.RGB(44, 60, 230), Angle: 145}, 10)
		}).Children(p.badgeWave)
		ui.Text("TinyASR").Style(heading, s.FontSize(17), grow)
		ui.ButtonBase().Label(i18n.T("Мова диктування", "Speech language")).Style(picker).
			OnClick(func() { p.languages.open.Set(true) }).Children(func() {
			ui.Icon(globeIcon).Style(s.Width(15), s.Height(15))
			ui.Text(func() string { return speechName(p.lang.Get()) }).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.MaxWidth(109), s.MaxLines(1)).TooltipTruncated()
			ui.Icon(downIcon).Style(s.Width(14), s.Height(14))
		})
		iconBtn(gearIcon, i18n.T("Налаштування", "Settings"), func() { p.settings.Set(true) })
	})
	ui.Column().Style(s.PaddingTop(18), s.Align(s.Center), s.Gap(8)).Children(func() {
		p.waveform()
		p.recordControl()
	})
	ui.Show(func() bool { return p.last.Get() != "" }, func() {
		ui.Box().Style(s.Height(17))
		ui.Divider()
		ui.Row().Style(row, s.PaddingTop(8)).Children(func() {
			ui.Text(p.last).Style(label, s.Basis(0), s.MaxLines(1))
			copied := ui.NewSignal(false)
			ui.Show(copied, func() {
				ui.Box().Style(iconButton).Children(func() {
					ui.Icon(checkIcon).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.Success))
				})
			}, func() {
				iconBtn(copyIcon, i18n.T("Копіювати", "Copy"), func() {
					ui.Current().WriteClipboard(p.last.Peek())
					copied.Set(true)
					ui.Current().After(time.Second, func() { copied.Set(false) })
				})
			})
		})
	})
}

func (p *panel) recordControl() {
	ui.Show(func() bool { return p.cancelRecording.Get() != nil }, p.cancelButton, func() {
		ui.Show(func() bool { return p.message.Get() != "" }, func() {
			ui.Text(p.message).Style(s.TextAlign(s.Center), s.FontSize(13), s.TextColor(s.Palette.Warning))
		}, func() {
			ui.Row().Style(row, s.Gap(6), s.Justify(s.Center)).Children(func() {
				ui.Text(p.recordAction)
				ui.Box().Style(keycap).Children(func() { ui.Text(p.keysLabel).Style(s.MaxLines(1)) })
				ui.Text(i18n.T("і говори", "and speak"))
			})
		})
	})
}

func (p *panel) cancelButton() {
	name := i18n.T("Скасувати запис", "Cancel recording")
	ui.ButtonBase().Label(name).Style(row, s.Justify(s.Center), s.Height(23), s.Radius(8),
		s.PaddingX(8), hoverRow).OnClick(func() {
		select {
		case p.cancelRecording.Peek() <- struct{}{}:
		default:
		}
	}).Children(func() {
		ui.Box().Style(s.Width(9), s.Height(9), s.Radius(2), s.Background(s.Palette.Danger))
		ui.Text(name).Style(s.FontWeight(500))
	})
}
