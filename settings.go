package main

import (
	"runtime"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"tinyasr-desktop/internal/config"
	"tinyasr-desktop/internal/i18n"
)

var (
	keyboardIcon = lineIcon(`<rect x="1" y="3.5" width="16" height="11" rx="2"/><path stroke-width="1.3" d="M4 6.5h.1M7.3 6.5h.1M10.6 6.5h.1M14 6.5h.1M4 9h.1M7.3 9h.1M10.6 9h.1M14 9h.1M6 11.5h6"/>`)
	quoteIcon    = lineIcon(`<path d="M5 3Q2 4 2 7h3V5H3M10 3Q7 4 7 7h3V5H8M13 4h3M13 7h3M2 11h14M2 15h10" stroke-width="1.2"/>`)
)

func (a *app) settingsView() {
	p := a.panel
	ui.Row().Style(row, s.PaddingBottom(16)).Children(func() {
		iconBtn(backIcon, i18n.T("Назад", "Back"), func() {
			if p.capturing.Peek() {
				a.cancelCapture()
				p.capturing.Set(false)
			}
			p.settings.Set(false)
		})
		ui.Text(i18n.T("Налаштування", "Settings")).Style(heading, grow, s.TextAlign(s.Center))
		iconBtn(moreIcon, i18n.T("Ще", "More"), a.moreMenu)
	})
	p.modeOptions()
	ui.Divider()
	ui.Column().Style(s.PaddingY(10), s.Gap(7)).Children(p.formatOptions)
	ui.Divider()
	ui.Row().Style(setting).Children(func() {
		ui.Icon(globeIcon).Style(s.Width(17), s.Height(17))
		name := i18n.T("Мова інтерфейсу", "Interface language")
		ui.Text(name).Style(label)
		a.choice(name, p.interfaceLanguage, []string{"", "uk", "en"}, map[string]string{
			"":   i18n.T("Як у системі", "System default"),
			"uk": "Українська", "en": "English",
		})
	})
	ui.Divider()
	ui.Row().Style(setting).Children(func() {
		ui.Icon(keyboardIcon).Style(s.Width(18), s.Height(18))
		ui.Text(i18n.T("Клавіша запису", "Record shortcut")).Style(label)
		a.shortcut()
	})
	a.platformSettings()
	ui.Show(func() bool { return p.cancelRecording.Get() != nil }, p.cancelButton)
}

func (p *panel) modeOptions() {
	name := i18n.T("Режим диктування", "Dictation mode")
	ui.Text(name).Style(hint, s.FontWeight(s.Semibold))
	ui.RadioGroup(func() {
		for i, code := range modeCodes {
			if i > 0 {
				ui.Box().Style(s.PaddingLeft(31)).Children(func() { ui.Divider() })
			}
			title, detail := modeDescription(code)
			ui.RadioBase(p.mode, i).Label(title).Style(s.Gap(12), s.Align(s.Start), s.PaddingY(10), s.Radius(9),
				s.Hover(s.Background(s.RGBA(128, 128, 128, 0.09)))).Children(func() {
				ui.Show(func() bool { return p.mode.Get() == i }, func() {
					ui.Box().Style(s.Width(19), s.Height(19), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Accent)).Children(func() {
						ui.Icon(checkIcon).Style(s.Width(14), s.Height(14), s.TextColor(s.RGB(255, 255, 255)))
					})
				}, func() {
					ui.Box().Style(s.Width(19), s.Height(19), s.Radius(10), s.BorderWidth(2), s.BorderColor(s.Palette.BorderStrong))
				})
				ui.Column().Style(grow, s.Basis(0), s.Gap(2)).Children(func() {
					ui.Text(title).Style(s.FontWeight(s.Semibold), s.FontSize(15))
					ui.Text(detail).Style(hint)
				})
			})
		}
	}).Style(s.Gap(0)).Label(name)
}

