package main

import (
	"context"
	"errors"
	"io"
	"log"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"tinyasr-desktop/internal/caret"
	"tinyasr-desktop/internal/hotkey"
	"tinyasr-desktop/internal/i18n"
	"tinyasr-desktop/internal/paste"
)

const (
	computer    = "Mac"
	audioInputs = `wav, m4a, mp3, aiff, caf, flac, mp4.
            Other formats (for example ogg) need ffmpeg installed.`

	// При первом запуске панель открывается сразу.
	panelAfterPermissions = false
)

// prepare вызывается до запуска интерфейса. false — запускаться не нужно.
func (a *app) prepare() bool { return true }

// engineFolder — папка ресурсов по пути к бинарнику.
func engineFolder(exe string) string { return filepath.Join(filepath.Dir(exe), "..", "Resources") }

// allow просит разрешения и ждёт, пока пользователь выдаст доступ к клавиатуре.
func (a *app) allow() {
	ctx := context.Background()
	for _, p := range []permissionflow.Permission{permissionflow.Microphone, permissionflow.Accessibility} {
		if permissionflow.Allowed(p) {
			continue
		}
		if _, err := permissionflow.Request(ctx, p); err != nil {
			log.Print(err)
		}
	}
	for !permissionflow.Allowed(permissionflow.Accessibility) {
		a.status(stateWarning, i18n.T("Надай доступ у розділі «Доступність» у Системних параметрах", "Allow Accessibility access in Settings"))
		time.Sleep(2 * time.Second)
	}
}

func (a *app) setupTray() { a.tray.OnClick(a.togglePanel) }

// insert вставляет распознанный текст в активное поле.
func (a *app) insert(text string, _ time.Time, _ string) error { return paste.Text(text) }

func playCommand(path string) (*exec.Cmd, error) { return exec.Command("afplay", path), nil }

// waveLoop вызывает step в каждом кадре, пока он возвращает true.
func waveLoop(step func(delta time.Duration) bool) (start func()) {
	return ui.OnFrame(func(f ui.Frame) bool { return step(f.Delta) }).Start
}

// overlayWidth — ширина окна под капсулу, с текстом или без.
func overlayWidth(live bool) int {
	if live {
		return livePillW + 2*margin
	}
	return pillW + 2*margin
}

// overlayPosition ставит поп-овер над текстовым курсором, а если его не видно — у мыши.
func overlayPosition(width int) (x, y int) {
	var top, bottom int
	if r, ok := caret.Find(); ok {
		x, top, bottom = int(r.X+r.W/2), int(r.Y), int(r.Y+r.H)
	} else {
		p := mygo.Screen.CursorScreenPoint()
		x, top, bottom = p.X, p.Y, p.Y+16
	}
	area := mygo.Screen.DisplayNearestPoint(mygo.Point{X: x, Y: top}).WorkArea
	return placeOverlay(area, width, x, top, bottom)
}

// The transparent window margin is already part of the visible gap.
func placeOverlay(area mygo.Rectangle, width, center, top, bottom int) (int, int) {
	x := center - width/2
	y := top - overlayH - overlayGap + margin
	if y < area.Y {
		y = bottom + overlayGap - margin
	}
	return max(area.X, min(x, area.X+area.Width-width)), max(area.Y, min(y, area.Y+area.Height-overlayH))
}

func (a *app) newPanelWindow() *mygo.Window {
	return mygo.NewFlyout(mygo.FlyoutOptions{
		Tray:       a.tray,
		Placement:  mygo.PlacementBottom,
		Gap:        4,
		Width:      panelW,
		Height:     panelH,
		FitContent: true,
		Focusable:  true,
		Shadow:     true,
		Popover:    true,
		Content:    ui.View(a.panelView),
	})
}

// fitPanel: поп-овер сам принимает размер содержимого.
func (a *app) fitPanel(ui.Element) {}

// menuClosed: поп-овер сам следит за фокусом.
func (a *app) menuClosed() {}

