// tinyasr-desktop: держишь клавишу — идёт запись, отпустил — текст вставлен.
package main

import (
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"

	"tinyasr-desktop/internal/config"
	"tinyasr-desktop/internal/hotkey"
	"tinyasr-desktop/internal/i18n"
	"tinyasr-desktop/internal/models"
)

type app struct {
	engine string // папка с движком внутри приложения
	dir    string
	cfg    atomic.Pointer[config.Config] // immutable snapshots, written on the UI thread
	keys   *hotkey.Listener
	tray   *mygo.Tray
	over   *overlay

	soundStart, soundStop string

	shell shellLink

	panel *panel
}

func main() {
	// С аргументами это CLI, без них — приложение в трее. -psn_… добавляет сам macOS.
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-psn") {
		os.Exit(runCLI(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
	}
	// «tinyasr» без аргументов — это справка, а не запуск трея: иначе агент зависнет.
	if filepath.Base(os.Args[0]) == command {
		os.Exit(runCLI([]string{"help"}, os.Stdin, os.Stdout, os.Stderr))
	}
	dir, err := config.Dir()
	if err != nil {
		log.Fatal(err)
	}
	cfg, err := config.Load(dir)
	if err != nil {
		log.Print("config.json не прочитан, беру настройки по умолчанию: ", err)
	}
	if !slices.Contains(modeCodes, cfg.Mode) {
		cfg.Mode = config.ModeNormal
	}
	cfg.Lang = models.AvailableOrEnglish(dir, cfg.Lang)
	engine, err := engineDir()
	if err != nil {
		log.Fatal(err)
	}
	a := &app{engine: engine, dir: dir, keys: hotkey.New(cfg.Keys), panel: newPanel(cfg)}
	a.cfg.Store(&cfg)
	if !a.prepare() {
		return
	}

	// Звуки записываются при каждом запуске: нет файла, значит запуск первый.
	_, err = os.Stat(filepath.Join(dir, "start.wav"))
	firstRun := errors.Is(err, fs.ErrNotExist)

	if a.soundStart, err = writeSound(dir, "start.wav", startWAV); err != nil {
		log.Print(err)
	}
	if a.soundStop, err = writeSound(dir, "stop.wav", stopWAV); err != nil {
		log.Print(err)
	}

	mygo.App.SetLanguages("en", "uk")
	mygo.App.OnReady(func() {
		mygo.App.Dock.Hide()
		followSystem := func(string) {
			a.panel.systemLanguage.Set(i18n.System(mygo.App.PreferredLanguages()))
			i18n.Set(a.panel.locale())
		}
		followSystem("")
		mygo.App.OnLocaleChanged(followSystem)
		a.panel.message.Set(i18n.T("Запуск…", "Starting…"))
		if err := a.buildTray(); err != nil {
			log.Fatal(err)
		}
		a.over = newOverlay()
		linkCommand()
		go a.listen(firstRun)
		// Клик по приложению, которое уже запущено: без этого ничего не видно.
		mygo.App.OnActivate(func(bool) { a.showPanel() })
		if firstRun && !panelAfterPermissions {
			// Значку в строке меню нужно мгновение, чтобы встать на место.
			time.AfterFunc(time.Second, func() { mygo.RunOnMain(a.showPanel) })
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// listen ждёт разрешений и начинает следить за клавишами.
func (a *app) listen(firstRun bool) {
	a.allow()
	if err := a.keys.Start(); err != nil {
		a.fail(err)
		return
	}
	a.status(stateIdle, "")
	if firstRun && panelAfterPermissions {
		mygo.RunOnMain(a.showPanel)
	}
	a.run()
}

func (a *app) buildTray() error {
	icon, template := iconPNG(stateIdle)
	tray, err := mygo.NewTray(mygo.TrayOptions{ID: "tinyasr-desktop", Icon: icon, IconIsTemplate: template})
	if err != nil {
		return err
	}
	a.tray = tray
	tray.SetAccessibilityLabel("TinyASR Desktop")
	a.setupTray()
	return nil
}

// status красит значок и пишет в панели, что не так.
func (a *app) status(state trayState, message string) {
	icon, template := iconPNG(state)
	mygo.RunOnMain(func() {
		if err := a.tray.SetIcon(icon, template); err != nil {
			log.Print(err)
		}
		a.panel.message.Set(message)
		a.shellState(state)
	})
}
