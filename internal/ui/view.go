package ui

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/vanvonvan/disc83/internal/machine"
)

// gain lights up what is already there: result = there × (1 + source).
var gain = ebiten.Blend{
	BlendFactorSourceRGB: ebiten.BlendFactorDestinationColor, BlendFactorSourceAlpha: ebiten.BlendFactorZero,
	BlendFactorDestinationRGB: ebiten.BlendFactorOne, BlendFactorDestinationAlpha: ebiten.BlendFactorOne,
	BlendOperationRGB: ebiten.BlendOperationAdd, BlendOperationAlpha: ebiten.BlendOperationAdd,
}

// view draws the machine. Everything still is painted once for a size.
type view struct {
	k          float64
	back, over *ebiten.Image
	disc       [3]*ebiten.Image
	litL       [11]*ebiten.Image // the fields as they glow
	litR       [10]*ebiten.Image
	litH       [8]*ebiten.Image
	halo       *ebiten.Image
	ring       *ebiten.Image
	series     [2]*ebiten.Image
	drum, led  *ebiten.Image // the two counters, painted again when they change
	drumAt     float64
	ledAt      int
	windowGlow *ebiten.Image
	windowDark *ebiten.Image
	caps       [machine.NumButtons][2]*ebiten.Image // dark and lit

	lamps machine.Lamps // as they glow now: lamps take a moment
	roll  float64       // the drum of the special games
	press [machine.NumButtons]float64
	flash float64 // the slot's lamp after a coin
}

const discScale = 0.86 // discs are painted bright; this is them without light