// panelTheme: на macOS тема системная.
func panelTheme(*ui.Context) {}

// background — фон, если система не рисует стекло.
func (p *panel) background() s.Attr { return s.Background(s.Palette.Surface) }

func (p *panel) recordAction() string { return i18n.T("Утримуй", "Hold") }

// keysLabel — сочетание одной строкой.
func (p *panel) keysLabel() string { return hotkey.Label(p.keys.Get()) }

// shellLink и shellState нужны только GNOME.
type shellLink struct{}

func (a *app) shellState(trayState) {}

// platformCommands — команды, которые есть только в этой системе.
var platformCommands map[string]func(args []string, stdout io.Writer) error

const platformHelp = ""

func (a *app) cancelCapture() { a.keys.CancelCapture() }

// platformSettings — строки панели, которые есть только в этой системе.
func (a *app) platformSettings() {}

// shortcut — кнопка с клавишами; по клику назначается новое сочетание.
func (a *app) shortcut() {
	p := a.panel
	click := func() {
		p.capturing.Set(true)
		a.keys.Capture()
	}
	ui.ButtonBase().Label(i18n.T("Змінити сполучення клавіш", "Change shortcut")).Style(keyRow).OnClick(click).Children(func() {
		ui.Show(p.capturing.Get, func() {
			ui.Box().Style(keycap).Children(func() { ui.Text(i18n.T("Натисни клавіші…", "Press keys…")).Style(hint) })
		})
		ui.Show(func() bool { return !p.capturing.Get() }, func() {
			ui.For(p.keys, func(code uint16) uint16 { return code }, func(code uint16) {
				k := hotkey.Info(code)
				ui.Box().Style(keycap).Children(func() {
					if k.Side != "" {
						name := i18n.T("Права", "Right")
						if k.Side == "L" {
							name = i18n.T("Ліва", "Left")
						}
						ui.Text(name).Style(side)
					}
					ui.Text(k.Symbol).Style(s.FontSize(13))
				})
			})
		})
	})
}

// convert превращает path в WAV: сначала системным конвертером, потом ffmpeg.
func convert(path, out string) error {
	msg, err := exec.Command("/usr/bin/afconvert", "-f", "WAVE", "-d", "LEF32@16000", "-c", "1", "--mix", path, out).CombinedOutput()
	if err == nil {
		return nil
	}
	ffmpeg := findFFmpeg()
	if ffmpeg == "" {
		return errors.New("cannot decode the audio: " + strings.TrimSpace(string(msg)) + "\n  For ogg and other formats install ffmpeg: brew install ffmpeg")
	}
	return ffmpegConvert(ffmpeg, path, out)
}

// liveTyper печатает прямо во время записи: клавиша записи набору не мешает.
type liveTyper func(string)

func (t liveTyper) draft(text string)         { t(text) }
func (liveTyper) start()                      {}
func (t liveTyper) finish(final string) error { t(final); return nil }
func (liveTyper) pause()                      {}
func (liveTyper) stop()                       {}

// newWordTyper держит в поле текущий черновик: стирает разошедшийся хвост и допечатывает.
func (a *app) newWordTyper(stop *atomic.Bool, _ string) wordTyper {
	input := a.keys.InputVersion()
	interrupted := func() bool { return stop.Load() || a.keys.InputVersion() != input }
	var typed []rune
	return liveTyper(func(draft string) {
		next := []rune(draft)
		// После щелчка курсор мог уехать, и стирание задело бы чужой текст.
		if interrupted() || len(next) == 0 {
			return
		}
		same := 0
		for same < len(typed) && same < len(next) && typed[same] == next[same] {
			same++
		}
		if same == len(typed) && same == len(next) {
			return
		}
		if err := paste.Erase(len(typed) - same); err != nil {
			stop.Store(true)
			a.fail(err)
			return
		}
		if interrupted() {
			return
		}
		if err := paste.Type(string(next[same:])); err != nil {
			stop.Store(true)
			a.fail(err)
			return
		}
		typed = next
	})
}
