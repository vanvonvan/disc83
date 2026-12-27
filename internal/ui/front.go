package ui

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/vanvonvan/disc83/internal/machine"
)

// The machine's place in its own units.
const (
	mx0, my0 = 295.0, 112.0
	mw, mh   = 902.0, 1272.0
	midX     = 746.0
)

type spotHex struct{ x, y, w, h float64 }

var (
	leftHex, rightHex = func() (l [11]spotHex, r [10]spotHex) {
		for i := range l {
			l[i] = spotHex{424, 966 - 59*float64(i), 88, 50}
		}
		for i := range r {
			r[i] = spotHex{1068, 966 - 65*float64(i), 88, 52}
		}
		return
	}()
	honeyHex = [8]spotHex{{746, 818, 77, 54}, {815, 848, 77, 54}, {884, 878, 77, 54}, {815, 908, 77, 54}, {746, 938, 77, 54}, {677, 908, 77, 54}, {608, 878, 77, 54}, {677, 848, 77, 54}}
	windows  = [5]spotHex{{599, 414, 91, 58}, {599, 551, 91, 58}, {746, 480, 91, 58}, {893, 414, 91, 58}, {893, 551, 91, 58}}
	discAt   = [3]pt{{599, 498}, {746, 560}, {893, 498}}
	buttonAt = [machine.NumButtons]pt{{421, 1055}, {595, 1055}, {740, 1055}, {886, 1055}, {1071, 1055}}
)

const (
	discR   = 110.0
	buttonR = 28.0
)

var (
	red     = hex(0x9c1016)
	redDeep = hex(0x7c0a10)
	gold    = hex(0xd9b85f)
	orange  = hex(0xd8431c)
	yellow  = hex(0xf0b80f)
	tan     = hex(0xc4a982)
	cream   = hex(0xf6ead2)
	ink     = hex(0x120b09)
)

// amount writes pfennigs as the machine does: 30, 1.20.
func amount(pf int) (big, small string) {
	if pf < 100 {
		return fmt.Sprint(pf), ""
	}
	return fmt.Sprintf("%d.", pf/100), fmt.Sprintf("%02d", pf%100)
}

// sunRays are the points of the Merkur sun, out and in by turns, traced from a
// photograph of the machine. Its middle is at (715, 710), its rays reach 665.
var sunRays = []pt{{568, 75}, {703, 335}, {888, 52}, {875, 345}, {1068, 190}, {968, 458}, {1288, 348}, {1068, 588},
	{1378, 636}, {1082, 795}, {1318, 932}, {1052, 905}, {1135, 1222}, {893, 1015}, {890, 1365}, {725, 1105},
	{635, 1348}, {587, 1100}, {385, 1300}, {468, 985}, {165, 1092}, {372, 868}, {70, 878}, {305, 752},
	{50, 632}, {362, 600}, {170, 365}, {405, 450}, {322, 152}, {562, 385}}

// sun draws the Merkur sun, whose rays reach r.
func (p pen) sun(x, y, r float64, face bool, rot float64) {
	s, c := math.Sincos(rot)
	k := r / 665
	m := func(q pt) pt {
		dx, dy := (q.x-715)*k, (q.y-710)*k
		return pt{x + dx*c - dy*s, y + dx*s + dy*c}
	}
	var ray []pt
	for _, q := range sunRays {
		ray = append(ray, m(q))
	}
	path := p.poly(ray...)
	p.fill(path, hex(0xf4b412))
	p.stroke(path, r*0.016, hex(0xb5700c))
	p.fill(p.circle(x, y, 348*k), hex(0xa8700f))
	p.fill(p.circle(x, y, 338*k), hex(0xf4f3ee))
	if !face {
		return
	}
	at := func(q pt) (float32, float32) { t := m(q); return p.at(t.x, t.y) }
	cubic := func(path *vector.Path, b, c, d pt) {
		x1, y1 := at(b)
		x2, y2 := at(c)
		x3, y3 := at(d)
		path.CubicTo(x1, y1, x2, y2, x3, y3)
	}
	curve := func(w float64, a pt, rest ...pt) {
		var path vector.Path
		path.MoveTo(at(a))
		for i := 0; i+2 < len(rest); i += 3 {
			cubic(&path, rest[i], rest[i+1], rest[i+2])
		}
		p.stroke(&path, w*k, ink)
	}
	// the open mouth, with a little fold at each end
	var mouth vector.Path
	mouth.MoveTo(at(pt{485, 782}))
	cubic(&mouth, pt{560, 1005}, pt{850, 1005}, pt{920, 812})
	cubic(&mouth, pt{780, 830}, pt{620, 818}, pt{485, 782})
	p.fill(&mouth, hex(0xfffdf4))
	curve(14, pt{485, 782}, pt{560, 1005}, pt{850, 1005}, pt{920, 812})
	curve(14, pt{448, 768}, pt{600, 815}, pt{780, 832}, pt{938, 808})
	curve(12, pt{440, 786}, pt{456, 780}, pt{470, 766}, pt{480, 748})
	curve(12, pt{922, 778}, pt{926, 795}, pt{934, 812}, pt{946, 826})
	// the nose
	curve(16, pt{712, 545}, pt{570, 590}, pt{575, 712}, pt{672, 694}, pt{698, 692}, pt{712, 704}, pt{712, 725})
	// the eyes
	curve(16, pt{440, 582}, pt{462, 492}, pt{574, 488}, pt{566, 636})
	curve(16, pt{828, 635}, pt{850, 538}, pt{970, 530}, pt{956, 695})
	for _, e := range []pt{{488, 632}, {878, 678}} {
		var eye []pt
		for i := range 20 {
			es, ec := math.Sincos(float64(i) * math.Pi / 10)
			eye = append(eye, m(pt{e.x + 27*ec - 9*es, e.y + 53*es}))
		}
		p.fill(p.poly(eye...), ink)
	}
}