func (v *view) resize(k float64) {
	if v.back != nil && math.Abs(k-v.k) < 1e-9 {
		return
	}
	v.free()
	v.k = k
	w, h := int(math.Ceil(mw*k)), int(math.Ceil(mh*k))
	v.back, v.over = ebiten.NewImage(w, h), ebiten.NewImage(w, h)
	paintBack(v.back, k)
	// The rings lie under the outer discs, over the middle one.
	paintOver(v.over, k)
	for d := range v.disc {
		v.disc[d] = paintDisc(d, k)
	}
	n := int((discR+9)*k)*2 + 4
	v.ring = ebiten.NewImage(n, n)
	pen{v.ring, -float64(n) / 2 / k, -float64(n) / 2 / k, k}.ring()
	v.drum, v.led = ebiten.NewImage(int(104*k)+2, int(58*k)+2), ebiten.NewImage(int(144*k)+2, int(58*k)+2)
	v.drumAt, v.ledAt = -1, -1
	v.series = [2]*ebiten.Image{paintSeries(k, 0), paintSeries(k, 1)}
	lit := func(h spotHex, f func(p pen)) *ebiten.Image {
		img := ebiten.NewImage(int(h.w*k)+4, int(h.h*k)+4)
		p := pen{img, h.x - h.w/2 - 2/k, h.y - h.h/2 - 2/k, k}
		inner := p.hexagon(h.x+0.8, h.y+1.6, h.w-11, h.h-11)
		p.fill(inner, hex(0xffd9b8))
		mask := ebiten.NewImage(img.Bounds().Dx(), img.Bounds().Dy())
		q := pen{mask, p.ox, p.oy, k}
		q.soft(10, 1, func(s pen) { s.fill(s.circle(h.x, h.y+2, h.h*0.36), hex(0xfffbe8)) })
		o := &ebiten.DrawImageOptions{Blend: ebiten.BlendSourceAtop}
		img.DrawImage(mask, o)
		mask.Deallocate()
		f(p)
		return img
	}
	for i, h := range leftHex {
		v.litL[i] = lit(h, func(p pen) { p.fieldText(h, machine.Ladders[0][i], i == 0, true) })
	}
	for i, h := range rightHex {
		v.litR[i] = lit(h, func(p pen) { p.fieldText(h, machine.Ladders[1][i], i == 0, true) })
	}
	for i, h := range honeyHex {
		v.litH[i] = lit(h, func(p pen) {
			p.block(fmt.Sprint(machine.Honey[i]), h.x-1, h.y-3, 29, hex(0xff5236), hex(0x6a120a), ink, 0.95)
		})
	}
	v.halo = ebiten.NewImage(128, 128)
	px := make([]byte, 128*128*4)
	for y := range 128 {
		for x := range 128 {
			d := math.Hypot(float64(x)-63.5, float64(y)-63.5) / 63.5
			a := math.Pow(max(1-d, 0), 2.2)
			i := (y*128 + x) * 4
			px[i], px[i+1], px[i+2], px[i+3] = byte(255*a), byte(255*a), byte(255*a), byte(255*a)
		}
	}
	v.halo.WritePixels(px)
	w0 := windows[0]
	v.windowGlow = ebiten.NewImage(int(w0.w*k)+4, int(w0.h*k)+4)
	p := pen{v.windowGlow, w0.x - w0.w/2 - 2/k, w0.y - w0.h/2 - 2/k, k}
	p.fill(p.hexagon(w0.x, w0.y, w0.w-9, w0.h-9), hex(0x30201a))
	core := ebiten.NewImage(v.windowGlow.Bounds().Dx(), v.windowGlow.Bounds().Dy())
	q := pen{core, p.ox, p.oy, k}
	q.soft(16, 0.85, func(s pen) { s.fill(s.circle(w0.x, w0.y+4, 20), hex(0x5a3626)) })
	v.windowGlow.DrawImage(core, &ebiten.DrawImageOptions{Blend: ebiten.BlendSourceAtop})
	core.Deallocate()
	v.windowDark = ebiten.NewImage(v.windowGlow.Bounds().Dx(), v.windowGlow.Bounds().Dy())
	p.dst = v.windowDark
	p.fill(p.hexagon(w0.x, w0.y, w0.w-9, w0.h-9), ink)

	names := [machine.NumButtons]string{"Risiko", "Start", "Stop", "Stop", "Risiko"}
	for i := range v.caps {
		for on := range 2 {
			size := int((buttonR*2+4)*k) + 2
			img := ebiten.NewImage(size, size)
			c := float64(size) / 2 / k
			p := pen{img, -c, -c, k}
			risk := i == 0 || i == 4
			hi, lo, txt := hex(0xc22a26), hex(0x7e0f12), hex(0x2a0506)
			if risk {
				hi, lo, txt = hex(0xe8c51e), hex(0xb08a08), hex(0x211804)
			}
			if on == 1 {
				hi, lo, txt = hex(0xff5a48), hex(0xf01a1c), hex(0x6a0508)
				if risk {
					hi, lo, txt = hex(0xffe27a), hex(0xffa81a), hex(0x4a2a02)
				}
			}
			p.shade(p.circle(0, 0, buttonR), -12, -26, hi, 12, 28, lo)
			if on == 1 {
				p.soft(12, 0.7, func(q pen) { q.fill(q.circle(0, 2, 13), mix(hi, hex(0xffffff), 0.45)) })
			}
			p.stroke(p.circle(0, 0, buttonR-1), 1.4, fade(hex(0xffffff), 0.28))
			var shine vector.Path
			cx, cy := p.at(0, 0)
			shine.Arc(cx, cy, float32((buttonR-4)*k), float32(math.Pi*1.12), float32(math.Pi*1.62), vector.Clockwise)
			p.stroke(&shine, 2, fade(hex(0xffffff), 0.35))
			if risk {
				p.words(names[i], 0, -5, 15.5, bold, txt, 0, 1)
				p.words("1:1", 0, 9, 13.5, bold, txt, 0, 1)
			} else {
				p.words(names[i], 0, 0, 18, bold, txt, 0, 1)
			}
			v.caps[i][on] = img
		}
	}
}

