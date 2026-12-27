// Package ui is the window: the machine on a pub's wall, the purse beside it,
// hints, menus and input.
package ui

import (
	"fmt"
	"image"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/vanvonvan/disc83/internal/machine"
	"github.com/vanvonvan/disc83/internal/store"
)

// Version is shown in the menu.
var Version = "dev"

// Ears plays the sound: the synthesiser, or nothing.
type Ears interface {
	Events(evs []machine.Event, m *machine.Machine)
	SetScene(turning int, paused bool)
	SetMaster(v float64)
	UI(name string)
}

type deaf struct{}

func (deaf) Events([]machine.Event, *machine.Machine) {}
func (deaf) SetScene(int, bool)                       {}
func (deaf) SetMaster(float64)                        {}
func (deaf) UI(string)                                {}

// input is one tick of what the player did.
type input struct {
	mx, my      float64
	click, held bool
	wheel       float64
	hit         [numActions]bool
	confirm     bool
	back        bool
	up, down    bool
	left, right bool
	mute, full  bool
	quit        bool
	pressed     []string
	focused     bool
}

func imageRect(x0, y0, x1, y1 float32) image.Rectangle {
	return image.Rect(int(math.Round(float64(x0))), int(math.Round(float64(y0))), int(math.Round(float64(x1))), int(math.Round(float64(y1))))
}

type box struct{ x, y, w, h float64 }

func (b box) has(x, y float64) bool { return x >= b.x && x < b.x+b.w && y >= b.y && y < b.y+b.h }

// flight is a coin on its way to the slot.
type flight struct {
	v, t int
	x, y float64
}

// App is the whole program as Ebitengine sees it.
type App struct {
	st    *store.Store
	m     *machine.Machine
	v     view
	ears  Ears
	binds binds
	w, h  int
	l     layout
	wall  *ebiten.Image

	sheet, menuSheet *ebiten.Image     // cards and menu, painted when they change
	keys             map[string]string // what is on them now
	coinArt          map[int]*ebiten.Image
	bar              box

	ticks int
	fly   []flight
	trayT int
	menu  *menu
	note  string // a message, for a while
	noteT int
	last  string // what the last game gave
	aim   string // how well Risiko was pressed
	full  bool
	quit  bool
	hover string
	saved int
	shown float64 // the purse as it is counted up on screen
}

const slotX, slotY = 1077.0, 229.0