// bend is a corner of a drawn letter: where it is, and how far it is rounded.
type bend struct{ x, y, r float64 }

// The DISC sign, traced from a photograph of the machine 1745 units wide.
var (
	signD = []bend{{235, 325, 8}, {652, 176, 100}, {828, 710, 10}, {668, 747, 10}}
	holeD = []bend{{492, 330, 8}, {700, 648, 16}, {742, 626, 24}, {572, 314, 50}} // the other way round
	signI = []bend{{722, 168, 6}, {898, 155, 6}, {908, 700, 6}, {838, 706, 6}}
	signS = []bend{{1258, 194, 8}, {1215, 274, 6}, {1050, 268, 55}, {1096, 696, 100}, {926, 701, 6}, {926, 608, 6},
		{1006, 606, 42}, {908, 318, 60}, {920, 146, 100}}
	signC = []bend{{1240, 182, 90}, {1658, 325, 55}, {1488, 472, 8}, {1350, 430, 8}, {1418, 340, 26}, {1345, 330, 48},
		{1186, 630, 20}, {1222, 644, 12}, {1268, 565, 8}, {1362, 598, 10}, {1246, 746, 14}, {1078, 708, 80}}
	// the ground that shows inside the S
	gapsS = [][]bend{{{1060, 280, 30}, {1215, 280, 0}, {1100, 600, 0}}, {{920, 340, 0}, {1000, 600, 30}, {920, 604, 0}}}
)

// arch is the DISC sign, w wide: a piece of a ring full of tall letters.
func (p pen) arch(x, y, w float64, big bool, rot float64) {
	s, c := math.Sincos(rot)
	k := w / 1745
	m := func(px, py float64) (float32, float32) {
		dx, dy := (px-948)*k, (py-414)*k
		return p.at(x+dx*c-dy*s, y+dx*s+dy*c)
	}
	trace := func(path *vector.Path, bs []bend) {
		for i, b := range bs {
			from, to := bs[(i+len(bs)-1)%len(bs)], bs[(i+1)%len(bs)]
			toward := func(q bend) (float32, float32) {
				d := math.Hypot(q.x-b.x, q.y-b.y)
				f := min(b.r/d, 0.5)
				return m(b.x+(q.x-b.x)*f, b.y+(q.y-b.y)*f)
			}
			if x, y := toward(from); i == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
			cx, cy := m(b.x, b.y)
			ex, ey := toward(to)
			path.QuadTo(cx, cy, ex, ey)
		}
		path.Close()
	}

	var sign vector.Path
	sign.MoveTo(m(75, 338))
	for _, q := range [][4]float64{{948, -182, 1821, 338}, {1473, 505, 1276, 822}, {948, 718, 620, 822}, {423, 505, 75, 338}} {
		cx, cy := m(q[0], q[1])
		ex, ey := m(q[2], q[3])
		sign.QuadTo(cx, cy, ex, ey)
	}
	sign.Close()

	var solid, letters vector.Path
	for _, l := range [][]bend{signD, signI, signS, signC} {
		trace(&solid, l)
		trace(&letters, l)
	}
	trace(&letters, holeD)

	if !big {
		p.fill(&sign, hex(0xe08a35))
		p.stroke(&sign, w*0.016, hex(0x4a1206))
		p.fill(&letters, hex(0x7a1d0c))
		p.stroke(&letters, 14*k, hex(0xe08a35)) // keeps them apart
		return
	}
	line := hex(0x3a0c05)
	p.stroke(&sign, w*0.026, hex(0x5c0a08))
	p.fill(&sign, yellow)
	p.stroke(&sign, w*0.008, hex(0x4a1206))
	p.stroke(&solid, 84*k, hex(0x8a5a0a))
	p.stroke(&solid, 68*k, yellow)
	for _, g := range gapsS {
		var gap vector.Path
		trace(&gap, g)
		p.fill(&gap, yellow)
	}
	p.stroke(&letters, 56*k, hex(0xffd675))
	p.stroke(&letters, 28*k, line)
	p.fill(&letters, orange)
	p.stroke(&letters, 13*k, line) // where two letters touch
}

