package main

import (
	"log"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"

	"tinyasr-desktop/internal/asr"
	"tinyasr-desktop/internal/config"
	"tinyasr-desktop/internal/hotkey"
	"tinyasr-desktop/internal/recorder"
)

const (
	// Нажатия короче — случайные.
	minHold = 300 * time.Millisecond
	// Звук и поп-овер с задержкой, чтобы не срабатывать на шорткатах с той же клавишей.
	feedbackDelay = 150 * time.Millisecond
)

// wordTyper держит в активном поле текущий черновик.
type wordTyper interface {
	draft(text string)         // новый черновик, из другой горутины
	start()                    // клавиши отпущены: можно печатать
	pause()                    // клавиши снова зажаты: печатать нельзя
	finish(final string) error // запись кончилась, final — чистовой текст
	stop()                     // бросает набор
}

type take struct {
	session *asr.Session
	rec     *recorder.Recording
	cancel  chan struct{} // кнопка в панели отменяет только эту запись
	started time.Time
	shown   bool          // звук и поп-овер уже показаны
	cfg     config.Config // настройки на момент начала записи
	clicked *atomic.Bool  // щёлкнули мышью: по словам больше не правим
	typer   wordTyper     // режим «по словам», иначе nil
	tapped  bool          // начато касанием, а не удержанием
	free    bool          // клавиши уже отпущены, а запись идёт до следующего нажатия
}

// run — единственная горутина, владеющая состоянием записи.
func (a *app) run() {
	var cur *take
	var feedback <-chan time.Time
	for {
		var cancel <-chan struct{}
		if cur != nil {
			cancel = cur.cancel
		}
		select {
		case <-cancel:
			a.abort(cur)
			cur = nil
		case <-feedback:
			if cur != nil {
				cur.shown = true
				play(a.soundStart)
				a.over.show(cur.rec.Level, cur.cfg.Mode == config.ModePreview)
			}
		case e, ok := <-a.keys.Events:
			if !ok {
				if cur != nil {
					a.abort(cur)
				}
				return
			}
			switch {
			case e.Kind == hotkey.Down && cur == nil:
				if cur = a.begin(); cur != nil {
					feedback = time.After(feedbackDelay)
				}
			case e.Kind == hotkey.Down && cur.free:
				// Останавливаем, когда отпустят: с зажатыми клавишами не допечатать.
				cur.free = false
				cur.typer.pause()
			case e.Kind == hotkey.Up && cur != nil && e.Tap && cur.typer != nil && !cur.tapped:
				cur.free, cur.tapped = true, true
				cur.typer.start()
			case e.Kind == hotkey.Up && cur != nil:
				a.finish(cur)
				cur = nil
			case e.Kind == hotkey.Click && cur != nil:
				cur.clicked.Store(true)
			case e.Kind == hotkey.Cancel && cur != nil:
				a.abort(cur)
				cur = nil
			case e.Kind == hotkey.Captured:
				mygo.RunOnMain(func() {
					a.panel.keyCaptured(e.Codes)
					a.save(a.panel.config())
				})
			}
		}
	}
}

// Drafts and the final transcript share the settings captured on key down.
func (t *take) liveUpdate(preview func(string)) func(string) {
	switch t.cfg.Mode {
	case config.ModePreview:
		return func(text string) { preview(t.cfg.Format.Apply(text, false)) }
	case config.ModeWords:
		return func(text string) { t.typer.draft(t.cfg.Format.Apply(text, false)) }
	default:
		return nil
	}
}

func (a *app) begin() *take {
	t := &take{cfg: *a.cfg.Load(), clicked: new(atomic.Bool), cancel: make(chan struct{}, 1)}
	if t.cfg.Mode == config.ModeWords {
		t.typer = a.newWordTyper(t.clicked, t.cfg.Paste)
	}
	s, err := asr.Start(a.engine, t.cfg.Lang, t.liveUpdate(a.over.text))
	if err != nil {
		if t.typer != nil {
			t.typer.stop()
		}
		a.fail(err)
		return nil
	}
	rec, err := recorder.Start(s.Push)
	if err != nil {
		s.Abort()
		if t.typer != nil {
			t.typer.stop()
		}
		a.fail(err)
		return nil
	}
	t.session, t.rec, t.started = s, rec, time.Now()
	mygo.RunOnMain(func() {
		a.panel.level = rec.Level
		a.panel.cancelRecording.Set(t.cancel)
	})
	a.status(stateRecording, "")
	return t
}

func (a *app) stopMic(t *take) {
	if err := t.rec.Stop(); err != nil {
		log.Print(err)
	}
	mygo.RunOnMain(func() {
		a.panel.level = nil
		a.panel.cancelRecording.Set(nil)
	})
}

func (a *app) abort(t *take) {
	// Движок ещё может прислать черновик, пока закрываем микрофон.
	t.clicked.Store(true)
	if t.typer != nil {
		t.typer.pause()
		t.typer.stop()
	}
	a.stopMic(t)
	t.session.Abort()
	a.over.hide()
	a.status(stateIdle, "")
}

func (a *app) finish(t *take) {
	// Если кнопка отмены и отпускание пришли вместе, не вставляем текст.
	if len(t.cancel) != 0 || time.Since(t.started) < minHold {
		a.abort(t)
		return
	}
	released := time.Now()
	a.stopMic(t)
	a.status(stateIdle, "")
	// После остановки микрофона, чтобы звук не попал в запись.
	if t.shown {
		play(a.soundStop)
		a.over.busy()
	}
	text, err := t.transcript()
	// Прячем до вставки: она ещё полсекунды ждёт, чтобы вернуть буфер.
	a.over.hide()
	if err != nil {
		a.fail(err)
		return
	}
	if text != "" {
		mygo.RunOnMain(func() { a.panel.last.Set(text) })
	}
	// В режиме «по словам» текст уже в поле.
	if t.cfg.Mode != config.ModeWords && text != "" {
		if err := a.insert(text, released, t.cfg.Paste); err != nil {
			a.fail(err)
			return
		}
	}
	a.status(stateIdle, "")
}

func (t *take) transcript() (string, error) {
	text, err := t.session.Finish()
	text = t.cfg.Format.Apply(text, true)
	if t.typer != nil && err == nil {
		err = t.typer.finish(text)
	} else if t.typer != nil {
		t.typer.stop()
	}
	return text, err
}

func (a *app) save(cfg config.Config) {
	a.cfg.Store(&cfg)
	if err := config.Save(a.dir, cfg); err != nil {
		a.fail(err)
	}
}

func (a *app) fail(err error) {
	log.Print(err)
	a.status(stateWarning, err.Error())
}
