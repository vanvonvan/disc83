// Package machine is the slot machine itself: its discs, rules and lamps. It
// knows nothing of windows or speakers. Step runs one sixtieth of a second.
package machine

// Sym is what is printed on a disc: an amount in pfennigs, or a picture.
type Sym int

const (
	Sun  Sym = -1
	Disc Sym = -2 // the small DISC sign
)

// Stops is the number of places a disc can stop.
const Stops = 12

// The three discs, as numbered in the order they lie on the machine.
const (
	Left = iota
	Middle
	Right
)

// Outer is the ring seen in a disc's upper window (for the middle disc, its
// only one), clockwise. Inner is the ring seen in the lower window.
var (
	Outer = [3][Stops]Sym{
		Left:   {40, 80, 40, Sun, 40, 160, 40, Sun, 40, 160, 40, Sun},
		Middle: {40, 120, 30, 160, Sun, 30, 40, 80, 40, 240, 30, 60},
		Right:  {40, Sun, 40, 160, 40, Sun, 40, 80, 40, Sun, 40, 160},
	}
	Inner = [3][Stops]Sym{
		Left:  {60, Disc, 30, 120, 30, 240, 30, 60, 30, 60, 120, 30},
		Right: {30, 60, 30, 60, 120, 30, 60, Disc, 30, 120, 30, 240},
	}
)

// Striped reports whether the middle disc has a striped field at stop i.
func Striped(i int) bool { return i%2 == 0 }

// Top is what the upper window of a disc shows at stop i.
func Top(disc, i int) Sym { return Outer[disc][i] }

// Bottom is what the lower window shows at stop i: the far side of the disc.
func Bottom(disc, i int) Sym { return Inner[disc][(i+Stops/2)%Stops] }

// Prize is a rung of a ladder: money in pfennigs, or special games.
type Prize struct{ Money, Games int }

func dm(pf int) Prize   { return Prize{Money: pf} }
func games(n int) Prize { return Prize{Games: n} }

// Side is one of the two risk ladders.
type Side int

const (
	LeftSide Side = iota
	RightSide
)

// Ladders lists the rungs from the bottom; rung 0 is "00", nothing.
var Ladders = [2][]Prize{
	LeftSide:  {{}, dm(30), dm(60), dm(120), dm(240), games(3), games(6), games(12), games(25), games(50), games(100)},
	RightSide: {{}, dm(40), dm(80), dm(160), games(2), games(5), games(10), games(20), games(40), games(90)},
}

// Chances of a draw, in percent, by rung.
//
// The yellow ones can only partly be read in the pictures of the machine, and
// the red ones not at all, so these are estimates. The honeycomb's are as printed.
var (
	yellowOdds = [2][]int{
		LeftSide:  {0, 50, 23, 13, 7, 7},
		RightSide: {0, 50, 23, 13, 7, 7},
	}
	redOdds = [2][]int{
		LeftSide:  {0, 0, 0, 0, 0, 50, 34, 8, 4, 2, 2},
		RightSide: {0, 0, 0, 0, 50, 34, 8, 4, 2, 2},
	}
	honeyOdds = []int{2, 4, 2, 42, 4, 2, 2, 42}
)

// Honey is the ring in the middle, clockwise from the top.
var Honey = [8]int{100, 25, 40, 12, 20, 50, 90, 10}

// Rung finds an amount or a number of games on the ladders.
func Rung(p Prize) (Side, int, bool) {
	for s, l := range Ladders {
		for i, q := range l {
			if i > 0 && p == q {
				return Side(s), i, true
			}
		}
	}
	return 0, 0, false
}

// Kind of result.
type Kind int

const (
	Nothing    Kind = iota
	Money           // an amount, shown on its ladder
	YellowDraw      // 0.30 or 0.40: a draw on the lower part of a ladder
	RedDraw         // a draw for special games on a ladder
	HoneyDraw       // a draw for special games on the honeycomb
	Three           // 3 DM in special games
)

// Result is what a stop of all three discs gives.
type Result struct {
	Kind   Kind
	Amount int  // pfennigs, for Money and YellowDraw
	Side   Side // for draws on a ladder
	Joker  bool // the sun on the middle disc took part
	Win    [5]bool
}

// The windows, for Result.Win.
const (
	WinLeftTop = iota
	WinLeftBottom
	WinMiddle
	WinRightTop
	WinRightBottom
)

// Judge gives the result of the stops l, m and r with counter special games
// showing while the discs turned.
func Judge(l, m, r, counter int) Result {
	lt, lb := Top(Left, l), Bottom(Left, l)
	rt, rb := Top(Right, r), Bottom(Right, r)
	mid := Top(Middle, m)
	joker := mid == Sun

	if joker && lt == Sun && rt == Sun {
		res := Result{Joker: true, Win: [5]bool{WinLeftTop: true, WinMiddle: true, WinRightTop: true}}
		signs := 0
		if lb == Disc {
			signs++
			res.Win[WinLeftBottom] = true
		}
		if rb == Disc {
			signs++
			res.Win[WinRightBottom] = true
		}
		switch signs {
		case 0:
			res.Kind, res.Side = RedDraw, RightSide
		case 1:
			res.Kind, res.Side = RedDraw, LeftSide
		default:
			res.Kind = HoneyDraw
		}
		return res
	}
	if joker && (counter == 13 || counter == 17) {
		return Result{Kind: RedDraw, Side: RightSide, Joker: true, Win: [5]bool{WinMiddle: true}}
	}

	// The best amount seen on both sides that the middle also shows, or allows.
	best := 0
	for _, a := range [2]Sym{lt, lb} {
		if a > 0 && (a == rt || a == rb) && (joker || a == mid) {
			best = max(best, int(a))
		}
	}
	res := Result{Joker: joker}
	if best > 0 {
		b := Sym(best)
		res.Win = [5]bool{lt == b, lb == b, true, rt == b, rb == b}
	} else if joker {
		best = 30 // the sun in the middle alone counts as 0.30
		res.Win[WinMiddle] = true
	}
	switch {
	case counter > 0 && (best > 0 || Striped(m)):
		res.Kind, res.Amount = Three, 300
		res.Win[WinMiddle] = true
	case best == 30:
		res.Kind, res.Amount, res.Side = YellowDraw, 30, LeftSide
	case best == 40:
		res.Kind, res.Amount, res.Side = YellowDraw, 40, RightSide
	case best > 0:
		res.Kind, res.Amount = Money, best
	}
	return res
}
