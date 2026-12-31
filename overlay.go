package main

import (
	_ "embed"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// «Поп»: пузырёк вверх на старте, вниз на стопе.
var (
	//go:embed sounds/start.wav
	startWAV []byte
	//go:embed sounds/stop.wav
	stopWAV []byte
)

// writeSound кладёт звук в папку данных: проигрыватели играют только файлы.
func writeSound(dir, name string, data []byte) (string, error) {
	path := filepath.Join(dir, name)
	// При первом запуске папки ещё нет.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return path, err
	}
	return path, os.WriteFile(path, data, 0o600)
}

func play(path string) {
	cmd, err := playCommand(path)
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		log.Print(err)
		return
	}
	go func() { _ = cmd.Wait() }()
}

const (
	margin     = 10 // transparent padding around the visible capsule
	pillH      = 30
	pillW      = 78
	waveW      = 43.5
	textW      = 244
	livePillW  = pillW + 8 + textW
	overlayH   = pillH + 2*margin
	overlayGap = 10
	liveRunes  = 48

	bars       = 10
	barStep    = 80 * time.Millisecond
	exitLength = 180 * time.Millisecond
)

// overlay — поп-овер с волной. Не берёт фокус и не ловит клики.
// Поля ниже win меняются только на главном потоке.
type overlay struct {
	win  *mygo.Window
	view *waveView
	gen  int // отменяет отложенное скрытие после нового show
}

// newOverlay вызывается на главном потоке после запуска приложения.
func newOverlay() *overlay {
	o := &overlay{view: newWaveView()}
	o.win = mygo.NewWindow(mygo.WindowOptions{
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		DisableFocus:  true,
		DisableShadow: true,
		Width:         overlayWidth(false),
		Height:        overlayH,
		Content:       ui.View(o.view.build),
	})
	o.win.SetIgnoreMouseEvents(true)
	return o
}

// show показывает поп-овер.
// level возвращает громкость микрофона от 0 до 1; live оставляет место под текст.
func (o *overlay) show(level func() float32, live bool) {
	mygo.RunOnMain(func() {
		o.gen++
		o.view.reset(level, live)
		// Accessibility may be waiting for another app. Never hold up mic stop.
		go o.position(o.gen, overlayWidth(live))
	})
}

func (o *overlay) position(gen, width int) {
	x, y := overlayPosition(width)
	mygo.RunOnMain(func() {
		if o.gen != gen {
			return
		}
		o.win.SetBounds(mygo.Rectangle{X: x, Y: y, Width: width, Height: overlayH})
		o.win.ShowInactive()
		o.view.visible.Set(true)
	})
}

// text показывает конец чернового текста.
func (o *overlay) text(text string) {
	if r := []rune(text); len(r) > liveRunes {
		text = "…" + string(r[len(r)-liveRunes:])
	}
	mygo.RunOnMain(func() { o.view.words.Set(text) })
}

// busy меняет волну на бегущие точки: идёт распознавание.
func (o *overlay) busy() {
	mygo.RunOnMain(func() { o.view.busy = true })
}

func (o *overlay) hide() {
	mygo.RunOnMain(func() {
		o.gen++
		gen := o.gen
		o.view.visible.Set(false)
		o.view.words.Set("")
		time.AfterFunc(exitLength, func() {
			mygo.RunOnMain(func() {
				if o.gen == gen {
					o.win.Hide()
				}
			})
		})
	})
}

// waveView — содержимое окна: капсула и то, что в ней нарисовано.
type waveView struct {
	visible *ui.Signal[bool]
	live    *ui.Signal[bool]
	words   *ui.Signal[string]
	busy    bool
	level   func() float32
	history [bars]float32
	current float32
	since   time.Duration // с последнего сдвига волны
	phase   float64       // секунды, для точек
}

func newWaveView() *waveView {
	return &waveView{visible: ui.NewSignal(false), live: ui.NewSignal(false), words: ui.NewSignal("")}
}

func (v *waveView) reset(level func() float32, live bool) {
	v.live.Set(live)
	v.level, v.busy, v.current, v.since, v.phase = level, false, 0, 0, 0
	v.history = [bars]float32{}
}