// frameHex draws the raised rim of a field and its ground.
func (p pen) frameHex(h spotHex, ground rgb) {
	p.fill(p.hexagon(h.x+1.5, h.y+3, h.w+3, h.h+4), fade(ink, 0.55))
	p.shade(p.hexagon(h.x, h.y, h.w, h.h), h.x, h.y-h.h/2, hex(0xe0c8a0), h.x, h.y+h.h/2, hex(0xa58a62))
	p.fill(p.hexagon(h.x, h.y, h.w-7, h.h-7), ink)
	p.fill(p.hexagon(h.x+0.8, h.y+1.6, h.w-11, h.h-11), ground)
}

func (p pen) band(c rgb, w float64, pts ...pt) {
	var path vector.Path
	for i, q := range pts {
		x, y := p.at(q.x, q.y)
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	p.stroke(&path, w, c)
}

// fieldText writes a prize into its hexagon. lit picks the glowing colours.
func (p pen) fieldText(h spotHex, pr machine.Prize, zero, lit bool) {
	size := h.h * 0.56
	yc, rc, ye := hex(0xe3ab10), hex(0xd23a1e), hex(0x59380a)
	if lit {
		yc, rc, ye = hex(0xffb52a), hex(0xff5236), hex(0xa85a10)
	}
	switch {
	case zero:
		p.outlined("00", h.x, h.y-h.h*0.04, size, fat, yc, ye, size*0.055, 0, 0.92)
		p.words("Sonderspiele / DM", h.x, h.y+h.h*0.29, h.h*0.115, bold, ink, 0, 1)
	case pr.Games > 0:
		p.block(fmt.Sprint(pr.Games), h.x-1, h.y-h.h*0.07, size*1.08, rc, hex(0x4a0d08), ink, 0.95)
		p.words("Sonderspiele", h.x, h.y+h.h*0.31, h.h*0.115, bold, ink, 0, 1)
	default:
		big, small := amount(pr.Money)
		if small == "" {
			p.outlined(big, h.x-h.h*0.08, h.y, size, fat, yc, ye, size*0.055, 0, 0.92)
			p.words("Pf", h.x+h.h*0.48, h.y+h.h*0.06, h.h*0.2, bold, ink, 0, 1)
			return
		}
		p.outlined(big, h.x-h.h*0.27, h.y, size*1.12, fat, yc, ye, size*0.055, 0, 0.88)
		p.outlined(small, h.x+h.h*0.20, h.y-h.h*0.09, size*0.66, fat, yc, ye, size*0.055, 0, 0.92)
		p.words("DM", h.x+h.h*0.26, h.y+h.h*0.24, h.h*0.2, bold, ink, 0, 1)
	}
}

func (p pen) miniSun(x, y, r float64) { p.sun(x, y, r, false, 0) }

// rules is what stands on the glass: the game in the machine's language.
var rules = [3]string{
	`Spiel- und Gewinnplan
Einsatz 0,30 DM für ein Spiel.
Die linke Scheibe kann einmal nachgestartet, die mittlere und die rechte Scheibe können vorzeitig, aber nicht gezielt angehalten werden.
Drei gleiche Beträge gewinnen diesen Betrag, ebenso zwei gleiche mit der Sonne auf der mittleren Scheibe. Doppelchancen ergeben den höheren Betrag. Die Sonne in der Mitte allein zählt als 0,30 DM.
Bei 0,30 DM und 0,40 DM folgt eine Ausspielung auf der gelben Leiter.
Drei Sonnen ergeben eine Ausspielung von Sonderspielen: ohne DISC-Zeichen rechts, mit einem links, mit zweien im Ring.`,
	`Sonderspiele
Jeder Betrag und jedes gestreifte Feld in der Mitte gewinnt 3,- DM. Wird kein Gewinn erzielt, bleibt der Zähler auf 1 stehen, bis 3,- DM gewonnen sind.
Bei 13 oder 17 genügt eine Sonne in der Mitte.`,
	`Risiko
Leuchten ein Gewinn und das Feld 00 im Wechsel, gewinnt die Risiko-Taste das Feld, das gerade leuchtet (1:1).
Teil-Gewinn-Übernahme
Ab 5 Sonderspielen übernimmt die mittlere Stop-Taste einmal je Spiel die Hälfte.
Hinweise
Mindestspieldauer 15 Sekunden. Gespielt wird nur um Spielgeld.`,
}

func (p pen) small(s string, x, y, w, size float64) {
	lines := []string{}
	for i, para := range splitLines(s) {
		f := body
		if len(para) < 24 && para[len(para)-1] != '.' || i == 0 {
			f = bold
			if i > 0 {
				lines = append(lines, "")
			}
		}
		_ = f
		for _, l := range wrap(para, size*4, body, w*4) {
			lines = append(lines, l)
		}
	}
	for i, l := range lines {
		px, py := p.at(x, y+float64(i)*size*1.24)
		f := body
		if len(l) < 24 && l != "" && l[len(l)-1] != '.' && (i == 0 || lines[i-1] == "") {
			f = bold
		}
		drawText(p.dst, l, float64(px), float64(py), size*p.k, f, left, hex(0xe2a9a0))
	}
}

func splitLines(s string) (out []string) {
	at := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == '\n' {
			if i > at {
				out = append(out, s[at:i])
			}
			at = i + 1
		}
	}
	return
}