func (v *view) free() {
	all := []*ebiten.Image{v.back, v.over, v.halo, v.windowGlow, v.windowDark, v.ring, v.drum, v.led}
	all = append(all, v.series[:]...)
	all = append(all, v.disc[:]...)
	all = append(all, v.litL[:]...)
	all = append(all, v.litR[:]...)
	all = append(all, v.litH[:]...)
	for _, c := range v.caps {
		all = append(all, c[:]...)
	}
	for _, i := range all {
		if i != nil {
			i.Deallocate()
		}
	}
}

// update lets lamps warm up and cool down, and the drum roll.
func (v *view) update(m *machine.Machine) {
	want := m.Lamps()
	ease := func(now *float64, to float64) {
		r := 0.42
		if to < *now {
			r = 0.24
		}
		if m.Phase == machine.Risk { // what is lit counts now, so it must show
			r = 0.85
		}
		*now += (to - *now) * r
	}
	for s := range want.Ladder {
		for i := range want.Ladder[s] {
			ease(&v.lamps.Ladder[s][i], want.Ladder[s][i])
		}
	}
	for i := range want.Honey {
		ease(&v.lamps.Honey[i], want.Honey[i])
	}
	for i := range want.Window {
		ease(&v.lamps.Window[i], want.Window[i])
	}
	for i := range want.Button {
		ease(&v.lamps.Button[i], want.Button[i])
		v.press[i] *= 0.8
	}
	ease(&v.lamps.Series, want.Series)
	d := float64(m.Games) - v.roll
	if math.Abs(d) > 3 {
		v.roll += d * 0.25
	} else {
		v.roll += math.Copysign(min(math.Abs(d), 0.14), d)
	}
	v.flash *= 0.95
}

// settle puts everything where it will come to rest, for pictures.
func (v *view) settle(m *machine.Machine) {
	v.lamps = m.Lamps()
	v.roll = float64(m.Games)
}