func (v *waveView) build() {
	// Без этого окно заливается фоном темы, и под капсулой видна подложка.
	ui.Current().Root().Style(s.Background(s.Transparent))

	var canvas ui.Element
	start := waveLoop(func(delta time.Duration) bool {
		v.tick(delta)
		canvas.Repaint()
		return v.visible.Peek()
	})
	ui.Effect(func() {
		if v.visible.Get() {
			start()
		}
	})

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Show(v.visible, func() {
			ctx := ui.Current()
			ui.DynamicOn(func() bool {
				return ctx.NativeGlassSupported() && !ctx.Preferences().ReduceTransparency
			}, func(glass bool) {
				pill := ui.Row().Style(
					s.Height(pillH), s.Radius(pillH/2), s.PaddingX(11), s.Gap(8), s.Align(s.Center),
					ui.Animate(&ui.Transition{Animation: ui.Smooth, ExitDuration: exitLength}),
					s.Enter(s.Opacity(0), s.Y(4)), s.Exit(s.Opacity(0), s.Y(3)),
				)
				if glass {
					pill.NativeGlass(ui.NativeGlassSpec{})
				} else {
					pill.Style(s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.BorderWidth(1), s.PaddingX(10))
				}
				pill.Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(7), s.NoShrink(true)).Children(func() {
						ui.Box().Style(s.Width(5.5), s.Height(5.5), s.Radius(3), s.Background(s.RGB(255, 150, 30)))
						canvas = ui.Box().Style(s.Width(waveW), s.Height(17)).Draw(v.draw)
					})
					ui.Show(func() bool { return v.live.Get() && v.words.Get() != "" }, func() {
						textStyle := s.Of(s.FontSize(13), s.FontWeight(500), s.SingleLine(true))
						ui.Text(func() string {
							return draftTail(v.words.Get(), func(text string) bool {
								return ctx.ShapeText(text, textStyle, 0).Width <= textW
							})
						}).Style(textStyle, s.MaxWidth(textW))
					})
				})
			})
		})
	})
}

// Keep new words in view, including in scripts with wide glyphs.
func draftTail(text string, fits func(string) bool) string {
	if fits(text) {
		return text
	}
	r := []rune(text)
	start := sort.Search(len(r), func(i int) bool { return fits("…" + string(r[i:])) })
	return "…" + string(r[start:])
}

func (v *waveView) tick(delta time.Duration) {
	v.phase += delta.Seconds()
	if v.busy || v.level == nil {
		return
	}
	// Сглаживание: быстро вверх, медленнее вниз.
	target, k := v.level(), float32(0.15)
	if target > v.current {
		k = 0.5
	}
	v.current += (target - v.current) * k
	for v.since += delta; v.since >= barStep; v.since -= barStep {
		copy(v.history[:], v.history[1:])
		v.history[bars-1] = v.current
	}
}

func (v *waveView) draw(p *ui.Painter, r ui.Rect) {
	midX, midY := r.X+r.W/2, r.Y+r.H/2
	if v.busy {
		for i := range 3 {
			wave := math.Max(0, math.Sin(v.phase*7-float64(i)*0.9))
			dot := ui.Rect{X: midX + float32(i-1)*8 - 2, Y: midY - 2 - float32(wave)*2, W: 4, H: 4}
			p.Fill(dot, s.Palette.Text.Alpha(0.4+0.6*float32(wave)), 2)
		}
		return
	}
	color := s.RGB(0, 133, 183)
	if p.Theme().Dark {
		color = s.RGB(80, 224, 255)
	}
	const barW = 2.5
	step := (r.W - barW) / (bars - 1)
	for i, level := range v.history {
		h := barW + level*(r.H-barW)
		bar := ui.Rect{X: r.X + float32(i)*step, Y: midY - h/2, W: barW, H: h}
		// Старые столбики бледнее.
		p.Fill(bar, color.Alpha(0.4+0.6*float32(i)/(bars-1)), barW/2)
	}
}