// NewApp opens the game. ears may be nil. startErr, if any, is shown.
func NewApp(st *store.Store, ears Ears, startErr error) *App {
	ebiten.SetWindowTitle("Disc '83")
	w, h := 1360, 1000
	if st.Width > 0 && st.Height > 0 {
		w, h = st.Width, st.Height
	}
	if m := ebiten.Monitor(); m != nil {
		w, h = fitWindow(w, h, st.Width > 0, m)
	}
	ebiten.SetWindowSize(w, h)
	ebiten.SetWindowSizeLimits(minW, minH, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	a := newApp(st, ears)
	a.full = st.Fullscreen
	ebiten.SetFullscreen(a.full)
	if startErr != nil {
		a.say(startErr.Error(), 900)
	}
	return a
}

const minW, minH = 900, 640

// fitWindow keeps a window on its monitor. A first window is as tall as is
// comfortable, since the machine is tall.
func fitWindow(w, h int, chosen bool, m interface{ Size() (int, int) }) (int, int) {
	mw, mh := m.Size()
	if mw <= 0 || mh <= 0 {
		return w, h
	}
	if !chosen {
		h = mh * 86 / 100
		w = h * 136 / 100
	}
	return max(minW, min(w, mw*95/100)), max(minH, min(h, mh*92/100))
}

func newApp(st *store.Store, ears Ears) *App {
	if ears == nil {
		ears = deaf{}
	}
	m := st.Machine
	if m == nil {
		m = &machine.Machine{}
	}
	m.Seed(rand.Uint64())
	m.Mend()
	st.Machine = m
	a := &App{st: st, m: m, ears: ears, binds: loadBinds(st.Controls)}
	a.v.roll = float64(m.Games)
	a.shown = float64(st.Purse)
	a.volume()
	return a
}

func (a *App) volume() {
	v := a.st.Volume
	if a.st.Muted {
		v = 0
	}
	a.ears.SetMaster(v * v * 1.3)
}

func (a *App) say(s string, ticks int) { a.note, a.noteT = s, ticks }

func (a *App) save() {
	a.st.Controls = a.binds.save()
	if err := a.st.Save(); err != nil {
		a.say("Your game can't be saved here. You can go on playing.", 600)
	}
}

// Layout makes one pixel of the picture one pixel of the screen.
func (a *App) Layout(w, h int) (int, int) { panic("LayoutF is used") }

// LayoutF is Layout for screens with a scale.
func (a *App) LayoutF(w, h float64) (float64, float64) {
	s := 1.0
	if m := ebiten.Monitor(); m != nil {
		s = m.DeviceScaleFactor()
	}
	return math.Ceil(w * s), math.Ceil(h * s)
}

func (a *App) read() *input {
	in := &input{focused: ebiten.IsFocused()}
	in.mx, in.my = ebiten.CursorPositionF()
	in.click = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	in.held = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	_, in.wheel = ebiten.Wheel()
	hit := inpututil.IsKeyJustPressed
	cmd := ebiten.IsKeyPressed(ebiten.KeyMeta) || ebiten.IsKeyPressed(ebiten.KeyControl)
	in.quit = cmd && (hit(ebiten.KeyQ) || hit(ebiten.KeyW))
	in.full = hit(ebiten.KeyF11) || cmd && hit(ebiten.KeyF)
	if cmd {
		return in
	}
	for i := range in.hit {
		in.hit[i] = a.binds.hit(action(i))
	}
	in.confirm = hit(ebiten.KeyEnter) || hit(ebiten.KeyNumpadEnter)
	in.back = hit(ebiten.KeyEscape)
	in.up, in.down = hit(ebiten.KeyArrowUp), hit(ebiten.KeyArrowDown)
	in.left, in.right = hit(ebiten.KeyArrowLeft), hit(ebiten.KeyArrowRight)
	in.mute = hit(ebiten.KeyM)
	in.pressed = justPressedNames()
	return in
}

// Update runs one tick.
func (a *App) Update() error {
	if ebiten.IsWindowBeingClosed() {
		a.quit = true
	}
	a.step(a.read())
	if a.quit {
		a.pocket()
		if !ebiten.IsFullscreen() {
			if w, h := ebiten.WindowSize(); w > 0 && h > 0 {
				a.st.Width, a.st.Height = w, h
			}
		}
		a.save()
		return ebiten.Termination
	}
	shape := ebiten.CursorShapeDefault
	if a.hover != "" {
		shape = ebiten.CursorShapePointer
	}
	ebiten.SetCursorShape(shape)
	return nil
}

func (a *App) toggleFull() {
	a.full = !a.full
	a.st.Fullscreen = a.full
	ebiten.SetFullscreen(a.full)
}

// step is Update without the window, so tests can play everything.
func (a *App) step(in *input) {
	a.ticks++
	if a.noteT > 0 {
		a.noteT--
	}
	if in.quit {
		a.quit = true
		return
	}
	if in.full {
		a.toggleFull()
	}
	if in.mute && (a.menu == nil || a.menu.waiting == nil) {
		a.st.Muted = !a.st.Muted
		a.volume()
		if a.st.Muted {
			a.say("Sound off. Press M to hear it again.", 150)
		} else {
			a.say("Sound on.", 90)
		}
	}
	a.hover = ""
	if a.menu != nil {
		a.ears.SetScene(0, true)
		a.menu.update(a, in)
		return
	}
	if in.back {
		a.open(pageMain)
		return
	}
	if !in.focused && a.m.Phase != machine.Idle {
		// Money goes only while somebody is there.
		a.ears.SetScene(0, true)
		return
	}
	a.play(in)
}

// insert sends a coin from the purse to the slot.
func (a *App) insert(v int) {
	inAir := 0
	for _, f := range a.fly {
		inAir += f.v
	}
	switch {
	case a.st.Purse < v:
		a.say("You don't have that coin any more.", 120)
		a.ears.UI("move")
	case a.m.Credit+inAir+v > machine.MaxCredit:
		a.say("The machine is full: it holds 100 DM.", 150)
		a.ears.UI("move")
	default:
		a.st.Purse -= v
		c := a.l.coin[coinIndex(v)]
		a.fly = append(a.fly, flight{v: v, x: c.x + c.w/2, y: c.y + c.h/2})
	}
}

var coinValues = [4]int{10, 100, 200, 500}

func coinIndex(v int) int {
	for i, c := range coinValues {
		if c == v {
			return i
		}
	}
	return 0
}

// Broke reports whether there isn't enough left for a game.
func (a *App) broke() bool {
	total := a.st.Purse + a.m.Credit + a.m.Tray
	return total < machine.Price && len(a.fly) == 0 && (a.m.Phase == machine.Idle || a.m.Phase == machine.Rest)
}

func (a *App) fetch() {
	a.st.Purse += store.Pocket
	a.st.Fetched++
	a.ears.UI("press")
	a.save()
}

func (a *App) press(b machine.Button) {
	a.v.press[b] = 1
	switch {
	case b == machine.Start && a.m.Phase == machine.Rest && a.m.Credit >= machine.Price && !a.m.Quick:
		a.say("The next game starts by itself: a game lasts at least 15 seconds.", 150)
	case b == machine.StopAll && a.m.Phase == machine.SpinMiddle && !a.m.Wheels[machine.Middle].Stopping:
		a.say("The middle disc has its own Stop: the middle button ("+a.binds.short(actHalf)+").", 150)
	case b == machine.StopHalf && a.m.Phase == machine.SpinRight && !a.m.Wheels[machine.Right].Stopping:
		a.say("That stops the middle disc next. The right one has the right Stop ("+a.binds.short(actStop)+").", 150)
	}
	a.m.Press(b)
}

// pocket takes back coins that are still in the air.
func (a *App) pocket() {
	for _, f := range a.fly {
		a.st.Purse += f.v
	}
	a.fly = nil
}

func (a *App) play(in *input) {
	// Buttons, by key or mouse.
	for i, b := range []machine.Button{machine.RiskLeft, machine.Start, machine.StopHalf, machine.StopAll, machine.RiskRight} {
		if in.hit[actRiskLeft+action(i)] {
			a.press(b)
		}
	}
	ux, uy := a.l.unit(in.mx, in.my)
	if b, ok := buttonUnder(ux, uy); ok {
		a.hover = "button"
		if in.click {
			a.press(b)
		}
	}
	for i, v := range coinValues {
		over := a.l.coin[i].has(in.mx, in.my) && a.st.Purse >= v
		if over {
			a.hover = "coin"
		}
		if in.hit[actCoin10+action(i)] || over && in.click {
			a.insert(v)
		}
	}
	if in.hit[actPayout] || a.l.payout.has(in.mx, in.my) && in.click {
		if a.m.Credit-a.m.Due > 0 && a.canPay() {
			a.m.Payout()
			a.trayT = 0
		} else if a.m.Credit > 0 {
			a.say("The machine pays out when this game is over.", 150)
		}
	}
	if a.l.payout.has(in.mx, in.my) && a.m.Credit > 0 {
		a.hover = "payout"
	}
	if a.l.menu.has(in.mx, in.my) {
		a.hover = "menu"
		if in.click {
			a.open(pageMain)
			return
		}
	}
	if a.broke() {
		if a.l.fetch.has(in.mx, in.my) {
			a.hover = "fetch"
			if in.click {
				a.fetch()
			}
		} else if in.confirm {
			a.fetch()
		}
	}

	for i := 0; i < len(a.fly); i++ {
		f := &a.fly[i]
		f.t++
		if f.t >= flightTicks {
			if !a.m.Insert(f.v) {
				a.st.Purse += f.v
			}
			a.v.flash = 1
			a.fly = append(a.fly[:i], a.fly[i+1:]...)
			i--
		}
	}
	if a.m.Tray > 0 {
		if a.trayT++; a.trayT > 110 {
			a.st.Purse += a.m.TakeTray()
			a.trayT = 0
			a.save()
		}
	}

	evs := a.m.Step()
	for _, e := range evs {
		a.tell(e)
	}
	a.ears.Events(evs, a.m)
	n := 0
	for _, w := range a.m.Wheels {
		if w.Turning {
			n++
		}
	}
	a.ears.SetScene(n, false)
	a.v.update(a.m)
	if d := float64(a.st.Purse) - a.shown; math.Abs(d) < 5 {
		a.shown = float64(a.st.Purse)
	} else {
		a.shown += d * 0.2
	}
}

const flightTicks = 26

func (a *App) canPay() bool { return a.m.Phase == machine.Idle || a.m.Phase == machine.Rest }

// tell keeps a line about what the last game gave.
func (a *App) tell(e machine.Event) {
	r := a.m.Result
	switch e.Kind {
	case machine.EvStart:
		a.last, a.aim = "", ""
		a.save()
	case machine.EvNoWin:
		a.last = "Nothing this time."
	case machine.EvWin:
		switch r.Kind {
		case machine.Money:
			a.last = "A win of " + money(r.Amount) + "."
		case machine.YellowDraw:
			a.last = "A win of " + money(r.Amount) + ": the lights draw for more."
		case machine.RedDraw:
			a.last = "SUNS! The lights draw your special games."
		case machine.HoneyDraw:
			a.last = "SUNS WITH TWO DISCS! At least 10 special games."
		case machine.Three:
			a.last = "3 DM in a special game."
		}
	case machine.EvAimed:
		switch {
		case e.N < 0:
			a.aim = fmt.Sprintf("%.2f seconds too early.", float64(-e.N)/60)
		case e.N > 0:
			a.aim = fmt.Sprintf("%.2f seconds too late.", float64(e.N)/60)
		default:
			a.aim = fmt.Sprintf("In time: %.2f s after the light.", float64(a.m.Held)/60)
		}
	case machine.EvLost:
		a.last = "Lost it."
		if a.m.OwedSG > 0 {
			a.last = fmt.Sprintf("Lost the rest, but %d special games are yours.", a.m.OwedSG)
		}
	case machine.EvTaken:
		p := a.m.Prize()
		if p.Games > 0 {
			a.last = fmt.Sprintf("%d special games for you.", min(a.m.OwedSG, machine.MaxGames-a.m.Games))
		} else if p.Money > 0 {
			a.last = money(a.m.OwedDM) + " for you."
		}
	case machine.EvHalf:
		a.last = fmt.Sprintf("%d special games are safe.", e.N)
	case machine.EvAuto:
		b, on := machine.Button(e.N/2), e.N%2 == 1
		switch {
		case b == machine.Start && on:
			a.say("Start automatic on: the left disc turns again by itself, unless it shows a sun. Press Start again to end it.", 330)
		case b == machine.Start:
			a.say("Start automatic off: you decide again.", 150)
		case on:
			a.say("Risiko automatic on: the machine gambles money by itself. Press the button again to end it.", 330)
		default:
			a.say("Risiko automatic off: you decide again.", 150)
		}
	case machine.EvEmpty:
		a.say("A game costs 0.30 DM. Put in a coin first.", 150)
	}
}

func money(pf int) string { return fmt.Sprintf("%d.%02d DM", pf/100, pf%100) }

// prize writes a prize for people.
func prize(p machine.Prize) string {
	if p.Games > 0 {
		return fmt.Sprintf("%d special games", p.Games)
	}
	return money(p.Money)
}