// paintBack paints everything behind the discs.
func paintBack(img *ebiten.Image, k float64) {
	p := pen{img, mx0, my0, k}
	// The foot with the tray.
	foot := []pt{{318, 1140}, {1174, 1140}, {1180, 1376}, {1146, 1376}, {1140, 1330}, {352, 1330}, {346, 1376}, {312, 1376}}
	p.shade(p.poly(foot...), 0, 1140, hex(0x35211c), 0, 1370, hex(0x1b0f0d))
	p.shade(p.poly(pt{352, 1262}, pt{1140, 1262}, pt{1140, 1322}, pt{352, 1322}), 0, 1262, hex(0x080404), 0, 1322, hex(0x3a1c10))
	for _, x := range []float64{316, 1144} {
		p.metal(p.poly(pt{x, 1148}, pt{x + 32, 1148}, pt{x + 32, 1300}, pt{x + 28, 1372}, pt{x - 1, 1372}, pt{x, 1300}), x, 0, hex(0x8a6c33), x+32, 0, hex(0x4c3614), true)
	}
	p.metal(p.poly(pt{346, 1316}, pt{1146, 1316}, pt{1146, 1342}, pt{346, 1342}), 0, 1316, hex(0xe0c274), 0, 1342, hex(0x9a7a34), false)
	p.fill(p.poly(pt{346, 1342}, pt{1146, 1342}, pt{1146, 1346}, pt{346, 1346}), hex(0x2a1b0a))
	// On the foot: the maker's sign, a warning, the lock.
	p.sun(404, 1196, 34, true, 0)
	p.stroke(p.round(369, 1216, 70, 24, 2), 1.4, hex(0xc9a35a))
	p.fill(p.round(370, 1217, 68, 22, 2), hex(0x24130f))
	p.words("MERKUR", 404, 1224, 11, fat, hex(0xd9b56a), 0, 0.98)
	p.words("Münzspiel", 404, 1234, 7.5, fat, hex(0xd9b56a), 0, 0.95)
	p.fill(p.round(612, 1160, 268, 54, 4), hex(0x1c0f0d))
	p.stroke(p.round(612, 1160, 268, 54, 4), 1.5, hex(0x452d26))
	p.fill(p.round(626, 1158, 100, 44, 1), hex(0xe9e6dd))
	p.words("Vorsicht", 676, 1169, 9.5, bold, ink, 0, 1)
	p.words("Netzspannung!", 676, 1180, 9.5, bold, ink, 0, 1)
	p.words("Vor dem Öffnen Netzstecker ziehen", 676, 1192, 4.4, body, ink, 0, 1)
	for _, x := range []float64{632, 716} {
		p.fill(p.poly(pt{x + 4, 1164}, pt{x - 2, 1181}, pt{x + 3, 1179}, pt{x, 1196}, pt{x + 7, 1176}, pt{x + 2, 1178}), hex(0xc8251d))
	}
	p.shade(p.circle(1062, 1182, 14), 1050, 1168, hex(0xf2efe8), 1074, 1196, hex(0x6d6a66))
	p.fill(p.circle(1062, 1182, 8), hex(0x4c4a48))
	p.fill(p.round(1060, 1176, 4, 12, 1), ink)

	x0, x1, y0, y1 := 303.0, 1189.0, 120.0, 1152.0
	i0, i1, j0, j1 := 354.0, 1138.0, 172.0, 1104.0
	// The red glass.
	glass := p.poly(pt{i0, j0}, pt{i1, j0}, pt{i1, 1005}, pt{i0, 1005})
	p.shade(glass, 0, j0, hex(0x8c0f16), 0, 1005, hex(0x700a10))
	p.soft(60, 0.42, func(q pen) { q.fill(q.circle(midX, 420, 260), hex(0xa81a20)) })
	p.soft(10, 0.9, func(q pen) {
		q.stroke(q.poly(pt{i0, j0}, pt{i1, j0}, pt{i1, 1005}, pt{i0, 1005}), 7, hex(0x1c0304))
	})
	// The gold frame, mitred.
	p.soft(14, 0.8, func(q pen) { q.fill(q.poly(pt{x0, y1 - 10}, pt{x1, y1 - 10}, pt{x1, y1 + 14}, pt{x0, y1 + 14}), ink) })
	p.metal(p.poly(pt{x0, y0}, pt{x1, y0}, pt{i1, j0}, pt{i0, j0}), 0, y0, hex(0xe8cd86), 0, j0, hex(0xb8954a), false)
	p.metal(p.poly(pt{x0, y0}, pt{i0, j0}, pt{i0, j1}, pt{x0, y1}), x0, 0, hex(0xc9a85a), i0, 0, hex(0xe6ca84), true)
	p.metal(p.poly(pt{x1, y0}, pt{i1, j0}, pt{i1, j1}, pt{x1, y1}), i1, 0, hex(0xd8ba70), x1, 0, hex(0xa98842), true)
	p.metal(p.poly(pt{x0, y1}, pt{i0, j1}, pt{i1, j1}, pt{x1, y1}), 0, j1, hex(0xf0d892), 0, y1, hex(0xc09d50), false)
	for _, m := range [][4]float64{{x0, y0, i0, j0}, {x1, y0, i1, j0}, {x0, y1, i0, j1}, {x1, y1, i1, j1}} {
		p.band(fade(hex(0x5a4316), 0.55), 1.2, pt{m[0], m[1]}, pt{m[2], m[3]})
	}
	p.stroke(p.poly(pt{x0, y0}, pt{x1, y0}, pt{x1, y1}, pt{x0, y1}), 2, hex(0x7a5d23))
	p.band(fade(hex(0xfff3c8), 0.7), 1.2, pt{x0 + 3, y0 + 2}, pt{x1 - 3, y0 + 2})

	// Button panel.
	p.metal(p.poly(pt{i0, 1006}, pt{i1, 1006}, pt{i1, j1}, pt{i0, j1}), 0, 1006, hex(0xd6b566), 0, j1, hex(0xb8964a), false)
	p.band(hex(0xf5e2a8), 1.5, pt{i0, 1007}, pt{i1, 1007})

	// The well the discs turn in.
	for _, d := range []int{machine.Middle, machine.Left, machine.Right} {
		p.fill(p.circle(discAt[d].x, discAt[d].y, discR), hex(0x2c2420))
	}
}

