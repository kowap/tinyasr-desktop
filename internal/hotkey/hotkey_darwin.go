package hotkey

import (
	"errors"
	"os"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego"

	"tinyasr-desktop/internal/i18n"
)

const (
	typeLeftMouse    = 1
	typeRightMouse   = 3
	typeKeyDown      = 10
	typeKeyUp        = 11
	typeFlagsChanged = 12
	typeTimeout      = 0xFFFFFFFE
	typeUserInput    = 0xFFFFFFFF
	fieldAutorepeat  = 8
	fieldKeycode     = 9
	fieldSourcePID   = 41
	keyEscape        = 53
)

var (
	tapCreate   func(tap, place, options uint32, mask uint64, callback, info uintptr) uintptr
	tapEnable   func(tap uintptr, enable bool)
	getField    func(event uintptr, field uint32) int64
	getFlags    func(event uintptr) uint64
	newSource   func(alloc, port uintptr, order int) uintptr
	currentLoop func() uintptr
	addSource   func(loop, source, mode uintptr)
	runLoop     func()
	commonModes uintptr
	loadOnce    sync.Once
	loadErr     error
)

func load() {
	cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_GLOBAL)
	if err != nil {
		loadErr = err
		return
	}
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_GLOBAL)
	if err != nil {
		loadErr = err
		return
	}
	purego.RegisterLibFunc(&tapCreate, cg, "CGEventTapCreate")
	purego.RegisterLibFunc(&tapEnable, cg, "CGEventTapEnable")
	purego.RegisterLibFunc(&getField, cg, "CGEventGetIntegerValueField")
	purego.RegisterLibFunc(&getFlags, cg, "CGEventGetFlags")
	purego.RegisterLibFunc(&newSource, cf, "CFMachPortCreateRunLoopSource")
	purego.RegisterLibFunc(&currentLoop, cf, "CFRunLoopGetCurrent")
	purego.RegisterLibFunc(&addSource, cf, "CFRunLoopAddSource")
	purego.RegisterLibFunc(&runLoop, cf, "CFRunLoopRun")
	sym, err := purego.Dlsym(cf, "kCFRunLoopCommonModes")
	if err != nil {
		loadErr = err
		return
	}
	commonModes = deref(sym)
}

// Listener через CGEventTap сообщает о нажатиях выбранного сочетания в канал Events.
type Listener struct {
	Events chan Event
	input  atomic.Uint64

	mu      sync.Mutex
	codes   []uint16
	pressed map[uint16]bool // какие из известных клавиш сейчас зажаты
	held    bool
	capture bool
	caught  []uint16 // набранное в режиме назначения
	tap     uintptr
}

// InputVersion changes on user input that could redirect a pending correction,
// even after the shortcut was released and the event loop is waiting for ASR.
func (l *Listener) InputVersion() uint64 { return l.input.Load() }

func New(codes []uint16) *Listener {
	return &Listener{Events: make(chan Event, 16), codes: codes, pressed: map[uint16]bool{}}
}

// Capture: зажатые вместе модификаторы и F-клавиши придут событием Captured,
// как только первую из них отпустят. Esc отменяет.
func (l *Listener) Capture() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.cancelHold()
	l.capture, l.caught = true, nil
}

// Если отпускание может не прийти, бросаем запись без вставки. Под l.mu.
func (l *Listener) cancelHold() {
	clear(l.pressed)
	if l.held {
		l.held = false
		l.send(Event{Kind: Cancel})
	}
}

// CancelCapture прерывает назначение клавиши без события.
func (l *Listener) CancelCapture() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.capture = false
}

