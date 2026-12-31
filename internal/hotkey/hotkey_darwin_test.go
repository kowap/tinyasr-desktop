package hotkey

import (
	"testing"
	"time"
)

func TestFullQueueStopsRecording(t *testing.T) {
	for _, kind := range []Kind{Up, Cancel} {
		l := New([]uint16{54})
		l.send(Event{Kind: Down})
		for len(l.Events) < cap(l.Events) {
			l.send(Event{Kind: Click})
		}
		done := make(chan struct{})
		go func() {
			l.send(Event{Kind: kind})
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("the event tap blocked on a full queue")
		}
		if len(l.Events) != 1 || (<-l.Events).Kind != Cancel {
			t.Fatal("expected only Cancel after overflow")
		}
	}
}

func TestFullQueuePreservesRebind(t *testing.T) {
	l := New([]uint16{54})
	l.Capture()
	l.collect(122, true, true)
	l.collect(122, false, true)
	for len(l.Events) < cap(l.Events) {
		l.send(Event{Kind: Click})
	}
	l.send(Event{Kind: Up})
	if len(l.Events) != 2 || (<-l.Events).Kind != Cancel {
		t.Fatal("missing cancellation")
	}
	if e := <-l.Events; e.Kind != Captured || len(e.Codes) != 1 || e.Codes[0] != 122 {
		t.Fatalf("lost new shortcut: %+v", e)
	}
}

func TestCaptureWhileHeld(t *testing.T) {
	l := New([]uint16{54})
	l.held, l.pressed[54] = true, true
	l.Capture()
	l.collect(122, true, true)
	l.collect(122, false, true)
	if l.held || l.pressed[54] || len(l.Events) != 2 {
		t.Fatal("expected the old recording to stop before rebinding")
	}
	if stop, keys := <-l.Events, <-l.Events; stop.Kind != Cancel || keys.Kind != Captured || len(keys.Codes) != 1 || keys.Codes[0] != 122 {
		t.Fatalf("unexpected events: %+v, %+v", stop, keys)
	}
}

func TestDisabledTapCancelsHold(t *testing.T) {
	original := tapEnable
	t.Cleanup(func() { tapEnable = original })
	for _, reason := range []uint32{typeTimeout, typeUserInput} {
		l := New([]uint16{54})
		l.held, l.pressed[54] = true, true
		enabled := false
		tapEnable = func(_ uintptr, on bool) { enabled = on }
		l.handle(0, reason, 0, 0)
		if !enabled || l.held || l.pressed[54] || len(l.Events) != 1 || (<-l.Events).Kind != Cancel {
			t.Fatal("the event tap resumed without cancelling the recording")
		}
	}
}

func TestAutoRepeatCannotRestartCancelledHold(t *testing.T) {
	original := getField
	t.Cleanup(func() { getField = original })
	var repeat int64
	getField = func(_ uintptr, field uint32) int64 {
		switch field {
		case fieldKeycode:
			return 122
		case fieldAutorepeat:
			return repeat
		}
		return 0
	}
	l := New([]uint16{122})
	l.handle(0, typeKeyDown, 0, 0)
	l.cancelHold()
	repeat = 1
	l.handle(0, typeKeyDown, 0, 0)
	l.handle(0, typeKeyUp, 0, 0)
	repeat = 0
	l.handle(0, typeKeyDown, 0, 0)
	l.handle(0, typeKeyUp, 0, 0)
	for _, want := range []Kind{Down, Cancel, Down, Up} {
		if len(l.Events) == 0 || (<-l.Events).Kind != want {
			t.Fatalf("missing event %v", want)
		}
	}
	if len(l.Events) != 0 {
		t.Fatal("auto-repeat restarted the recording")
	}
}

func TestPendingCorrectionDetectsInputAfterRelease(t *testing.T) {
	original := getField
	t.Cleanup(func() { getField = original })
	getField = func(_ uintptr, field uint32) int64 {
		if field == fieldKeycode {
			return 122
		}
		return 0
	}
	l := New([]uint16{122})
	l.handle(0, typeKeyDown, 0, 0)
	start := l.InputVersion()
	l.handle(0, typeKeyUp, 0, 0)
	if start != l.InputVersion() {
		t.Fatal("key release interrupted typing")
	}
	l.handle(0, typeLeftMouse, 0, 0)
	if start == l.InputVersion() {
		t.Fatal("mouse input after key release was ignored")
	}
}