// draw paints the machine with its corner at (x, y).
func (v *view) draw(dst *ebiten.Image, m *machine.Machine, x, y float64) {
	put := func(img *ebiten.Image, ux, uy float64, scale float32, alpha float64, b ebiten.Blend) {
		if alpha <= 0.004 {
			return
		}
		o := &ebiten.DrawImageOptions{Blend: b}
		o.GeoM.Translate(math.Round(x+(ux-mx0)*v.k), math.Round(y+(uy-my0)*v.k))
		o.ColorScale.Scale(scale, scale, scale, 1)
		o.ColorScale.ScaleAlpha(float32(alpha))
		dst.DrawImage(img, o)
	}
	glow := func(ux, uy, w, h float64, c rgb, a float64) {
		if a <= 0.004 {
			return
		}
		o := &ebiten.DrawImageOptions{Blend: ebiten.BlendLighter, Filter: ebiten.FilterLinear}
		o.GeoM.Translate(-64, -64)
		o.GeoM.Scale(w*v.k/64, h*v.k/64)
		o.GeoM.Translate(x+(ux-mx0)*v.k, y+(uy-my0)*v.k)
		o.ColorScale.ScaleWithColor(c)
		o.ColorScale.ScaleAlpha(float32(a))
		dst.DrawImage(v.halo, o)
	}
	put(v.back, mx0, my0, 1, 1, ebiten.BlendSourceOver)
	p := pen{dst, mx0 - x/v.k, my0 - y/v.k, v.k}
	ring := func(d int) {
		off := float64(v.ring.Bounds().Dx()) / 2 / v.k
		put(v.ring, discAt[d].x-off, discAt[d].y-off, 1, 1, ebiten.BlendSourceOver)
	}

	for _, d := range []int{machine.Middle, machine.Left, machine.Right} {
		if d == machine.Left {
			ring(machine.Middle)
		}
		v.drawDisc(dst, d, &m.Wheels[d], x, y)
		if d != machine.Middle {
			ring(d)
		}
	}
	for i, w := range windows {
		l := v.lamps.Window[i]
		ux, uy := w.x-w.w/2-2/v.k, w.y-w.h/2-2/v.k
		put(v.windowDark, ux, uy, 1, (1-l)*0.5, ebiten.BlendSourceOver)
		put(v.windowGlow, ux, uy, 1, l, gain)
	}
	put(v.over, mx0, my0, 1, 1, ebiten.BlendSourceOver)
	for i, w := range windows {
		glow(w.x, w.y, 62, 44, hex(0xff9a50), 0.12*v.lamps.Window[i])
	}

	field := func(img *ebiten.Image, h spotHex, l float64) {
		put(img, h.x-h.w/2-2/v.k, h.y-h.h/2-2/v.k, 1, l, ebiten.BlendSourceOver)
		glow(h.x, h.y, h.w*0.95, h.h*1.15, hex(0xff8a3c), 0.34*l)
	}
	for i, h := range leftHex {
		field(v.litL[i], h, v.lamps.Ladder[0][i])
	}
	for i, h := range rightHex {
		field(v.litR[i], h, v.lamps.Ladder[1][i])
	}
	for i, h := range honeyHex {
		field(v.litH[i], h, v.lamps.Honey[i])
	}

	for i := range v.caps {
		b := buttonAt[i]
		down := 3 * v.press[i]
		off := float64(v.caps[i][0].Bounds().Dx()) / 2 / v.k
		put(v.caps[i][0], b.x-off, b.y-off+down, float32(1-0.12*v.press[i]), 1, ebiten.BlendSourceOver)
		put(v.caps[i][1], b.x-off, b.y-off+down, 1, v.lamps.Button[i], ebiten.BlendSourceOver)
		c := hex(0xff2a18)
		if i == 0 || i == 4 {
			c = hex(0xffa020)
		}
		glow(b.x, b.y, 74, 74, c, 0.42*v.lamps.Button[i])
	}

	put(v.series[0], seriesX, seriesY, 1, 1, ebiten.BlendSourceOver)
	put(v.series[1], seriesX, seriesY, 1, v.lamps.Series, ebiten.BlendSourceOver)
	glow(seriesX+55, seriesY+24, 100, 58, hex(0xff2020), 0.55*v.lamps.Series)
	if v.drumAt != v.roll {
		v.drumAt = v.roll
		v.drum.Clear()
		v.drawDrum(pen{v.drum, 372, 199, v.k})
	}
	put(v.drum, 372, 199, 1, 1, ebiten.BlendSourceOver)
	if v.ledAt != m.Credit {
		v.ledAt = m.Credit
		v.led.Clear()
		drawCredit(pen{v.led, 801, 199, v.k}, m.Credit)
	}
	put(v.led, 801, 199, 1, 1, ebiten.BlendSourceOver)
	glow(873, 228, 90, 44, hex(0xff2010), 0.20)
	glow(1077, 229, 60, 60, hex(0xffb060), 0.8*v.flash)
	if m.Tray > 0 {
		v.drawTray(p, m.Tray)
	}
}

func (v *view) drawDisc(dst *ebiten.Image, d int, w *machine.Wheel, x, y float64) {
	img := v.disc[d]
	c := float64(img.Bounds().Dx()) / 2
	n, spread := 1, 0.0
	if w.Turning {
		speed := machine.Speed
		if w.Stopping {
			speed = min(speed, (w.Target-w.Pos)*0.2)
		}
		if n = int(math.Ceil(speed * 40)); n < 1 {
			n = 1
		}
		spread = speed
	}
	for i := range n {
		o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		o.GeoM.Translate(-c, -c)
		pos := w.Pos
		if n > 1 {
			pos -= spread * float64(i) / float64(n)
		}
		o.GeoM.Rotate(pos * 2 * math.Pi / machine.Stops)
		o.GeoM.Translate(x+(discAt[d].x-mx0)*v.k, y+(discAt[d].y-my0)*v.k)
		o.ColorScale.Scale(discScale, discScale, discScale, 1)
		o.ColorScale.ScaleAlpha(1 / float32(i+1))
		dst.DrawImage(img, o)
	}
}

