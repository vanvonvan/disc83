// Package sound makes the machine's sounds. Every pitch and length in Notes
// was measured in recordings of two real ones, which agree on every pitch: it plays square waves through a
// small speaker that swallows their lowest part. Nothing recorded is used.
package sound

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"slices"
	"sync"

	"github.com/vanvonvan/disc83/internal/machine"
)

// Rate is the number of frames a second.
const Rate = 48000

const tick = Rate / 60

// Rung is what is heard while a rung is at stake: a pick-up note, then a low
// and a high one in turn. They climb with the money.
type Rung struct{ PickUp, Low, High float64 }

// The notes, in Hz, by rung of the left ladder. 1 to 8 are measured; nobody
// risks 50 special games in a recording, so 9 goes on upwards (a guess).
var (
	Rungs = []Rung{
		1: {84.4, 113, 133.8},
		2: {100.3, 126.4, 150.3},
		3: {133.8, 168.8, 200.7},
		4: {178.7, 225.6, 267.8},
		5: {200.7, 300.4, 357.8},
		6: {267.8, 401.2, 535.8},
		7: {357.8, 507, 601},
		8: {401.2, 601, 715},
		9: {507, 715, 802.5},
	}
	DrawTune = []float64{535.8, 450.7, 357.8, 601, 478, 357.8, 535.8, 450.7, 357.8, 401.2, 338.2, 267.8}
	TakeTune = []float64{535.8, 675.5, 802.5, 1071.5}
	LoseTune = []float64{200.7, 178.7, 150.3}
)

// RungOf gives the notes of a rung. From 10 special games up, the right ladder
// sounds like the next higher rung of the left one: 10 like 12, and 20 like 25.
func RungOf(side machine.Side, level int) Rung {
	if side == machine.RightSide && level >= 6 {
		level++
	}
	return Rungs[min(max(level, 1), len(Rungs)-1)]
}

// Beat is one note of a tune: its pitch, and its length in beats.
type Beat struct{ Freq, Beats float64 }

// JackpotTune is Beethoven's "Ode to Joy", as the machine plays it for 45 or 50
// special games.
var JackpotTune = func() []Beat {
	const g, c, d, e, f, h = 200.7, 267.8, 300.4, 337.5, 357.8, 401.2 // h is the high g
	line := []Beat{{e, 1}, {e, 1}, {f, 1}, {h, 1}, {h, 1}, {f, 1}, {e, 1}, {d, 1}, {c, 1}, {c, 1}, {d, 1}, {e, 1}}
	half := append(slices.Clone(line), Beat{e, 1.5}, Beat{d, 0.5}, Beat{d, 2})
	full := append(slices.Clone(line), Beat{d, 1.5}, Beat{c, 0.5}, Beat{c, 2})
	middle := []Beat{{d, 1}, {d, 1}, {e, 1}, {c, 1}, {d, 1}, {e, 0.5}, {f, 0.5}, {e, 1}, {c, 1},
		{d, 1}, {e, 0.5}, {f, 0.5}, {e, 1}, {d, 1}, {c, 1}, {d, 1}, {g, 2}}
	return slices.Concat(half, full, middle, full)
}()

// jackpot is from how many special games on the tune is played. Between 5 and
// 45 nothing is recorded.
const jackpot = 40

// Lengths in ticks of a sixtieth of a second.
const (
	drawNote = 11.5
	takeNote = 11.5
	loseNote = 23
	offerOn  = 14.5
)

type voice struct {
	wait  int // frames until it starts
	n     int // frames played
	len   int
	freq  float64
	phase float64
	gain  float64
	kind  int
	tag   int
	res   [3]reso
	pan   float64
}

const (
	square = iota
	clunk  // a counter's electromagnet
	click
	knock // a disc stops
	coin
	tap // a button
)

// tags let one kind of sound cut another short.
const (
	free  = iota
	piezo // the machine has a single voice for its tunes
)

type reso struct{ y1, y2, a, b, g float64 }

