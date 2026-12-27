package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/disc83/internal/machine"
	"github.com/vanvonvan/disc83/internal/store"
)

// layout says where everything is, in pixels.
type layout struct {
	w, h   float64
	u      float64 // one unit of the cards
	k      float64 // pixels per unit of the machine
	mx, my float64
	now    box // the card that says what to do
	purse  box
	coin   [4]box
	payout box
	fetch  box
	menu   box
	stats  float64 // where the line about the money begins
}

func (l *layout) unit(x, y float64) (float64, float64) {
	return (x-l.mx)/l.k + mx0, (y-l.my)/l.k + my0
}

func plan(w, h float64) layout {
	l := layout{w: w, h: h}
	const cardH = 440.0
	l.k = h * 0.965 / mh
	side := (w - mw*l.k) / 2
	wide := side >= h*0.235
	if wide {
		l.u = min(h/900, side/330)
		l.mx, l.my = math.Round((w-mw*l.k)/2), math.Round(h*0.016)
		cw := 290 * l.u
		l.now = box{(side - cw) / 2, h*0.5 - cardH/2*l.u, cw, cardH * l.u}
		l.purse = box{w - side + (side-cw)/2, h*0.5 - cardH/2*l.u, cw, cardH * l.u}
	} else {
		// A narrow window: the cards stand below each other at the right.
		l.u = h / 960
		cw := 290 * l.u
		if room := w - cw - 36*l.u; mw*l.k > room {
			if room < w*0.55 {
				room = w * 0.55
				l.u = (w - room) / 326
				cw = 290 * l.u
			}
			l.k = room / mw
		}
		gap := (w - mw*l.k - cw) / 3
		l.mx, l.my = math.Round(gap), math.Round((h-mh*l.k)/2)
		x := gap*2 + mw*l.k
		top := max((h-(2*cardH+16)*l.u)/2, 50*l.u)
		l.now = box{x, top, cw, cardH * l.u}
		l.purse = box{x, top + (cardH+16)*l.u, cw, cardH * l.u}
	}
	u := l.u
	for i := range l.coin {
		l.coin[i] = box{l.purse.x + (18+float64(i)*64)*u, l.purse.y + 128*u, 62 * u, 84 * u}
	}
	l.payout = box{l.purse.x + 20*u, l.purse.y + 224*u, 250 * u, 38 * u}
	l.fetch = box{l.purse.x + 20*u, l.purse.y + 224*u, 250 * u, 38 * u}
	l.stats = l.purse.y + 292*u
	l.menu = box{w - 92*u, 12 * u, 80 * u, 30 * u}
	return l
}

func (a *App) arrange(w, h int) {
	if a.w == w && a.h == h {
		return
	}
	a.w, a.h = w, h
	a.l = plan(float64(w), float64(h))
	a.v.resize(a.l.k)
	if a.wall != nil {
		a.wall.Deallocate()
	}
	for _, i := range []**ebiten.Image{&a.sheet, &a.menuSheet} {
		if *i != nil {
			(*i).Deallocate()
		}
		*i = ebiten.NewImage(w, h)
	}
	for _, c := range a.coinArt {
		c.Deallocate()
	}
	a.coinArt = map[int]*ebiten.Image{}
	for _, v := range coinValues {
		n := int(68 * a.l.u)
		a.coinArt[v] = ebiten.NewImage(n, n)
		pen{a.coinArt[v], -34, -34, a.l.u}.coin(v, 0, 0, 1)
	}
	a.keys = map[string]string{}
	a.wall = ebiten.NewImage(w, h)
	o := &ebiten.DrawRectShaderOptions{Uniforms: map[string]any{
		"Size":  []float32{float32(w), float32(h)},
		"Light": []float32{float32(a.l.mx + mw*a.l.k/2), float32(h) * 0.36},
		"Unit":  float32(float64(h) / 900),
	}}
	a.wall.DrawRectShader(w, h, wallShader, o)
	p := pen{a.wall, 0, 0, 1}
	k := a.l.k
	p.soft(34*k, 0.85, func(q pen) {
		q.fill(q.round(a.l.mx+16*k, a.l.my+34*k, 890*k, 1240*k, 20*k), ink)
	})
}