// ring is the printed edge round a disc.
func (p pen) ring() {
	x, y := 0.0, 0.0
	p.stroke(p.circle(x, y, discR+3), 7, redDeep)
	p.stroke(p.circle(x, y, discR+0.5), 1.6, hex(0xf0a79a))
	p.stroke(p.circle(x, y, discR+7), 1.6, hex(0xf0a79a))
}

// paintOver paints what lies on the glass, in front of the discs.
func paintOver(img *ebiten.Image, k float64) {
	p := pen{img, mx0, my0, k}
	for _, d := range []int{machine.Left, machine.Right} {
		p.soft(8, 0.5, func(q pen) { q.stroke(q.circle(discAt[d].x+2, discAt[d].y+4, discR-3), 6, ink) })
	}
	p.arch(744, 400, 216, true, 0)
	p.sun(737, 271, 66, true, 0)
	p.words("MERKUR", 746, 345, 21, fat, cream, 0, 1.0)

	// Hexagonal windows: only their rims; the ground stays open.
	for _, w := range windows {
		rim := p.hexagon(w.x, w.y, w.w-7, w.h-7)
		p.stroke(p.hexagon(w.x+1.5, w.y+3, w.w-7, w.h-7), 9, fade(ink, 0.55))
		p.stroke(rim, 8.5, ink)
		p.stroke(rim, 6.5, hex(0xc9ad80))
		p.stroke(p.hexagon(w.x-0.6, w.y-1, w.w-5, w.h-5), 1.2, hex(0xefdcb6))
		p.stroke(p.hexagon(w.x, w.y, w.w-13.5, w.h-13.5), 1.2, ink)
	}

	// Yellow and red bands behind the ladders.
	lx, rx := leftHex[0].x, rightHex[0].x
	p.band(yellow, 9, pt{lx + 26, leftHex[5].y - 27}, pt{lx + 43, leftHex[5].y - 2}, pt{lx + 43, leftHex[1].y + 2}, pt{lx + 27, leftHex[1].y + 27}, pt{lx - 26, leftHex[1].y + 27})
	p.band(yellow, 9, pt{rx - 26, rightHex[5].y - 28}, pt{rx - 43, rightHex[5].y - 2}, pt{rx - 43, rightHex[1].y + 2}, pt{rx - 27, rightHex[1].y + 28}, pt{rx + 26, rightHex[1].y + 28})
	top := leftHex[10].y
	p.band(orange, 9, pt{lx - 26, leftHex[5].y + 27}, pt{lx - 46, leftHex[5].y - 4}, pt{lx - 46, top}, pt{lx - 28, top - 29}, pt{lx + 34, top - 29}, pt{lx + 58, 317}, pt{lx + 118, 317}, pt{lx + 130, 291}, pt{lx + 180, 291}, pt{lx + 196, 316})
	top = rightHex[9].y
	p.band(orange, 9, pt{rx + 26, rightHex[4].y + 28}, pt{rx + 46, rightHex[4].y - 4}, pt{rx + 46, top}, pt{rx + 28, top - 30}, pt{rx - 34, top - 30}, pt{rx - 58, 320}, pt{rx - 118, 320}, pt{rx - 130, 291}, pt{rx - 180, 291}, pt{rx - 196, 316})

	pale := hex(0xc9ccd4)
	for i, h := range leftHex {
		p.frameHex(h, pale)
		p.fieldText(h, machine.Ladders[0][i], i == 0, false)
	}
	for i, h := range rightHex {
		p.frameHex(h, pale)
		p.fieldText(h, machine.Ladders[1][i], i == 0, false)
	}
	for _, s := range []struct {
		h   []spotHex
		dir float64
		n   int
	}{{leftHex[:], -1, 5}, {rightHex[:], 1, 4}} {
		for i := s.n; i < len(s.h); i++ {
			p.fill(p.round(s.h[i].x+s.dir*41-7, s.h[i].y-3.5, 14, 7, 1), orange)
		}
		for i := 1; i <= 5; i++ {
			p.fill(p.round(s.h[i].x-s.dir*39-7, s.h[i].y-3.5, 14, 7, 1), yellow)
		}
		p.words("AUSSPIELUNG", s.h[1].x-s.dir*2, s.h[1].y+30.5, 7.5, narrow, ink, 0, 1.25)
		p.words("Risiko-Leiter", s.h[0].x, s.h[0].y+32, 7.5, fat, hex(0xe2a9a0), 0, 1)
	}

	// The honeycomb.
	for _, h := range append(honeyHex[:], spotHex{746, 878, 77, 54}) {
		p.fill(p.hexagon(h.x, h.y, h.w+17, h.h+16), orange)
	}
	for i, h := range honeyHex {
		p.frameHex(h, pale)
		n := machine.Honey[i]
		p.block(fmt.Sprint(n), h.x-1, h.y-3, 29, hex(0xd23a1e), hex(0x4a0d08), ink, 0.95)
		p.words([]string{"2%", "4%", "2%", "42%", "4%", "2%", "2%", "42%"}[i], h.x, h.y+16, 6.5, bold, ink, 0, 1)
	}
	sign := func(h spotHex, l, r bool, title string) {
		p.frameHex(h, hex(0x0c0a0a))
		y := h.y
		if title != "" {
			p.words(title, h.x, h.y-15, 6.6, bold, cream, 0, 1)
			y += 3
		}
		p.miniSun(h.x-18, y-7, 8.5)
		p.miniSun(h.x+18, y-7, 8.5)
		p.miniSun(h.x, y+1, 8.5)
		for s, on := range map[float64]bool{-1: l, 1: r} {
			if on {
				p.arch(h.x+s*18, y+12, 15, false, 0)
			} else {
				p.fill(p.round(h.x+s*18-5, y+10.5, 10, 2.6, 1), cream)
			}
		}
	}
	sign(spotHex{746, 878, 77, 54}, true, true, "Ausspielung")
	sign(spotHex{510, 350, 80, 52}, true, false, "")
	sign(spotHex{580, 322, 80, 52}, false, true, "")
	sign(spotHex{912, 322, 80, 52}, false, false, "")
	last := spotHex{982, 350, 80, 52}
	p.frameHex(last, hex(0x0c0a0a))
	p.words("bei 13 oder 17", last.x, last.y-13, 8.4, bold, cream, 0, 0.95)
	p.words("Sonderspielen", last.x, last.y-4, 5.6, bold, cream, 0, 1)
	p.miniSun(last.x, last.y+10, 8.5)
	for _, x := range []float64{-20, 20} {
		p.fill(p.round(last.x+x-5, last.y+6, 10, 2.4, 1), cream)
		p.fill(p.round(last.x+x-5, last.y+13, 10, 2.4, 1), cream)
	}
	p.words("AUSSPIELUNG", 504, 318, 11.5, narrow, ink, 0, 1.25)
	p.words("AUSSPIELUNG", 988, 320, 11.5, narrow, ink, 0, 1.25)

	p.small(rules[0], 484, 638, 152, 7.1)
	p.small(rules[1], 662, 690, 160, 7.1)
	p.small(rules[2], 846, 638, 164, 7.1)

	// Plate.
	p.stroke(p.round(494, 976, 164, 24, 5), 1.4, hex(0xe2a9a0))
	p.shade(p.round(500, 981, 76, 14, 1), 0, 981, hex(0x1d1b1a), 0, 995, hex(0x6b6a66))
	p.words("MERKUR DISC", 616, 988, 9.5, bold, hex(0xe2a9a0), 0, 1)

	// Counter windows and the coin slot.
	p.words("Sonderspiele", 424, 263, 11.5, fat, cream, 0, 0.98)
	p.words("Münzspeicher", 872, 264, 11.5, fat, cream, 0, 0.98)
	coins := []struct {
		s      string
		y      float64
		a, ink rgb
	}{{"10", 195, hex(0xd8b04c), hex(0x4b3508)}, {"1", 222, hex(0xd4d6da), hex(0x2c3038)}, {"2", 249, hex(0xd4d6da), hex(0x2c3038)}, {"5", 276, hex(0xe9eaec), hex(0x15171b)}}
	for _, c := range coins {
		p.fill(p.circle(960, c.y, 13.5), hex(0xf3efe6))
		p.fill(p.circle(960, c.y, 11.6), c.a)
		p.stroke(p.circle(960, c.y, 9.6), 0.8, fade(c.ink, 0.6))
		p.words(c.s, 960, c.y, 12, fat, c.ink, 0, 0.95)
		p.fill(p.poly(pt{982, c.y - 8}, pt{999, c.y}, pt{982, c.y + 8}), hex(0xead9d0))
	}
	p.shade(p.poly(pt{1006, 176}, pt{1137, 176}, pt{1137, 290}, pt{1006, 290}), 1006, 176, hex(0x4a1218), 1137, 290, hex(0x2a080d))
	p.band(fade(hex(0xff9a90), 0.35), 1, pt{1007, 289}, pt{1007, 177}, pt{1136, 177})
	p.shade(p.round(1052, 196, 58, 66, 6), 1052, 196, hex(0x5e1a20), 1110, 262, hex(0x240609))
	p.fill(p.round(1060, 204, 34, 50, 4), hex(0x050304))
	p.stroke(p.round(1060, 204, 34, 50, 4), 1.6, hex(0x7f2b30))
	p.shade(p.round(1096, 202, 7, 54, 3), 1096, 202, hex(0x8c3a3e), 1103, 256, hex(0x30090c))
	p.words("Münzeinwurf", 1072, 302, 8, bold, hex(0xe2a9a0), 0, 1)

	// Captions of the buttons.
	cap := func(i int, s string) { p.words(s, buttonAt[i].x, 1018, 7.6, bold, hex(0x2b1c08), 0, 1) }
	cap(1, "Spiel starten")
	cap(2, "Teil-Gewinn-Übernahme")
	cap(3, "Volle Gewinn-Übernahme")
	p.words("Auszahlung mit Rückgabetaste", buttonAt[2].x, 1094, 5.6, body, hex(0x2b1c08), 0, 1)
	for _, c := range []struct {
		x float64
		s [3]string
	}{{498, [3]string{"Risiko-Automatik", "Ein-/Ausschaltung", "außer bei Risiko"}}, {668, [3]string{"Start-Automatik", "Ein-/Ausschaltung", "beim Lauf"}}, {992, [3]string{"Risiko-Automatik", "Ein-/Ausschaltung", "außer bei Risiko"}}} {
		for i, l := range c.s {
			f := body
			if i == 0 {
				f = bold
			}
			p.words(l, c.x, 1046+float64(i)*8.5, 6.6, f, hex(0x2b1c08), 0, 1)
		}
	}
	for i := range machine.NumButtons {
		b := buttonAt[i]
		p.soft(5, 0.7, func(q pen) { q.fill(q.circle(b.x+2, b.y+4, buttonR+7), ink) })
		p.shade(p.circle(b.x, b.y, buttonR+6), b.x, b.y-32, hex(0x57402a), b.x, b.y+32, hex(0x17100a))
		p.stroke(p.circle(b.x, b.y, buttonR+5.2), 1, fade(hex(0xc7a873), 0.6))
	}
}

