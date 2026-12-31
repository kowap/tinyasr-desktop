package main

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// waveTime — сколько длится одна анимация волны в шапке.
const waveTime = 1200 * time.Millisecond

// restHeights — высоты столбиков значка в сетке 18×18.
var restHeights = [...]float64{3, 8, 13, 7, 3}

// waveAnim — высота столбика i в момент t (0…1). В начале и в конце это
// высота значка, чтобы движение не обрывалось.
type waveAnim func(t float64, i int) float64

var waveAnims = []waveAnim{
	// Пение: столбики прыгают вразнобой. Играет при открытии панели.
	func(t float64, i int) float64 {
		env := math.Sin(math.Pi * t)
		jump := 3 + 10*math.Abs(math.Sin(t*11+float64(i)*1.1))
		return restHeights[i]*(1-env) + jump*env
	},
	// Волна пробегает слева направо.
	func(t float64, i int) float64 {
		d := t*9 - 2.5 - float64(i)
		return min(restHeights[i]+7*math.Exp(-d*d), 15)
	},
	// Два удара сердца.
	func(t float64, i int) float64 {
		beat := func(at float64) float64 { return math.Exp(-math.Pow((t-at)/0.08, 2)) }
		return min(restHeights[i]*(1+0.8*beat(0.25)+0.6*beat(0.55)), 15)
	},
	// Столбики по очереди сжимаются в точки и вырастают обратно.
	func(t float64, i int) float64 {
		local := min(max(t*1.4-float64(i)*0.1, 0), 1)
		return restHeights[i] * (1 - math.Sin(math.Pi*local))
	},
	// Форма прокручивается по кругу и возвращается на место.
	func(t float64, i int) float64 {
		n := len(restHeights)
		pos := float64(i) + float64(n)*t*t*(3-2*t)
		a := int(pos)
		f := pos - float64(a)
		return restHeights[a%n]*(1-f) + restHeights[(a+1)%n]*f
	},
}

// badgeWave — волна в шапке: «поёт» при открытии панели, потом, пока панель
// открыта, время от времени играет случайную анимацию.
func (p *panel) badgeWave() {
	var elapsed time.Duration
	var canvas ui.Element
	var timer *time.Timer
	current := 0
	play := ui.NewSignal(0) // меняется, когда пора играть следующую
	opened := p.opened

	loop := ui.OnFrame(func(f ui.Frame) bool {
		elapsed += f.Delta
		canvas.Repaint()
		return elapsed < waveTime
	})
	var schedule func()
	schedule = func() {
		pause := 4*time.Second + rand.N(5*time.Second)
		timer = time.AfterFunc(pause, func() {
			mygo.RunOnMain(func() {
				// Панель закрыли или открыли заново: этот таймер больше не нужен.
				if p.win == nil || p.opened != opened {
					return
				}
				// Любая другая, не та же самая подряд.
				current = (current + 1 + rand.IntN(len(waveAnims)-1)) % len(waveAnims)
				elapsed = 0
				play.Set(play.Peek() + 1)
				schedule()
			})
		})
	}
	ui.Effect(func() {
		play.Get()
		loop.Start()
	})
	schedule()
	ui.OnCleanup(func() { timer.Stop() })

	canvas = ui.Box().Style(s.Width(20), s.Height(20)).Draw(func(dc *ui.Painter, r ui.Rect) {
		k := r.W / 18
		t := min(elapsed.Seconds()/waveTime.Seconds(), 1)
		for i := range restHeights {
			h := float32(waveAnims[current](t, i)+1.8) * k // 1.8 — скруглённые концы
			bar := ui.Rect{X: r.X + (1.1+3.5*float32(i))*k, Y: r.Y + (r.H-h)/2, W: 1.8 * k, H: h}
			dc.Fill(bar, s.RGB(255, 255, 255), 0.9*k)
		}
	})
}

// waveform rests between recordings. Only an active take needs a frame loop.
func (p *panel) waveform() {
	heights := [...]float32{
		3, 5, 8, 16, 11, 5, 8, 15, 24, 16, 9, 6, 12, 18, 10, 6, 13, 22, 30, 20, 12, 16,
		28, 37, 26, 18, 11, 6, 11, 17, 10, 7, 13, 22, 28, 19, 9, 5, 10, 14, 8, 4, 6, 4, 3,
	}
	var current float32
	var phase float64
	canvas := ui.Box().Style(s.Width(244), s.Height(38)).Draw(func(dc *ui.Painter, r ui.Rect) {
		from, to := s.RGB(27, 144, 239), s.RGB(0, 169, 193)
		if dc.Theme().Dark {
			from, to = s.RGB(71, 178, 255), s.RGB(87, 238, 255)
		}
		for i, h := range heights {
			t := float32(i) / float32(len(heights)-1)
			if p.level != nil {
				motion := float32(0.7 + 0.3*math.Sin(phase*12-float64(i)*0.75))
				h = min(r.H, 3+current*(h+8)*motion)
			}
			fade := min(1, 0.4+min(t, 1-t)*3)
			color := from.Mix(to, min(1, t*1.8)).Alpha(fade)
			dc.Fill(ui.Rect{X: r.X + t*(r.W-3), Y: r.Y + (r.H-h)/2, W: 3, H: h}, color, 1.5)
		}
	})
	loop := ui.OnFrame(func(f ui.Frame) bool {
		if p.level == nil {
			return false
		}
		phase += f.Delta.Seconds()
		current += (p.level() - current) * 0.35
		canvas.Repaint()
		return true
	})
	ui.Effect(func() {
		if p.cancelRecording.Get() != nil {
			loop.Start()
		} else {
			current = 0
			canvas.Repaint()
		}
	})
}