// Draw paints a frame.
func (a *App) Draw(dst *ebiten.Image) {
	b := dst.Bounds()
	a.arrange(b.Dx(), b.Dy())
	dst.DrawImage(a.wall, &ebiten.DrawImageOptions{Blend: ebiten.BlendCopy})
	a.v.draw(dst, a.m, a.l.mx, a.l.my)
	h := a.hint()
	lit := [machine.NumButtons]bool{}
	for i, v := range a.v.lamps.Button {
		lit[i] = v > 0.5
	}
	a.keep(dst, a.sheet, "now", a.l.now, fmt.Sprint(h, a.last, a.aim, lit, a.m.AutoStart, a.m.AutoRisk, a.binds, a.m.Phase == machine.Risk), func(img *ebiten.Image) { a.drawNow(img, h) })
	if a.m.Phase == machine.Risk {
		p := pen{dst, 0, 0, 1}
		b := a.bar
		p.rect(b.x, b.y, b.w, b.h, hex(0x3a2418))
		p.rect(b.x, b.y, b.w*a.m.RiskLeftOver(), b.h, hex(0xffa020))
	}
	a.keep(dst, a.sheet, "purse", a.l.purse, fmt.Sprint(int(a.shown), a.st.Purse, a.net(), a.m.Credit, a.canPay(), a.broke(), a.hover == "payout", a.hover == "fetch", a.m.Stats, a.binds), a.drawPurse)
	a.drawCoins(dst)
	a.keep(dst, a.sheet, "menu", a.l.menu, fmt.Sprint(a.hover == "menu"), func(img *ebiten.Image) {
		a.button(img, a.l.menu, "Menu", a.hover == "menu", true, 13)
	})
	a.drawFlights(dst)
	if a.menu != nil {
		all := box{0, 0, a.l.w, a.l.h}
		key := fmt.Sprint(a.menu.page, a.menu.at, a.menu.waiting != nil, a.menu.msg, a.st.Volume, a.st.Muted, a.m.Quick, a.m.Hold, a.full, a.binds)
		a.keep(dst, a.menuSheet, "over", all, key, func(img *ebiten.Image) { a.menu.draw(a, img) })
	} else {
		delete(a.keys, "over")
	}
	a.drawNote(dst)
}

// keep paints a piece of the screen only when its key changes.
func (a *App) keep(dst, sheet *ebiten.Image, id string, b box, key string, paint func(img *ebiten.Image)) {
	r := imageRect(float32(b.x-4*a.l.u), float32(b.y-4*a.l.u), float32(b.x+b.w+8*a.l.u), float32(b.y+b.h+10*a.l.u)).Intersect(sheet.Bounds())
	if r.Empty() {
		return
	}
	part := sheet.SubImage(r).(*ebiten.Image)
	if a.keys[id] != key {
		a.keys[id] = key
		part.Clear()
		paint(part)
	}
	o := &ebiten.DrawImageOptions{}
	o.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	dst.DrawImage(part, o)
}

// card is a sheet of dark enamel with a gold line.
func (a *App) card(dst *ebiten.Image, b box) {
	p := pen{dst, 0, 0, 1}
	u := a.l.u
	p.fill(p.round(b.x+2*u, b.y+5*u, b.w, b.h, 10*u), fade(ink, 0.45))
	p.fill(p.round(b.x, b.y, b.w, b.h, 10*u), fade(hex(0x1d110d), 0.95))
	p.stroke(p.round(b.x+4*u, b.y+4*u, b.w-8*u, b.h-8*u, 7*u), 1.2*u, hex(0x8d6a2e))
}

func (a *App) button(dst *ebiten.Image, b box, s string, hover, on bool, size float64) {
	p := pen{dst, 0, 0, 1}
	u := a.l.u
	ground, edge, txt := hex(0x3a241a), hex(0xa07c3a), cream
	if hover && on {
		ground, edge = hex(0x5c3a24), hex(0xe6c678)
	}
	if !on {
		ground, edge, txt = hex(0x251812), hex(0x4a3820), hex(0x8b7a68)
	}
	p.fill(p.round(b.x, b.y, b.w, b.h, 6*u), ground)
	p.stroke(p.round(b.x, b.y, b.w, b.h, 6*u), 1.2*u, edge)
	drawText(dst, s, b.x+b.w/2, b.y+b.h/2+size*0.35*u, size*u, bold, center, txt)
}

// hint is what the left card says now.
type hint struct {
	title string
	text  string
	keys  []keyHint
}

type keyHint struct {
	a    action
	text string
}