const seriesX, seriesY = 556.0, 187.0

func paintSeries(k, l float64) *ebiten.Image {
	w, h := 110.0, 48.0
	img := ebiten.NewImage(int(w*k), int(h*k))
	img.Fill(mix(hex(0x6d0c12), hex(0xe01420), l))
	pen{img, 0, 0, k}.words("Serie", w/2, h/2, 29, fat, mix(hex(0x540910), hex(0x5a0308), l), 0, 0.95)
	return img
}

// drawDrum is the counter of special games: printed drums that roll.
func (v *view) drawDrum(p pen) {
	x, y, w, h := 377.0, 204.0, 94.0, 48.0
	p.fill(p.round(x-3, y-3, w+6, h+6, 3), hex(0x3a0508))
	p.stroke(p.round(x-3, y-3, w+6, h+6, 3), 1, hex(0xd9988e))
	x0, y0 := p.at(x, y)
	x1, y1 := p.at(x+w, y+h)
	r := imageRect(x0, y0, x1, y1).Intersect(p.dst.Bounds())
	if r.Empty() {
		return
	}
	q := p
	q.dst = p.dst.SubImage(r).(*ebiten.Image)
	q.fill(q.poly(pt{x, y}, pt{x + w, y}, pt{x + w, y + h}, pt{x, y + h}), hex(0xdcdad2))
	cell := w / 3
	div := 1.0
	for c := range 3 { // ones, tens, hundreds
		val := v.roll / div
		frac := val - math.Floor(val)
		if c > 0 { // a higher drum moves only while the lower ones pass 9
			turn := 1 - 1/div
			frac = max(0, (frac-turn)/(1-turn))
			if div*(1-turn) == 0 {
				frac = 0
			}
		}
		base := int(math.Floor(val + 1e-9))
		cx := x + w - cell*(float64(c)+0.5)
		for d := 0; d <= 1; d++ {
			n := base + d
			s := fmt.Sprint(n % 10)
			if n == 0 && c > 0 {
				s = ""
			}
			q.words(s, cx, y+h/2+(frac-float64(d))*h, 31, bold, hex(0x15130f), 0, 1)
		}
		if c > 0 {
			q.fill(q.poly(pt{cx + cell/2 - 0.5, y}, pt{cx + cell/2 + 0.5, y}, pt{cx + cell/2 + 0.5, y + h}, pt{cx + cell/2 - 0.5, y + h}), hex(0x8a867c))
		}
		div *= 10
	}
	for i := range 9 {
		a := 0.5 * math.Pow(1-float64(i)/9, 1.6)
		dy := float64(i) * 1.7
		c := fade(ink, a)
		q.fill(q.poly(pt{x, y + dy}, pt{x + w, y + dy}, pt{x + w, y + dy + 1.7}, pt{x, y + dy + 1.7}), c)
		q.fill(q.poly(pt{x, y + h - dy - 1.7}, pt{x + w, y + h - dy - 1.7}, pt{x + w, y + h - dy}, pt{x, y + h - dy}), c)
	}
}

var segments = [10]byte{0x3f, 0x06, 0x5b, 0x4f, 0x66, 0x6d, 0x7d, 0x07, 0x7f, 0x6f}

func (p pen) digit(n int, x, y, w, h float64) {
	t := w * 0.17
	lean := func(px, py float64) pt { return pt{px + (y+h-py)*0.07, py} }
	bar := func(on bool, x0, y0, x1, y1 float64) {
		c := hex(0x3a0806)
		if on {
			c = hex(0xff3524)
		}
		s := t / 2
		if y0 == y1 {
			p.fill(p.poly(lean(x0+s*0.3, y0), lean(x0+s*1.2, y0-s), lean(x1-s*1.2, y0-s), lean(x1-s*0.3, y0), lean(x1-s*1.2, y0+s), lean(x0+s*1.2, y0+s)), c)
			return
		}
		p.fill(p.poly(lean(x0, y0+s*0.3), lean(x0+s, y0+s*1.2), lean(x0+s, y1-s*1.2), lean(x0, y1-s*0.3), lean(x0-s, y1-s*1.2), lean(x0-s, y0+s*1.2)), c)
	}
	var b byte
	if n >= 0 {
		b = segments[n]
	}
	m := y + h/2
	bar(b&1 != 0, x, y, x+w, y)
	bar(b&2 != 0, x+w, y, x+w, m)
	bar(b&4 != 0, x+w, m, x+w, y+h)
	bar(b&8 != 0, x, y+h, x+w, y+h)
	bar(b&16 != 0, x, m, x, y+h)
	bar(b&32 != 0, x, y, x, m)
	bar(b&64 != 0, x, m, x+w, m)
}