func modeDescription(code string) (title, detail string) {
	switch code {
	case config.ModePreview:
		title = i18n.T("З переглядом", "Live preview")
		if runtime.GOOS == "linux" {
			return title, i18n.T("Чернетку видно внизу екрана. Відпусти клавішу, щоб вставити текст у поле.",
				"See a draft at the bottom of the screen. Release the key to insert the text.")
		}
		return title,
			i18n.T("Чернетку видно біля курсора. Відпусти клавішу, щоб вставити текст у поле.",
				"See a draft near the cursor. Release the key to insert the text into the field.")
	case config.ModeWords:
		title = i18n.T("Одразу в полі", "Type as you speak")
		if runtime.GOOS == "linux" {
			return title, i18n.T("Натисни сполучення, щоб почати друк, і ще раз, щоб зупинити. Скасування залишає набрані слова.",
				"Tap your shortcut to start typing and again to stop. Cancelling leaves typed words in place.")
		}
		return title,
			i18n.T("Слова з’являються в полі, поки говориш. Скасування їх не стирає.",
				"Words appear in the field as you speak. Cancelling leaves typed words in place.")
	default:
		return i18n.T("Після запису", "After recording"),
			i18n.T("Під час запису видно лише хвилю. Відпусти клавішу, щоб вставити всю фразу.",
				"Only the waveform appears as you speak. Release the key to insert the full phrase.")
	}
}

func (p *panel) formatOptions() {
	ui.Row().Style(row).Children(func() {
		name := i18n.T("Перша літера", "First letter")
		ui.Text(name).Style(label)
		ui.Segmented(p.initial, i18n.T("Велика", "Uppercase"), i18n.T("Мала", "Lowercase")).Label(name)
	})
	ui.Row().Style(row, s.MinHeight(24)).Children(func() {
		name := i18n.T("Крапка в кінці", "Final period")
		ui.Text(name).Style(label)
		ui.Switch(p.period, "").Label(name)
	})
	ui.Row().Style(row, hint).Children(func() {
		ui.Icon(quoteIcon).Style(s.Width(14), s.Height(14))
		ui.Text(func() string {
			const uk, en = "Буду за десять хвилин.", "I’ll be there in ten minutes."
			sample := i18n.T(uk, en)
			switch p.lang.Get() {
			case "uk":
				sample = uk
			case "en":
				sample = en
			case "ru":
				sample = "Буду через десять минут."
			}
			return p.format().Apply(sample, true)
		})
	})
}

func (a *app) choice(name string, value *ui.Signal[string], codes []string, names map[string]string) {
	click := func() {
		items := make([]*mygo.MenuItem, 0, len(codes))
		for _, code := range codes {
			items = append(items, &mygo.MenuItem{
				Label: names[code], Type: mygo.MenuItemRadio, Checked: value.Peek() == code,
				Click: func(*mygo.MenuItem, *mygo.Window) {
					mygo.RunOnMain(func() { value.Set(code) })
				},
			})
		}
		a.popup(items)
	}
	ui.ButtonBase().Label(name).Style(picker).OnClick(click).Children(func() {
		ui.Text(func() string { return names[value.Get()] }).Style(s.FontSize(13))
		ui.Icon(downIcon).Style(s.Width(14), s.Height(14))
	})
}

func (a *app) moreMenu() {
	a.popup([]*mygo.MenuItem{
		{Label: "TinyASR Desktop v" + mygo.App.Version(), Disabled: true},
		{Label: i18n.T("Випуски на GitHub", "View releases on GitHub"), Click: func(*mygo.MenuItem, *mygo.Window) { go mygo.Shell.OpenExternal(repoURL + "/releases") }},
		{Label: i18n.T("Репозиторій на GitHub", "GitHub repository"), Click: func(*mygo.MenuItem, *mygo.Window) { go mygo.Shell.OpenExternal(repoURL) }},
		{Type: mygo.MenuItemSeparator},
		{Label: i18n.T("Вийти з TinyASR", "Quit TinyASR"), Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
}

func (a *app) popup(items []*mygo.MenuItem) {
	p := a.panel
	menu, win := mygo.NewMenu(items), p.win
	// Popup blocks until dismissed. Allow the click handler to return first.
	go mygo.RunOnMain(func() {
		if win != nil && win == p.win {
			p.menuOpen = true
			menu.Popup(win)
			p.menuOpen = false
			a.menuClosed()
		}
	})
}
