package sound

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/cmplx"
	"testing"

	"github.com/vanvonvan/disc83/internal/machine"
)

func play(e *Engine, seconds float64) []float64 {
	buf := make([]byte, int(seconds*Rate)*8)
	e.Read(buf)
	out := make([]float64, len(buf)/8)
	for i := range out {
		out[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(buf[i*8:])))
	}
	return out
}

func rms(x []float64) float64 {
	s := 0.0
	for _, v := range x {
		s += v * v
	}
	return math.Sqrt(s / float64(len(x)))
}

// level is how much of frequency f is in x.
func level(x []float64, f float64) float64 {
	// Turning a pointer a little each sample is much quicker than a sine each.
	turn := cmplx.Rect(1, 2*math.Pi*f/Rate)
	fade := cmplx.Rect(1, 2*math.Pi/float64(len(x)))
	at, w, sum := complex(1, 0), complex(1, 0), complex(0, 0)
	for _, v := range x {
		sum += complex(v*(0.5-0.5*real(w)), 0) * at
		at *= turn
		w *= fade
	}
	return cmplx.Abs(sum) / float64(len(x)) * 4
}

// pitch finds the note whose odd overtones are strongest in x.
func pitch(x []float64) float64 {
	best, at := 0.0, 0.0
	for f := 78.0; f < 1150; f *= 1.004 {
		s := 0.0
		for h := 1; h <= 9; h += 2 {
			if a := level(x, f*float64(h)); f*float64(h) < 6000 {
				s += math.Min(a, 0.05)
			}
		}
		if s > best*1.02 {
			best, at = s, f
		}
	}
	return at
}

func near(a, b float64) bool { return math.Abs(12*math.Log2(a/b)) < 0.35 }

func TestNotesClimbWithTheMoney(t *testing.T) {
	t.Parallel()
	for i := 2; i < len(Rungs); i++ {
		if Rungs[i].Low <= Rungs[i-1].Low || Rungs[i].High <= Rungs[i-1].High || Rungs[i].PickUp <= Rungs[i-1].PickUp {
			t.Errorf("rung %d isn't higher than rung %d", i, i-1)
		}
		if Rungs[i].High <= Rungs[i].Low || Rungs[i].PickUp >= Rungs[i].Low {
			t.Errorf("rung %d: %+v", i, Rungs[i])
		}
	}
}

func TestPitchesAsMeasured(t *testing.T) {
	t.Parallel()
	for i := 1; i <= 8; i++ {
		t.Run(fmt.Sprint("rung ", i), func(t *testing.T) {
			t.Parallel()
			e := New(1)
			m := &machine.Machine{Level: i}
			for n, want := range []float64{Rungs[i].Low, Rungs[i].High} {
				e.Events([]machine.Event{{Kind: machine.EvOffer, N: n}}, m)
				x := play(e, 20.0/60)
				if got := pitch(x[Rate/50 : Rate/5]); !near(got, want) {
					t.Errorf("note %d sounds at %.1f Hz, want %.1f", n, got, want)
				}
			}
		})
	}
	for name, c := range map[string]struct {
		ev   machine.Event
		tune []float64
		each float64
	}{
		"draw": {machine.Event{Kind: machine.EvDraw, N: 1}, DrawTune, drawNote},
		"lose": {machine.Event{Kind: machine.EvLost}, LoseTune, loseNote},
		"take": {machine.Event{Kind: machine.EvTaken}, TakeTune, takeNote},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := New(1)
			e.Events([]machine.Event{c.ev}, &machine.Machine{Level: 1})
			x := play(e, float64(len(c.tune))*c.each/60)
			for i, want := range c.tune {
				from := int((float64(i)*c.each + 2) * tick)
				if got := pitch(x[from : from+5*tick]); !near(got, want) {
					t.Errorf("note %d sounds at %.1f Hz, want %.1f", i+1, got, want)
				}
			}
		})
	}
}

// The right ladder's 10 and 20 sound like the left one's 12 and 25.
func TestRightLadder(t *testing.T) {
	t.Parallel()
	for level, want := range map[int]int{1: 1, 5: 5, 6: 7, 7: 8, 8: 9} {
		if RungOf(machine.RightSide, level) != Rungs[want] {
			t.Errorf("rung %d on the right doesn't sound like %d on the left", level, want)
		}
	}
}