func drawCredit(p pen, c int) {
	x, y, w, h := 806.0, 204.0, 134.0, 48.0
	p.fill(p.poly(pt{x, y}, pt{x + w, y}, pt{x + w, y + h}, pt{x, y + h}), hex(0x1e0304))
	p.stroke(p.poly(pt{x, y}, pt{x + w, y}, pt{x + w, y + h}, pt{x, y + h}), 1, hex(0x5c1014))
	for i, n := range []int{c / 10000 % 10, c / 1000 % 10, c / 100 % 10} {
		p.digit(n, x+11+float64(i)*24, y+10, 13, 28)
	}
	p.fill(p.circle(x+79.5, y+38.5, 1.9), hex(0xff3524))
	for i, n := range []int{c / 10 % 10, c % 10} {
		p.digit(n, x+89+float64(i)*19, y+10, 10, 19)
	}
}

type coinLook struct {
	r            float64
	face, rim, i rgb
	s            string
}

var coins = map[int]coinLook{
	10:  {21, hex(0xd8ae48), hex(0x8a6518), hex(0x4b3508), "10"},
	100: {24, hex(0xd3d6db), hex(0x7d8289), hex(0x33383f), "1"},
	200: {27, hex(0xd3d6db), hex(0x7d8289), hex(0x33383f), "2"},
	500: {29, hex(0xe2e4e8), hex(0x868b92), hex(0x2a2e35), "5"},
}

func (p pen) coin(v int, x, y, scale float64) {
	c := coins[v]
	r := c.r * scale
	p.fill(p.circle(x+r*0.06, y+r*0.12, r*1.02), fade(ink, 0.5))
	p.shade(p.circle(x, y, r), x-r*0.7, y-r*0.7, mix(c.face, hex(0xffffff), 0.35), x+r*0.7, y+r*0.7, c.rim)
	p.stroke(p.circle(x, y, r*0.84), r*0.045, fade(c.rim, 0.9))
	p.words(c.s, x, y-r*0.10, r*0.95, fat, c.i, 0, 0.95)
	unit := "Mark"
	if v == 10 {
		unit = "Pfennig"
	}
	p.words(unit, x, y+r*0.50, r*0.27, bold, c.i, 0, 1)
}

func (v *view) drawTray(p pen, n int) {
	for i := range min(n/100+1, 16) {
		k := []int{100, 200, 100, 500, 10}[i%5]
		x := 470 + math.Mod(float64(i)*173.3, 540)
		y := 1313 + math.Mod(float64(i)*7.7, 6)
		c := coins[k]
		// Lying flat: seen from the front they are thin.
		px, py := p.at(x, y)
		w, h := float32(c.r*2*v.k), float32(6*v.k)
		vector.FillRect(p.dst, px-w/2, py-h/2, w, h, c.rim, true)
		vector.FillRect(p.dst, px-w/2, py-h/2, w, h*0.5, c.face, true)
	}
}

// buttonUnder finds the button at a point in the machine's units.
func buttonUnder(ux, uy float64) (machine.Button, bool) {
	for i, b := range buttonAt {
		if math.Hypot(ux-b.x, uy-b.y) <= buttonR+8 {
			return machine.Button(i), true
		}
	}
	return 0, false
}