func newReso(f, decay float64) reso {
	r := math.Exp(-1 / (decay * Rate))
	w := 2 * math.Pi * f / Rate
	return reso{a: 2 * r * math.Cos(w), b: -r * r, g: math.Sin(w)}
}

func (r *reso) step(x float64) float64 {
	y := x*r.g + r.a*r.y1 + r.b*r.y2
	r.y2, r.y1 = r.y1, y
	return y
}

// Engine is an io.Reader of 32-bit float stereo.
type Engine struct {
	mu     sync.Mutex
	voices []voice
	rng    *rand.Rand
	master float64
	gain   float64
	paused bool

	turning  int
	discs    [3]motor
	sway     float64
	rub, low [3]float64 // the rumble, filtered three times; and what is too deep of it
	// the small speaker and the room
	hp1, hp2, hpx1, hpx2 float64
	lp                   float64
	room                 [4][]float64
	at                   [4]int
	damp                 [4]float64
}

// New makes an engine.
func New(seed uint64) *Engine {
	e := &Engine{rng: rand.New(rand.NewPCG(seed, 7)), master: 0.8}
	for i, n := range []int{1423, 1811, 2239, 2683} {
		e.room[i] = make([]float64, n)
	}
	return e
}

// SetMaster sets the volume, 0 to 1.
func (e *Engine) SetMaster(v float64) { e.mu.Lock(); e.master = v; e.mu.Unlock() }

// SetScene says how many discs turn and whether everything is paused.
func (e *Engine) SetScene(turning int, paused bool) {
	e.mu.Lock()
	e.turning = turning
	e.paused = paused
	e.mu.Unlock()
}

func (e *Engine) hush(tag int) {
	for i := range e.voices {
		v := &e.voices[i]
		if v.tag == tag {
			if v.wait > 0 {
				v.len = 0
			} else {
				v.len = min(v.len, v.n+240)
			}
		}
	}
}

func (e *Engine) note(f, wait, ticks float64) {
	e.voices = append(e.voices, voice{kind: square, tag: piezo, freq: f, wait: int(wait * tick), len: int(ticks * tick), gain: 0.2})
}

func (e *Engine) hit(kind int, wait, gain, pan float64) {
	v := voice{kind: kind, wait: int(wait * tick), len: Rate / 2, gain: gain, pan: pan}
	vary := 1 + 0.02*(e.rng.Float64()-0.5)
	switch kind {
	case clunk: // rings at 242 and 268 Hz in the recording
		v.res = [3]reso{newReso(242*vary, 0.024), newReso(268*vary, 0.018), newReso(1150*vary, 0.004)}
	case knock:
		v.res = [3]reso{newReso(150*vary, 0.02), newReso(410*vary, 0.012), newReso(1900*vary, 0.003)}
	case click:
		v.res = [3]reso{newReso(900*vary, 0.004), newReso(2300*vary, 0.003), newReso(3900*vary, 0.002)}
	case tap:
		v.res = [3]reso{newReso(320*vary, 0.008), newReso(1300*vary, 0.004), newReso(2900*vary, 0.002)}
	case coin:
		v.res = [3]reso{newReso(3150*vary, 0.05), newReso(5230*vary, 0.04), newReso(7400*vary, 0.025)}
	}
	e.voices = append(e.voices, v)
}

func (e *Engine) tune(notes []float64, wait, each, on float64) {
	for i, f := range notes {
		e.note(f, wait+float64(i)*each, on)
	}
}