func (a *App) hint() hint {
	m := a.m
	var h hint
	switch m.Phase {
	case machine.Idle:
		switch {
		case m.Credit >= machine.Price:
			h = hint{"Ready", "A game costs 0.30 DM. While there is money in it, the machine goes on by itself.", []keyHint{{actStart, "start"}}}
		case a.broke():
			h = hint{"Broke", "That's how it went in the pub, too. Here the money is only play money: press Enter to fetch some more.", nil}
		default:
			h = hint{"Put in a coin", "Click one of your coins, or press its key. You want three suns: they bring special games, and those pay 3 DM each.", []keyHint{{actCoin1, "insert 1 DM"}, {actCoin5, "insert 5 DM"}}}
		}
	case machine.SpinLeft, machine.SpinLeft2:
		h = hint{"The discs turn", "The left one stops first, then the right one, then the middle.", nil}
		if m.Played > 0 {
			h = a.special()
		}
	case machine.Again:
		h = hint{"Again?", "You can turn the left disc once more: press while Start is lit. Keep it if it shows a sun.", []keyHint{{actStart, "turn it again"}}}
		if m.AutoStart {
			h.text = "The Start automatic is on: it turns the left disc again unless it shows a sun. Press Start on the middle disc to end it."
			h.keys = nil
		}
	case machine.SpinRight:
		h = hint{"The right disc", "You can stop it early. Where it stops is luck, not timing.", []keyHint{{actStop, "stop it"}}}
		if m.Wheels[machine.Right].Stopping {
			h.keys = nil
		}
	case machine.SpinMiddle:
		h = hint{"The middle disc", "It decides. Its sun stands for any amount.", []keyHint{{actHalf, "stop it"}}}
		if m.Played > 0 {
			h.text = "A striped field, or three equal amounts, and you win 3 DM."
		}
		if m.Wheels[machine.Middle].Stopping {
			h.keys = nil
		}
	case machine.Judged, machine.Draw:
		h = hint{"A draw", "The lights run and choose what you get.", nil}
		if m.Phase == machine.Judged {
			h.title, h.text = "And...", ""
		}
	case machine.Risk, machine.Flip:
		act := actRiskLeft
		if m.Side == machine.RightSide {
			act = actRiskRight
		}
		h = hint{"Take it or risk it?", "You have " + prize(m.Prize()) + ". Press while " + prize(m.Next()) + " is lit, and you get it. Press while 00 is lit, and all is lost.",
			[]keyHint{{act, "risk it"}, {actStop, "take it"}}}
		if m.CanHalve() {
			aside, stay := m.Halves()
			h.keys = append(h.keys, keyHint{actHalf, fmt.Sprintf("keep %d, risk %d", aside, stay)})
		}
		if m.Phase == machine.Flip {
			h.keys = nil
		}
	case machine.Pay:
		h = hint{"Counting", "The machine adds up what you won.", nil}
		if m.OwedDM+m.OwedSG == 0 && m.Result.Kind == machine.Nothing {
			h = hint{"No luck", "Nothing matched.", nil}
		}
	case machine.Rest:
		h = hint{"Next game soon", "A game lasts at least 15 seconds. That was the law.", nil}
		if m.Quick {
			h.text = ""
		}
		if m.Credit < machine.Price {
			h = hint{"The money is used up", "Put in a coin to go on.", []keyHint{{actCoin1, "insert 1 DM"}}}
		}
	}
	return h
}

func (a *App) special() hint {
	s := "s"
	if a.m.Games == 1 {
		s = ""
	}
	return hint{fmt.Sprintf("%d special game%s", a.m.Games, s), "A striped field in the middle, or three equal amounts, and you win 3 DM.", nil}
}

