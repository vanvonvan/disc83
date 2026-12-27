package ui

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

type page int

const (
	pageMain page = iota
	pageHow
	pageSettings
	pageKeys
)

type item struct {
	label string
	value func(a *App) string
	do    func(a *App, dir int) // dir 0: chosen, -1 or 1: changed
}

type slot struct {
	a action
	s int
}

// menu lies over the machine, which stands still meanwhile.
type menu struct {
	page    page
	at      int
	rows    []box
	waiting *slot // a key is asked for
	msg     string
}

func (a *App) open(p page) {
	a.menu = &menu{page: p}
	a.ears.UI("press")
}

func (a *App) close() {
	a.menu = nil
	a.save()
}

func (m *menu) turn(p page, at int) { *m = menu{page: p, at: at} }

func onOff(v bool) string {
	if v {
		return "on"
	}
	return "off"
}

func (m *menu) items() []item {
	switch m.page {
	case pageMain:
		return []item{
			{"Back to the machine", nil, func(a *App, d int) { a.close() }},
			{"How it works", nil, func(a *App, d int) { a.menu.turn(pageHow, 0) }},
			{"Settings", nil, func(a *App, d int) { a.menu.turn(pageSettings, 0) }},
			{"Quit", nil, func(a *App, d int) { a.quit = true }},
		}
	case pageSettings:
		return []item{
			{"Volume", func(a *App) string { return fmt.Sprintf("%d%%", int(math.Round(a.st.Volume*100))) }, func(a *App, d int) {
				v := math.Round(a.st.Volume*10) + float64(d)
				if d == 0 {
					if v++; v > 10 {
						v = 0
					}
				}
				a.st.Volume = min(max(v, 0), 10) / 10
				a.volume()
			}},
			{"Sound", func(a *App) string { return onOff(!a.st.Muted) }, func(a *App, d int) { a.st.Muted = !a.st.Muted; a.volume() }},
			{"Pace", func(a *App) string {
				if a.m.Quick {
					return "quick"
				}
				return "as in 1983"
			}, func(a *App, d int) { a.m.Quick = !a.m.Quick }},
			{"Go on by itself", func(a *App) string { return onOff(!a.m.Hold) }, func(a *App, d int) { a.m.Hold = !a.m.Hold }},
			{"Full screen", func(a *App) string { return onOff(a.full) }, func(a *App, d int) { a.toggleFull() }},
			{"Keys", nil, func(a *App, d int) {
				if d == 0 {
					a.menu.turn(pageKeys, 0)
				}
			}},
			{"Back", nil, func(a *App, d int) {
				if d == 0 {
					a.menu.turn(pageMain, 2)
				}
			}},
		}
	case pageHow:
		return []item{{"Back", nil, func(a *App, d int) { a.menu.turn(pageMain, 1) }}}
	}
	return nil
}

func (m *menu) back(a *App) {
	switch m.page {
	case pageMain:
		a.close()
	case pageKeys:
		m.turn(pageSettings, 5)
	default:
		m.turn(pageMain, int(m.page))
	}
	a.ears.UI("move")
}

func (m *menu) update(a *App, in *input) {
	if m.page == pageKeys {
		m.updateKeys(a, in)
		return
	}
	if in.back {
		m.back(a)
		return
	}
	items := m.items()
	move := 0
	if in.up {
		move = -1
	}
	if in.down {
		move = 1
	}
	if move != 0 {
		m.at = (m.at + move + len(items)) % len(items)
		a.ears.UI("move")
	}
	click := false
	for i, r := range m.rows {
		if i < len(items) && r.has(in.mx, in.my) {
			a.hover = "row"
			if in.click {
				m.at, click = i, true
			}
		}
	}
	it := items[m.at]
	switch {
	case in.confirm || click:
		a.ears.UI("press")
		it.do(a, 0)
	case (in.left || in.right) && it.value != nil:
		d := 1
		if in.left {
			d = -1
		}
		a.ears.UI("move")
		it.do(a, d)
	}
}

// updateKeys runs the page of keys: rows 0 to numActions-1 have two slots;
// after them come "As before" and "Back".
func (m *menu) updateKeys(a *App, in *input) {
	if m.waiting != nil {
		if in.back {
			m.waiting, m.msg = nil, ""
			return
		}
		for _, n := range in.pressed {
			if n == mouseLeft {
				if in.click {
					m.waiting, m.msg = nil, ""
				}
				return
			}
			if !validBind(n) {
				m.msg = bindLabel(n) + " always does the same thing. Press another key."
				continue
			}
			if !a.binds.set(m.waiting.a, m.waiting.s, n) {
				m.msg = bindLabel(n) + " is the only key of something else. Give that another key first."
				m.waiting = nil
				return
			}
			m.waiting, m.msg = nil, ""
			a.ears.UI("press")
			return
		}
		return
	}
	if in.back {
		m.back(a)
		return
	}
	n := int(numActions)*2 + 2
	step := 0
	switch {
	case in.up:
		step = -2
	case in.down:
		step = 2
	case in.left:
		step = -1
	case in.right:
		step = 1
	}
	if step != 0 {
		m.at = min(max(m.at+step, 0), n-1)
		a.ears.UI("move")
	}
	pick := in.confirm
	for i, r := range m.rows {
		if r.has(in.mx, in.my) {
			a.hover = "row"
			if in.click {
				m.at, pick = i, true
			}
		}
	}
	if !pick {
		return
	}
	a.ears.UI("press")
	switch {
	case m.at == n-2:
		a.binds = defaultBinds()
		m.msg = "All keys are as they were at first."
	case m.at == n-1:
		m.turn(pageSettings, 5)
	default:
		m.waiting = &slot{action(m.at / 2), m.at % 2}
		m.msg = "Press the new key. Escape leaves it as it is."
	}
}