// Events turns what happened in the machine into sound. m gives the context.
func (e *Engine) Events(evs []machine.Event, m *machine.Machine) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, ev := range evs {
		switch ev.Kind {
		case machine.EvPress:
			e.hit(tap, 0, 0.5, 0)
		case machine.EvStart, machine.EvAgain:
			e.hit(knock, 0, 0.5, 0)
			e.hit(click, 1, 0.4, 0)
		case machine.EvStopped:
			e.hit(knock, 0, 0.8, []float64{-0.3, 0, 0.3}[ev.N])
		case machine.EvPrice, machine.EvMoney:
			e.hit(clunk, 0, 1, 0.25)
		case machine.EvGame, machine.EvUsed:
			e.hit(clunk, 0, 0.8, -0.3)
			e.hit(click, 1, 0.4, -0.3)
		case machine.EvDraw:
			if ev.N == 1 {
				e.hush(piezo)
				e.tune(DrawTune, 0, drawNote, 8)
			}
		case machine.EvRung:
			e.hush(piezo)
			e.note(RungOf(m.Side, ev.N).PickUp, 0, machine.PickUp-4)
		case machine.EvOffer:
			r := RungOf(m.Side, m.Level)
			f := r.Low
			if ev.N == 1 {
				f = r.High
			}
			e.note(f, 0, offerOn)
		case machine.EvLost:
			e.hush(piezo)
			e.tune(LoseTune, 0, loseNote, 17)
		case machine.EvTaken:
			e.hush(piezo)
			if m.OwedSG >= jackpot {
				at := 0.0
				for _, b := range JackpotTune {
					e.note(b.Freq, at, 0.63*b.Beats*machine.BlinkTicks)
					at += b.Beats * machine.BlinkTicks
				}
				break
			}
			// Once for money, and on and on while special games are counted.
			n := 1
			if g := m.OwedSG; g > 0 {
				n = min(max((g*machine.Clunk+30)/46, 1), 20)
				if m.Quick {
					n = min(max((g*4+30)/46, 1), 8)
				}
			}
			for i := range n {
				e.tune(TakeTune, float64(i)*4*takeNote, takeNote, 8)
			}
		case machine.EvCoin:
			e.hit(coin, 0, 0.5, 0.4)
			e.hit(coin, 6, 0.35, 0.4)
			e.hit(knock, 14, 0.6, 0.4)
			e.hit(clunk, 26, 1, 0.3)
		case machine.EvPayout:
			for i := range min(max(ev.N/100, 1), 24) {
				w := float64(i)*5 + 3*e.rng.Float64()
				e.hit(clunk, w, 0.5, 0)
				e.hit(coin, w+3, 0.5, 0.6*(e.rng.Float64()-0.5))
				e.hit(coin, w+7+2*e.rng.Float64(), 0.3, 0.6*(e.rng.Float64()-0.5))
			}
		case machine.EvAuto:
			e.hit(click, 0, 0.7, 0)
		case machine.EvEmpty:
			e.hit(click, 0, 0.7, 0)
			e.hit(click, 6, 0.5, 0)
		}
	}
}

// UI plays the sound of a menu: "move" or "press".
func (e *Engine) UI(name string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if name == "press" {
		e.hit(tap, 0, 0.45, 0)
	} else {
		e.hit(click, 0, 0.25, 0)
	}
}

// blep rounds the corners of a square wave, so high notes don't whistle.
func blep(t, dt float64) float64 {
	if t < dt {
		t /= dt
		return t + t - t*t - 1
	}
	if t > 1-dt {
		t = (t - 1) / dt
		return t*t + t + t + 1
	}
	return 0
}

// motor is what one turning disc sounds like: a soft hum.
type motor struct{ level, phase float64 }

// The hum of each disc in Hz and its loudness, the one that stops last first.
// Measured: 163 to 167 Hz with a weaker octave, a rumble below 400 Hz, and
// next to nothing above. Any hiss up there sounds like a bad microphone.
var hums = [3]struct{ freq, gain float64 }{{167, 0.0022}, {163, 0.0050}, {165, 0.0026}}