func (a *App) drawNow(dst *ebiten.Image, h hint) {
	l, u := a.l, a.l.u
	a.card(dst, l.now)
	x, w := l.now.x+20*u, l.now.w-40*u
	size := 21.0
	for textWidth(h.title, size*u, fat) > w {
		size--
	}
	y := l.now.y + 46*u
	drawText(dst, h.title, x, y, size*u, fat, left, hex(0xf2c14a))
	y += 28 * u
	for _, line := range wrap(h.text, 15*u, body, w) {
		drawText(dst, line, x, y, 15*u, body, left, cream)
		y += 21 * u
	}
	p := pen{dst, 0, 0, 1}
	if a.m.Phase == machine.Risk {
		y += 2 * u
		a.bar = box{x, y, w, 6 * u} // it moves, so it is drawn apart
		y += 20 * u
	} else {
		y += 6 * u
	}
	for _, k := range h.keys {
		s := a.binds.short(k.a)
		kw := max(textWidth(s, 14*u, bold)+18*u, 30*u)
		p.fill(p.round(x, y, kw, 27*u, 5*u), hex(0xe9dcc0))
		p.fill(p.round(x, y+24*u, kw, 5*u, 3*u), hex(0xa8946a))
		drawText(dst, s, x+kw/2, y+18.5*u, 14*u, bold, center, ink)
		drawText(dst, k.text, x+kw+11*u, y+18.5*u, 15*u, bold, left, cream)
		y += 36 * u
	}

	// What the last game gave, and the buttons with their keys.
	by := l.now.y + l.now.h - 118*u
	if a.last != "" || a.aim != "" {
		var lines []string
		if a.last != "" && (a.aim == "" || a.m.Phase != machine.Risk && a.m.Phase != machine.Flip) {
			lines = wrap(a.last, 14.5*u, bold, w)
		}
		if a.aim != "" {
			lines = append(lines, wrap(a.aim, 14.5*u, bold, w)...)
		}
		ly := by - float64(len(lines)-1)*18*u - 16*u
		if ly > y+2*u {
			for i, line := range lines {
				drawText(dst, line, x, ly+float64(i)*18*u, 14.5*u, bold, left, hex(0xffb35c))
			}
		}
	}
	p.fill(p.round(x, by, w, 1.2*u, 0), hex(0x5a4320))
	drawText(dst, "The five buttons", x, by+22*u, 12.5*u, bold, left, hex(0xb89a68))
	cell := w / 5
	for i, s := range []string{"Risiko", "Start", "Stop", "Stop", "Risiko"} {
		cx := x + cell*(float64(i)+0.5)
		c := hex(0xb0221f)
		if i == 0 || i == 4 {
			c = hex(0xd9b010)
		}
		if a.v.lamps.Button[i] > 0.5 {
			c = mix(c, hex(0xffffff), 0.35)
		}
		p.fill(p.circle(cx, by+48*u, 13*u), c)
		key := a.binds.short(actRiskLeft + action(i))
		t := cream
		if i == 0 || i == 4 {
			t = ink
		}
		if key == "Space" {
			p.band(t, 1.8*u, pt{cx - 6*u, by + 47*u}, pt{cx - 6*u, by + 51*u}, pt{cx + 6*u, by + 51*u}, pt{cx + 6*u, by + 47*u})
		} else {
			ks := 13.0
			for textWidth(key, ks*u, bold) > 23*u && ks > 6 {
				ks--
			}
			drawText(dst, key, cx, by+(48+ks*0.36)*u, ks*u, bold, center, t)
		}
		drawText(dst, s, cx, by+78*u, 11.5*u, body, center, hex(0xcdbb9c))
	}
	tail := "Start or Risiko on the middle disc: automatic."
	if a.m.AutoStart || a.m.AutoRisk[0] || a.m.AutoRisk[1] {
		tail = "Automatic on:"
		for i, on := range []bool{a.m.AutoRisk[0], a.m.AutoStart, a.m.AutoRisk[1]} {
			if on {
				tail += []string{" Risiko left", " Start", " Risiko right"}[i] + ","
			}
		}
		tail = strings.TrimSuffix(tail, ",")
	}
	ts := 11.0
	for textWidth(tail, ts*u, body) > w {
		ts -= 0.5
	}
	drawText(dst, tail, x, by+101*u, ts*u, body, left, hex(0x9c8a70))
}