var how = []struct{ title, text string }{
	{"What you want", "Three suns. They bring special games, and in those every striped field pays 3 DM."},
	{"A game", "It costs 0.30 DM. Three discs stop: left, right, middle. An amount counts in the upper or the lower window. Three equal amounts win it. The sun in the middle stands for any amount; alone it counts as 0.30."},
	{"Your part", "Press Start to begin, and again while it is lit to turn the left disc once more, unless it shows a sun. Stop the other two early if you like: that is luck, never timing."},
	{"Risk", "A win lights up on a ladder. The next step and 00 light up in turn. Press Risiko while the step is lit to climb; on 00 all is lost. Higher up, the step is lit shorter and 00 longer. The right Stop takes the win. From 5 special games on, the middle Stop keeps about half, once a game."},
	{"Suns", "The small DISC signs below them choose the draw: none, the right ladder; one, the left ladder; two, the ring in the middle. With 13 or 17 special games left, the sun in the middle alone is enough."},
	{"The money", "It is play money. If you never risk, the machine gives back about 90 of every 100 DM. Good timing on the ladders beats it. Some of its odds can't be read any more and are guesses."},
}

func (m *menu) draw(a *App, dst *ebiten.Image) {
	l, u := a.l, a.l.u
	p := pen{dst, 0, 0, 1}
	p.fill(p.poly(pt{0, 0}, pt{l.w, 0}, pt{l.w, l.h}, pt{0, l.h}), fade(ink, 0.62))
	w, h := 420.0, 400.0
	title := "Disc '83"
	switch m.page {
	case pageHow:
		w, h, title = 700, 590, "How it works"
	case pageSettings:
		h, title = 460, "Settings"
	case pageKeys:
		w, h, title = 600, 625, "Keys"
	}
	if f := min(l.w*0.96/w, l.h*0.96/h); u > f {
		u = f
	}
	b := box{(l.w - w*u) / 2, (l.h - h*u) / 2, w * u, h * u}
	old := a.l.u
	a.l.u = u
	defer func() { a.l.u = old }()
	a.card(dst, b)
	x := b.x + 34*u
	iw := b.w - 68*u
	drawText(dst, title, x, b.y+58*u, 28*u, fat, left, hex(0xf2c14a))
	m.rows = m.rows[:0]

	if m.page == pageKeys {
		m.drawKeys(a, dst, b, u)
		return
	}
	y := b.y + 88*u
	if m.page == pageHow {
		for _, s := range how {
			drawText(dst, s.title, x, y+8*u, 15*u, bold, left, hex(0xffb35c))
			lines := wrap(s.text, 14.5*u, body, iw-130*u)
			for i, line := range lines {
				drawText(dst, line, x+130*u, y+(8+float64(i)*20)*u, 14.5*u, body, left, cream)
			}
			y += (float64(len(lines))*20 + 13) * u
		}
		y = b.y + b.h - 66*u
	}
	for i, it := range m.items() {
		r := box{x - 10*u, y, iw + 20*u, 42 * u}
		m.rows = append(m.rows, r)
		on := i == m.at
		if on {
			p.fill(p.round(r.x, r.y, r.w, r.h, 6*u), hex(0x5c3a24))
			p.stroke(p.round(r.x, r.y, r.w, r.h, 6*u), 1.2*u, hex(0xe6c678))
		}
		drawText(dst, it.label, x+4*u, y+27*u, 18*u, bold, left, cream)
		if it.value != nil {
			drawText(dst, it.value(a), x+iw-4*u, y+27*u, 17*u, body, right, hex(0xffcf8a))
		}
		y += 48 * u
	}
	if m.page == pageMain {
		for i, s := range []string{"After a German wall machine of 1983. Play money only.", "Version " + Version} {
			drawText(dst, s, x, b.y+b.h-(46-float64(i)*18)*u, 12.5*u, body, left, hex(0xa8957a))
		}
	}
}

func (m *menu) drawKeys(a *App, dst *ebiten.Image, b box, u float64) {
	p := pen{dst, 0, 0, 1}
	x, iw := b.x+34*u, b.w-68*u
	cell := func(r box, s string, on bool) {
		m.rows = append(m.rows, r)
		ground, edge := hex(0x2c1c14), hex(0x5a4320)
		if on {
			ground, edge = hex(0x5c3a24), hex(0xe6c678)
		}
		p.fill(p.round(r.x, r.y, r.w, r.h, 5*u), ground)
		p.stroke(p.round(r.x, r.y, r.w, r.h, 5*u), 1.2*u, edge)
		drawText(dst, s, r.x+r.w/2, r.y+r.h/2+5.5*u, 15*u, bold, center, cream)
	}
	y := b.y + 78*u
	for i := range int(numActions) {
		drawText(dst, actionLabels[i], x, y+24*u, 16*u, body, left, cream)
		for s := range 2 {
			label := bindLabel(a.binds[i][s])
			if m.waiting != nil && *m.waiting == (slot{action(i), s}) {
				label = "press a key"
			}
			cell(box{x + iw - (2-float64(s))*138*u + 6*u, y + 2*u, 132 * u, 34 * u}, label, m.at == i*2+s)
		}
		y += 42 * u
	}
	for i, s := range []string{"As at first", "Back"} {
		cell(box{x + float64(i)*146*u, y + 10*u, 138 * u, 36 * u}, s, m.at == int(numActions)*2+i)
	}
	msg := m.msg
	if msg == "" {
		msg = "Escape: menu.  M: sound.  F11: full screen."
	}
	for i, line := range wrap(msg, 13.5*u, body, iw) {
		drawText(dst, line, x, y+(72+float64(i)*17)*u, 13.5*u, body, left, hex(0xffcf8a))
	}
}