func (e *Engine) motors() float64 {
	var hum, loud float64
	e.sway += 2 * math.Pi * 3.4 / Rate
	if e.sway > 200*math.Pi {
		e.sway -= 200 * math.Pi
	}
	for i := range e.discs {
		d, target := &e.discs[i], 0.0
		if i < e.turning && !e.paused {
			target = 1
		}
		d.level += (target - d.level) * 0.00016
		if d.level < 0.001 {
			continue
		}
		// It runs up to its pitch and sags when it stops.
		d.phase += hums[i].freq * (0.8 + 0.2*d.level) / Rate
		if d.phase >= 1 {
			d.phase--
		}
		a := 2 * math.Pi * d.phase
		hum += (math.Sin(a) + 0.38*math.Sin(2*a+1) + 0.12*math.Sin(3*a+2)) * hums[i].gain * d.level
		loud += d.level / 3
	}
	if loud == 0 {
		return 0
	}
	x := e.rng.Float64()*2 - 1
	for i := range e.rub {
		e.rub[i] += 0.027 * (x - e.rub[i])
		x = e.rub[i]
		e.low[i] += 0.008 * (x - e.low[i])
		x -= e.low[i]
	}
	return (hum + x*0.19*(0.3+0.7*loud)*min(1, 3*loud)) * (1 + 0.12*math.Sin(e.sway))
}

func (e *Engine) frame() (l, r float64) {
	var tone, left, right float64
	keep := e.voices[:0]
	for _, v := range e.voices {
		if v.wait > 0 && v.len > 0 {
			v.wait--
			keep = append(keep, v)
			continue
		}
		if v.n >= v.len {
			continue
		}
		var x float64
		if v.kind == square {
			dt := v.freq / Rate
			v.phase += dt
			if v.phase >= 1 {
				v.phase--
			}
			x = 1
			if v.phase >= 0.5 {
				x = -1
			}
			x += blep(v.phase, dt) - blep(math.Mod(v.phase+0.5, 1), dt)
			env := min(1, float64(v.n)/96, float64(v.len-v.n)/240)
			tone += x * env * v.gain
		} else {
			in := 0.0
			if v.n < 1 {
				in = 6
			}
			if v.n < 200 && v.kind != coin {
				in += (e.rng.Float64()*2 - 1) * 0.55 * (1 - float64(v.n)/200)
			}
			w := [3]float64{0.10, 0.07, 0.03}
			for i := range v.res {
				x += v.res[i].step(in) * w[i]
			}
			x *= v.gain * 0.75
			if end := v.len - v.n; end < 480 {
				x *= float64(end) / 480
			}
			left += x * (1 - max(v.pan, 0)*0.7)
			right += x * (1 + min(v.pan, 0)*0.7)
		}
		v.n++
		keep = append(keep, v)
	}
	e.voices = keep

	// The little speaker: weak below 400 Hz, dull above 5 kHz.
	const c = 0.965
	y := c * (e.hp1 + tone - e.hpx1)
	e.hp1, e.hpx1 = y, tone
	mix := y*0.8 + tone*0.12
	e.lp += 0.5 * (mix - e.lp)
	tone = e.lp

	m := e.motors()
	left += m
	right += m
	left += tone
	right += tone

	// A little room.
	in := (left + right) * 0.25
	var wet [4]float64
	for i := range e.room {
		wet[i] = e.room[i][e.at[i]]
	}
	sum := (wet[0] + wet[1] + wet[2] + wet[3]) * 0.5
	for i := range e.room {
		e.damp[i] += 0.45 * (wet[i] - sum - e.damp[i])
		e.room[i][e.at[i]] = in + e.damp[i]*0.62
		e.at[i] = (e.at[i] + 1) % len(e.room[i])
	}
	return left + (wet[0]+wet[2])*0.22, right + (wet[1]+wet[3])*0.22
}

func soft(x float64) float64 {
	if x > 0.7 || x < -0.7 {
		s := math.Copysign(1, x)
		return s * (0.7 + 0.3*math.Tanh((math.Abs(x)-0.7)/0.3))
	}
	return x
}

// Read fills p with sound.
func (e *Engine) Read(p []byte) (int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := len(p) / 8
	for i := range n {
		want := e.master * 1.5
		if e.paused {
			want *= 0.25
		}
		e.gain += (want - e.gain) * 0.0015
		l, r := e.frame()
		binary.LittleEndian.PutUint32(p[i*8:], math.Float32bits(float32(soft(l*e.gain))))
		binary.LittleEndian.PutUint32(p[i*8+4:], math.Float32bits(float32(soft(r*e.gain))))
	}
	return n * 8, nil
}