func (a *App) drawPurse(dst *ebiten.Image) {
	l, u := a.l, a.l.u
	a.card(dst, l.purse)
	x, w := l.purse.x+20*u, l.purse.w-40*u
	drawText(dst, "Your purse", x, l.purse.y+46*u, 21*u, fat, left, hex(0xf2c14a))
	shown := int(math.Round(a.shown/10)) * 10
	drawText(dst, money(shown), x, l.purse.y+88*u, 32*u, bold, left, cream)
	drawText(dst, "Play money. Click a coin to insert it.", x, l.purse.y+110*u, 12.5*u, body, left, hex(0xb8a88c))
	if a.broke() {
		a.button(dst, l.fetch, "Fetch 20 DM more", a.hover == "fetch", true, 15)
	} else {
		s := "Pay out " + money(a.m.Credit)
		if a.m.Credit == 0 {
			s = "Nothing to pay out"
		} else if k := a.binds.short(actPayout); k != "—" {
			s += "  (" + k + ")"
		}
		a.button(dst, l.payout, s, a.hover == "payout", a.m.Credit > 0 && a.canPay(), 14)
	}
	rows := [][2]string{}
	net := a.net()
	s := "even"
	if net > 0 {
		s = "+" + money(net)
	} else if net < 0 {
		s = "−" + money(-net)
	}
	rows = append(rows, [2]string{"Since you came in", s},
		[2]string{"Games", fmt.Sprint(a.m.Stats.Games)},
		[2]string{"Series won", fmt.Sprint(a.m.Stats.Series)},
		[2]string{"Most special games", fmt.Sprint(a.m.Stats.BestSeries)})
	for i, r := range rows {
		y := l.stats + float64(i)*24*u
		drawText(dst, r[0], x, y, 14*u, body, left, hex(0xcdbb9c))
		c := cream
		if i == 0 && net > 0 {
			c = hex(0x9fd07a)
		} else if i == 0 && net < 0 {
			c = hex(0xff8d6a)
		}
		drawText(dst, r[1], x+w, y, 14*u, bold, right, c)
	}
}

// drawCoins puts the coins on the purse; they bob when one is wanted.
func (a *App) drawCoins(dst *ebiten.Image) {
	l, u := a.l, a.l.u
	want := a.m.Phase == machine.Idle && a.m.Credit < machine.Price && len(a.fly) == 0
	for i, v := range coinValues {
		c := l.coin[i]
		cx, cy := c.x+c.w/2, c.y+34*u
		if a.st.Purse < v {
			drawText(dst, "–", cx, cy+6*u, 18*u, bold, center, hex(0x5a4c3c))
		} else {
			lift := 0.0
			if a.hover == "coin" {
				if mx, my := a.mouse(); c.has(mx, my) {
					lift = 3
				}
			} else if want {
				lift = 2.5 * max(0, math.Sin(float64(a.ticks)*0.08-float64(i)*0.7))
			}
			a.putCoin(dst, v, cx, cy-lift*u, 0.93)
		}
		drawText(dst, a.binds.short(actCoin10+action(i)), cx, c.y+80*u, 12.5*u, bold, center, hex(0xb8a88c))
	}
}

func (a *App) putCoin(dst *ebiten.Image, v int, x, y, scale float64) {
	img := a.coinArt[v]
	o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	o.GeoM.Translate(-34*a.l.u, -34*a.l.u)
	o.GeoM.Scale(scale, scale)
	o.GeoM.Translate(x, y)
	dst.DrawImage(img, o)
}

// net is what the player has won or lost since the start.
func (a *App) net() int {
	have := a.st.Purse + a.m.Credit + a.m.Tray + a.m.OwedDM
	for _, f := range a.fly {
		have += f.v
	}
	return have - a.m.Due - store.Pocket*(1+a.st.Fetched)
}

func (a *App) mouse() (float64, float64) { return ebiten.CursorPositionF() }

func (a *App) drawFlights(dst *ebiten.Image) {
	for _, f := range a.fly {
		t := float64(f.t) / flightTicks
		t = t * t * (3 - 2*t)
		tx, ty := a.l.mx+(slotX-mx0)*a.l.k, a.l.my+(slotY-my0)*a.l.k
		x := f.x + (tx-f.x)*t
		y := f.y + (ty-f.y)*t - math.Sin(t*math.Pi)*a.l.h*0.10
		s := a.l.u*0.93*(1-t) + a.l.k*0.75*t
		a.putCoin(dst, f.v, x, y, s/a.l.u)
	}
}

func (a *App) drawNote(dst *ebiten.Image) {
	if a.noteT <= 0 {
		return
	}
	u := a.l.u
	al := min(1, float64(a.noteT)/20)
	lines := wrap(a.note, 16*u, bold, 460*u)
	w := 0.0
	for _, s := range lines {
		w = max(w, textWidth(s, 16*u, bold))
	}
	w += 40 * u
	h := float64(len(lines))*22*u + 20*u
	x, y := (a.l.w-w)/2, a.l.h*0.66
	p := pen{dst, 0, 0, 1}
	p.fill(p.round(x, y, w, h, 8*u), fade(hex(0xf0e2c0), al))
	for i, s := range lines {
		drawText(dst, s, a.l.w/2, y+(27+22*float64(i))*u, 16*u, bold, center, fade(ink, al))
	}
}