// Start создаёт перехватчик. Без разрешения Accessibility возвращает ошибку.
func (l *Listener) Start() error {
	loadOnce.Do(load)
	if loadErr != nil {
		return loadErr
	}
	ready := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		const mask = 1<<typeLeftMouse | 1<<typeRightMouse | 1<<typeKeyDown | 1<<typeKeyUp | 1<<typeFlagsChanged
		// session tap, в начало очереди, только слушаем
		tap := tapCreate(1, 0, 1, mask, purego.NewCallback(l.handle), 0)
		if tap == 0 {
			ready <- errors.New(i18n.T("немає доступу до клавіатури (Доступність)", "no keyboard access (Accessibility)"))
			return
		}
		l.tap = tap
		addSource(currentLoop(), newSource(0, tap, 0), commonModes)
		ready <- nil
		runLoop()
		l.mu.Lock()
		l.cancelHold()
		l.mu.Unlock()
	}()
	return <-ready
}

func (l *Listener) handle(_ uintptr, typ uint32, event, _ uintptr) uintptr {
	if typ == typeTimeout || typ == typeUserInput {
		l.mu.Lock()
		l.cancelHold()
		l.mu.Unlock()
		tapEnable(l.tap, true)
		return event
	}
	// То, что печатаем сами, не должно считаться нажатой клавишей и отменять запись.
	if getField(event, fieldSourcePID) == int64(os.Getpid()) {
		return event
	}
	if typ == typeLeftMouse || typ == typeRightMouse || typ == typeKeyDown && getField(event, fieldAutorepeat) == 0 {
		l.input.Add(1)
	}
	if typ == typeLeftMouse || typ == typeRightMouse {
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.held {
			l.send(Event{Kind: Click})
		}
		return event
	}
	code := uint16(getField(event, fieldKeycode))
	mask, isModifier := modifierFlags[code]
	var down bool
	switch {
	case typ == typeFlagsChanged && isModifier:
		down = getFlags(event)&mask != 0
	case typ == typeKeyDown:
		down = true
	case typ == typeKeyUp:
	default:
		return event
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	// Флаги несут состояние всех модификаторов: пропущенное отпускание не залипнет.
	if typ == typeFlagsChanged {
		flags := getFlags(event)
		for c, m := range modifierFlags {
			l.pressed[c] = flags&m != 0
		}
	} else {
		l.pressed[code] = down
	}

	_, known := keys[code]
	switch {
	case l.capture:
		l.collect(code, down, known)
	case slices.Contains(l.codes, code):
		// После отмены автоповтор F-клавиши не должен снова открыть микрофон.
		if typ == typeKeyDown && getField(event, fieldAutorepeat) != 0 {
			break
		}
		all := !slices.ContainsFunc(l.codes, func(c uint16) bool { return !l.pressed[c] })
		if down && all && !l.held {
			l.held = true
			l.send(Event{Kind: Down})
		} else if !down && l.held {
			l.held = false
			l.send(Event{Kind: Up})
		}
	case down && l.held:
		l.held = false
		l.send(Event{Kind: Cancel})
	}
	return event
}

// collect набирает сочетание в режиме назначения.
func (l *Listener) collect(code uint16, down, known bool) {
	switch {
	case down && code == keyEscape:
		l.capture = false
		l.send(Event{Kind: Captured, Codes: l.codes})
	case down && known && !slices.Contains(l.caught, code):
		l.caught = append(l.caught, code)
	case !down && slices.Contains(l.caught, code):
		sortCodes(l.caught)
		l.capture, l.codes = false, l.caught
		l.send(Event{Kind: Captured, Codes: l.codes})
	}
}

// send вызывается под l.mu. Колбэк перехватчика не должен ждать читателя.
func (l *Listener) send(e Event) {
	select {
	case l.Events <- e:
		return
	default:
	}

	// При переполнении нельзя потерять Up или воспроизвести устаревший Down.
	// Оставляем отмену и последнее назначение клавиш, если оно было.
	l.held = false
	clear(l.pressed)
	captured := e.Kind == Captured
	for {
		select {
		case old := <-l.Events:
			captured = captured || old.Kind == Captured
		default:
			// Пишем только мы, а в пустой очереди есть место для обоих событий.
			l.Events <- Event{Kind: Cancel}
			if captured {
				l.Events <- Event{Kind: Captured, Codes: l.codes}
			}
			return
		}
	}
}