func TestJackpotTune(t *testing.T) {
	t.Parallel()
	e := New(1)
	e.Events([]machine.Event{{Kind: machine.EvTaken}}, &machine.Machine{Level: 9, OwedSG: 50})
	beats := 0.0
	for _, b := range JackpotTune {
		beats += b.Beats
	}
	if beats != 64 {
		t.Fatalf("%v beats, want 16 bars of 4", beats)
	}
	x := play(e, beats*machine.BlinkTicks/60)
	at := 0.0
	for i, b := range JackpotTune {
		from := int((at*machine.BlinkTicks + 1.5) * tick)
		if got := pitch(x[from : from+5*tick]); !near(got, b.Freq) {
			t.Errorf("note %d sounds at %.1f Hz, want %.1f", i+1, got, b.Freq)
		}
		at += b.Beats
	}
}

func TestLoudness(t *testing.T) {
	t.Parallel()
	loud := map[string]float64{}
	for name, k := range map[string]machine.EventKind{"price": machine.EvPrice, "stop": machine.EvStopped, "press": machine.EvPress,
		"coin": machine.EvCoin, "payout": machine.EvPayout, "lost": machine.EvLost, "taken": machine.EvTaken, "game": machine.EvGame} {
		e := New(2)
		play(e, 0.2)
		e.Events([]machine.Event{{Kind: k, N: 1}}, &machine.Machine{Level: 3})
		x := play(e, 0.5)
		peak := 0.0
		for _, v := range x {
			peak = math.Max(peak, math.Abs(v))
		}
		loud[name] = rms(x)
		if peak > 0.99 || peak < 0.02 {
			t.Errorf("%s peaks at %.3f", name, peak)
		}
	}
	t.Logf("%.4v", loud)
	e := New(1)
	if r := rms(play(e, 1)); r > 1e-6 {
		t.Errorf("an idle machine makes noise: %g", r)
	}
	e.SetScene(3, false)
	play(e, 1)
	turning := rms(play(e, 1))
	t.Logf("motor %.4f", turning)
	if turning < 0.001 || turning > loud["lost"]*0.6 {
		t.Errorf("motor at %.4f, a tune at %.4f", turning, loud["lost"])
	}
	e.SetMaster(0)
	play(e, 1)
	if r := rms(play(e, 1)); r > 1e-4 {
		t.Errorf("muted, but %g", r)
	}
}

func TestWholeGamesDontClipOrPileUp(t *testing.T) {
	t.Parallel()
	e := New(3)
	m := machine.New(8)
	m.Insert(500)
	m.Press(machine.Start)
	for i := range 60 * 60 {
		if m.Phase == machine.Risk && i%50 == 0 {
			m.Press(machine.RiskLeft + machine.Button(m.Side)*4)
		}
		if m.Phase == machine.Idle {
			m.Insert(500)
			m.Press(machine.Start)
		}
		e.Events(m.Step(), m)
		for _, v := range play(e, 1.0/60) {
			if math.IsNaN(v) || math.Abs(v) > 0.999 {
				t.Fatalf("sample %g", v)
			}
		}
		if len(e.voices) > 150 {
			t.Fatalf("%d voices at once", len(e.voices))
		}
	}
}

// The discs hum and rumble; they don't hiss. In the recording, what is above
// 1500 Hz has a thirtieth of the strength of the hum.
func TestDiscsDontHiss(t *testing.T) {
	t.Parallel()
	for turning := 1; turning <= 3; turning++ {
		e := New(3)
		e.SetScene(turning, false)
		play(e, 1)
		x := play(e, 2)
		all := rms(x)
		// Two gentle filters in a row leave what is above 1500 Hz.
		k := math.Exp(-2 * math.Pi * 1500 / Rate)
		var y1, y2, x1, x2 float64
		for i, v := range x {
			y := k * (y1 + v - x1)
			z := k * (y2 + y - x2)
			x1, y1, x2, y2 = v, y, y, z
			x[i] = z
		}
		if hiss := rms(x[Rate/10:]); all < 0.001 || hiss > all/12 {
			t.Errorf("%d discs: loudness %.5f, of it hiss %.5f", turning, all, hiss)
		}
		e.SetScene(0, false)
		play(e, 1.5)
		if l := rms(play(e, 0.2)); l > 0.0001 {
			t.Errorf("standing discs still sound: %.5f", l)
		}
	}
}