// symbol colours of the discs: fill and edge.
var symInk = map[machine.Sym][2]rgb{
	30:  {hex(0x6db3dc), hex(0x1c4f78)},
	40:  {hex(0xb8242c), hex(0x4a0d14)},
	60:  {hex(0xdd6b32), hex(0x6a2408)},
	80:  {hex(0x8e1f3a), hex(0x300812)},
	120: {hex(0x1d2030), hex(0x05060c)},
	160: {hex(0x1f7a42), hex(0x08321a)},
	240: {hex(0xd8a21c), hex(0x5c3f06)},
}

func (p pen) symbol(s machine.Sym, x, y, size, rot float64) {
	switch s {
	case machine.Sun:
		p.sun(x, y, size*1.13, true, rot)
	case machine.Disc:
		p.arch(x, y, size*1.65, false, rot)
	default:
		c := symInk[s]
		big, small := amount(int(s))
		if small == "" {
			p.outlined(big, x, y, size, narrow, c[0], c[1], size*0.045, rot, 1.12)
			return
		}
		sin, cos := math.Sincos(rot)
		at := func(dx, dy float64) (float64, float64) { return x + dx*cos - dy*sin, y + dx*sin + dy*cos }
		bx, by := at(-size*0.30, 0)
		p.outlined(big, bx, by, size, narrow, c[0], c[1], size*0.045, rot, 1.1)
		sx, sy := at(size*0.25, -size*0.13)
		p.outlined(small, sx, sy, size*0.64, narrow, c[0], c[1], size*0.045, rot, 1.12)
	}
}

