package hotkey

import (
	"errors"
	"testing"
	"time"

	"tinyasr-desktop/internal/portal"
	"tinyasr-desktop/internal/portal/portaltest"
)

// listener не переживёт свой тест: иначе он подключился бы к порталу следующего.
func listener(t *testing.T) *Listener {
	l := New(nil)
	l.quit = make(chan struct{})
	t.Cleanup(func() { close(l.quit) })
	return l
}

func started(t *testing.T) (*portaltest.Portal, *Listener, chan string) {
	t.Helper()
	p := portaltest.New(t)
	keyRepeat = func() (time.Duration, time.Duration, bool) {
		return 300 * time.Millisecond, 30 * time.Millisecond, true
	}
	t.Cleanup(func() { keyRepeat = gnomeKeyRepeat })
	l := listener(t)
	triggers := make(chan string, 8)
	l.OnTrigger = func(s string) { triggers <- s }
	l.retry = 20 * time.Millisecond
	if err := l.Start(); err != nil {
		t.Fatal(err)
	}
	return p, l, triggers
}

func expect[T comparable](t *testing.T, ch <-chan T, want T) {
	t.Helper()
	select {
	case got := <-ch:
		if got != want {
			t.Fatalf("получили %v, ждали %v", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("не дождались %v", want)
	}
}

func expectKey(t *testing.T, l *Listener, want Event) {
	t.Helper()
	select {
	case e := <-l.Events:
		if e.Kind != want.Kind || e.Tap != want.Tap {
			t.Fatalf("получили %+v, ждали %+v", e, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("не дождались %+v", want)
	}
}

func kinds(l *Listener) <-chan Kind {
	ch := make(chan Kind, 16)
	go func() {
		for e := range l.Events {
			ch <- e.Kind
		}
	}()
	return ch
}

func TestHoldAndRelease(t *testing.T) {
	p, l, triggers := started(t)
	expect(t, triggers, "Press <Control><Alt>space")
	p.Do(func() {
		if p.AppID != portal.AppID || len(p.Bound) != 1 || p.Bound[0].Props["preferred_trigger"].Value() != DefaultTrigger {
			t.Errorf("портал получил %q, %v", p.AppID, p.Bound)
		}
	})
	events := kinds(l)
	p.Emit("Activated", "other") // чужое сочетание
	p.Emit("Activated", shortcutID)
	p.Emit("Activated", shortcutID) // автоповтор
	p.Emit("Deactivated", shortcutID)
	p.Emit("Deactivated", shortcutID)
	p.Emit("Activated", shortcutID)
	for _, want := range []Kind{Down, Up, Down} {
		expect(t, events, want)
	}
}

// GNOME молчит об отпускании, если первым подняли модификатор: только повторы кончаются.
func TestReleaseWithoutSignal(t *testing.T) {
	p, l, _ := started(t)
	events := kinds(l)
	p.Emit("Activated", shortcutID)
	expect(t, events, Down)
	time.Sleep(300 * time.Millisecond)
	for range 30 { // дольше, чем silence: пока держат, запись идёт
		p.Emit("Activated", shortcutID)
		time.Sleep(30 * time.Millisecond)
	}
	select {
	case k := <-events:
		t.Fatalf("запись прервалась, пока держали: %v", k)
	default:
	}
	expect(t, events, Up)
	// Короткое нажатие: повторы начаться не успели.
	p.Emit("Activated", shortcutID)
	expect(t, events, Down)
	expect(t, events, Up)
}

// Касание отличается от удержания, даже если об отпускании не сообщили.
func TestTap(t *testing.T) {
	p, l, _ := started(t)
	for _, reported := range []bool{true, false} {
		p.Emit("Activated", shortcutID)
		expectKey(t, l, Event{Kind: Down})
		if reported {
			p.Emit("Deactivated", shortcutID)
		}
		expectKey(t, l, Event{Kind: Up, Tap: true})
	}
	p.Emit("Activated", shortcutID)
	expectKey(t, l, Event{Kind: Down})
	time.Sleep(300 * time.Millisecond)
	p.Emit("Activated", shortcutID)
	p.Emit("Deactivated", shortcutID)
	expectKey(t, l, Event{Kind: Up})
}

// Одну клавишу держат, пока не сообщат об отпускании: повторы обрывает набор текста.
func TestSingleKeyNeedsNoRepeats(t *testing.T) {
	p, l, triggers := started(t)
	expect(t, triggers, "Press <Control><Alt>space")
	p.Rebind("Press F9")
	expect(t, triggers, "Press F9")
	p.Emit("Activated", shortcutID)
	expectKey(t, l, Event{Kind: Down})
	select {
	case k := <-l.Events:
		t.Fatalf("запись прервалась, пока держали: %v", k)
	case <-time.After(300*time.Millisecond + 2*silence):
	}
	p.Emit("Deactivated", shortcutID)
	// Tap оставил бы микрофон включённым в режиме «по словам».
	expectKey(t, l, Event{Kind: Up})
}

// Без автоповтора пропавшее отпускание исправляет второе нажатие.
func TestPressAgainStops(t *testing.T) {
	p := portaltest.New(t)
	keyRepeat = func() (time.Duration, time.Duration, bool) { return 0, 0, false }
	t.Cleanup(func() { keyRepeat = gnomeKeyRepeat })
	l := listener(t)
	if err := l.Start(); err != nil {
		t.Fatal(err)
	}
	events := kinds(l)
	p.Emit("Activated", shortcutID)
	expect(t, events, Down)
	time.Sleep(pressAgain + 100*time.Millisecond)
	p.Emit("Activated", shortcutID)
	expect(t, events, Up)
	p.Emit("Deactivated", shortcutID)
	p.Emit("Activated", shortcutID)
	expect(t, events, Down)
}

func TestTriggerChanged(t *testing.T) {
	p, _, triggers := started(t)
	expect(t, triggers, "Press <Control><Alt>space")
	p.Rebind("Press F9")
	expect(t, triggers, "Press F9")
}

// Портал перезапустился посреди записи: её надо бросить, а клавиши вернуть.
func TestPortalRestart(t *testing.T) {
	p, l, triggers := started(t)
	expect(t, triggers, "Press <Control><Alt>space")
	events := kinds(l)
	p.Emit("Activated", shortcutID)
	expect(t, events, Down)
	p.Stop()
	expect(t, events, Cancel)
	p.Serve()
	expect(t, triggers, "Press <Control><Alt>space")
	p.Emit("Activated", shortcutID)
	expect(t, events, Down)
}

// Клавиши уже отпущены, но запись «по словам» продолжается до второго нажатия.
func TestPortalRestartAfterTap(t *testing.T) {
	p, l, triggers := started(t)
	expect(t, triggers, "Press <Control><Alt>space")
	p.Emit("Activated", shortcutID)
	p.Emit("Deactivated", shortcutID)
	expectKey(t, l, Event{Kind: Down})
	expectKey(t, l, Event{Kind: Up, Tap: true})
	p.Stop()
	expectKey(t, l, Event{Kind: Cancel})
	p.Serve()
	expect(t, triggers, "Press <Control><Alt>space")
	p.Emit("Activated", shortcutID)
	expectKey(t, l, Event{Kind: Down})
}

func TestRebindWhileHeld(t *testing.T) {
	p, l, triggers := started(t)
	expect(t, triggers, "Press <Control><Alt>space")
	events := kinds(l)
	p.Emit("Activated", shortcutID)
	expect(t, events, Down)
	p.Rebind("Press F9")
	expect(t, events, Cancel)
	expect(t, triggers, "Press F9")
	p.Emit("Activated", shortcutID)
	p.Emit("Deactivated", shortcutID)
	expect(t, events, Down)
	expect(t, events, Up)
}

func TestDenied(t *testing.T) {
	p := portaltest.New(t)
	p.Do(func() { p.Deny = true })
	if err := New(nil).Start(); !errors.Is(err, portal.ErrDenied) {
		t.Fatalf("получили %v", err)
	}
}

func TestNoPortal(t *testing.T) {
	p := portaltest.New(t)
	p.Stop()
	if err := New(nil).Start(); err == nil {
		t.Fatal("без портала нужна ошибка")
	}
}