// paintDisc paints disc d with stop 0 at the top.
func paintDisc(d int, k float64) *ebiten.Image {
	n := int(math.Ceil(discR*k))*2 + 4
	img := ebiten.NewImage(n, n)
	c := float64(n) / 2 / k
	p := pen{img, -c, -c, k}
	p.fill(p.circle(0, 0, discR), hex(0xe4e6e8))
	wedge := func(a0, a1, r0, r1 float64, col rgb) {
		s0, c0 := math.Sincos(a0)
		s1, c1 := math.Sincos(a1)
		p.fill(p.poly(pt{s0 * r0, -c0 * r0}, pt{s0 * r1, -c0 * r1}, pt{s1 * r1, -c1 * r1}, pt{s1 * r0, -c1 * r0}), col)
	}
	const step = 2 * math.Pi / machine.Stops
	for i := range machine.Stops {
		a := float64(i) * step
		wedge(a-step/2, a+step/2, 30, discR*0.965, []rgb{hex(0xf0f1f1), hex(0xdde1e4)}[i%2])
		if d == machine.Middle && machine.Striped(i) {
			for j := -6; j <= 6; j++ {
				b := a + float64(j)*step/14.5
				s, c := math.Sincos(b)
				w := 1.0
				p.band(hex(0x3f4246), w, pt{s * 44, -c * 44}, pt{s * 107, -c * 107})
			}
		}
	}
	p.stroke(p.circle(0, 0, discR-0.8), 1.6, hex(0x9a9ea2))
	for i := range machine.Stops {
		a := float64(i) * step
		s, c := math.Sincos(a)
		if d == machine.Middle {
			p.symbol(machine.Top(d, i), s*80, -c*80, 27, a)
			continue
		}
		p.symbol(machine.Outer[d][i], s*85, -c*85, 23, a)
		p.symbol(machine.Inner[d][i], s*54, -c*54, 20.5, a+math.Pi)
	}
	p.shade(p.circle(0, 0, 27), -20, -20, hex(0xcfae7c), 20, 20, hex(0xb08c58))
	p.stroke(p.circle(0, 0, 27), 1, hex(0x8a6b3e))
	return img
}
