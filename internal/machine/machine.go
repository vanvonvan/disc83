package machine

import (
	"math"
	"math/rand/v2"
)

// Price of a game, in pfennigs.
const Price = 30

// Limits of the counters.
const (
	MaxGames   = 110   // special games
	MaxCredit  = 10000 // 100 DM: then PartPayout falls into the tray
	PartPayout = 5000
	noRiskOver = 9 // more special games than this: 3 DM can't be gambled
)

// Phase is what the machine is busy with.
type Phase int

const (
	Idle      Phase = iota // waiting for a coin or Start
	SpinLeft               // all discs turn, the left one is about to stop
	Again                  // the left one stands and may be started again
	SpinLeft2              // it turns a second time
	SpinRight
	SpinMiddle
	Judged // a short breath with all discs standing
	Draw   // lights run
	Risk   // take it or gamble it
	Flip   // the gamble is being decided
	Pay    // counting up
	Rest   // until the next game may begin
)

// Kind of draw going on.
const (
	drawYellow = iota
	drawRed
	drawHoney
)

// Wheel is one disc. Pos counts places turned clockwise; what stands at the
// top is stop -Pos.
type Wheel struct {
	Pos      float64
	Turning  bool
	Stopping bool
	Target   float64
	From     float64
	T        int
}

// Stop is where the disc stands.
func (w *Wheel) Stop() int {
	p := int(math.Round(w.Pos)) % Stops
	return (Stops - p) % Stops
}

// Button is one of the five on the machine.
type Button int

const (
	RiskLeft Button = iota
	Start
	StopHalf // stops the middle disc; takes half of a win
	StopAll  // stops the right disc; takes a win
	RiskRight
	NumButtons
)

// EventKind says what just happened, for sound and effects.
type EventKind int

const (
	EvStart EventKind = iota
	EvAgain
	EvBrake   // N: disc, was told to stop
	EvStopped // N: disc, stands
	EvWin     // N: Kind
	EvNoWin
	EvDraw  // N: rung lit in a running draw
	EvOffer // the risk lights change, N: 1 the prize, 0 the 00
	EvRung  // N: the rung now at stake
	EvFlip
	EvClimbed // N: the new rung
	EvLost
	EvTaken
	EvHalf
	EvMoney // N: pfennigs counted up
	EvGame  // N: special games on the counter, counted up
	EvUsed  // N: special games left
	EvPrice // N: pfennigs taken off for the game
	EvSeries
	EvSeriesEnd
	EvCoin   // N: its value
	EvPayout // N: pfennigs
	EvAuto   // N: twice the button, and 1 if its automatic is now on
	EvPress  // N: button
	EvEmpty  // Start without money
	EvAimed  // a player pressed Risiko, N: Off
)

// Event is something that happened in a step.
type Event struct {
	Kind EventKind
	N    int
	Side Side
}

// Machine is everything about it. It can be saved as it is.
type Machine struct {
	Early  [3]bool // a disc whose Stop was pressed before its turn
	Credit int     // Münzspeicher, in pfennigs
	Games  int     // Sonderspiele
	Tray   int     // paid out and not yet taken

	Phase  Phase
	T      int // ticks in this phase
	GameT  int // ticks since this game began
	Wheels [3]Wheel

	AutoStart bool // Start-Automatik: start the left disc again unless it shows a sun
	AutoRisk  [2]bool
	Quick     bool // no waiting for the 15 seconds
	Hold      bool // no new game by itself

	Played  int // counter value while the discs turned
	Used    bool
	Won     bool // something was won in this series
	Result  Result
	Side    Side
	Level   int
	Halved  bool
	Banked  int // special games put aside by taking half
	Due     int // of the price, still to be taken off the credit
	OwedDM  int
	OwedSG  int
	DrawIs  int
	DrawEnd int
	Climb   bool
	Off     int  // how far the last press of Risiko was from the light, in ticks: early below 0, late above
	Held    int  // when it was in time: how long the light had been on
	Shown   bool // the rung of this game's win, or the 00, stays lit

	Stats Stats

	rng    *rand.Rand
	events []Event
}

// Stats count what happened since the beginning.
type Stats struct {
	Games, Wins   int
	Series        int
	BestSeries    int
	Staked, Won   int
	RiskUp, RiskN int
}

// New gives a machine whose luck follows seed.
func New(seed uint64) *Machine {
	m := &Machine{}
	m.Seed(seed)
	return m
}

// Seed sets the luck. Call it after loading a saved machine.
func (m *Machine) Seed(seed uint64) { m.rng = rand.New(rand.NewPCG(seed, 0x4d49534344)) }

func (m *Machine) emit(k EventKind, n int) {
	m.events = append(m.events, Event{Kind: k, N: n, Side: m.Side})
}

func (m *Machine) enter(p Phase) { m.Phase, m.T = p, 0 }

// Mend puts a loaded machine right if its file was changed by hand.
func (m *Machine) Mend() {
	m.Credit = min(max(m.Credit, 0), MaxCredit+1000)
	m.Credit -= m.Credit % 10
	m.Games = min(max(m.Games, 0), MaxGames)
	m.Tray = min(max(m.Tray, 0), 1000000)
	bad := m.Phase < Idle || m.Phase > Rest || m.Side < 0 || m.Side > 1 || m.OwedDM < 0 || m.OwedSG < 0 ||
		m.OwedDM > 300 || m.OwedSG > MaxGames || m.DrawIs < 0 || m.DrawIs > 2 || m.Banked < 0 || m.Banked > MaxGames || m.Due < 0 || m.Due > Price || m.Due > m.Credit
	if !bad {
		bad = m.Level < 0 || m.Level >= len(Ladders[m.Side]) || m.DrawEnd < 0
	}
	if !bad && m.Phase == Draw {
		n := len(Ladders[m.Side])
		if m.DrawIs == drawHoney {
			n = len(Honey)
		}
		bad = m.DrawEnd >= n
	}
	for i := range m.Wheels {
		w := &m.Wheels[i]
		if !(w.Pos >= 0 && w.Pos < 1e6) || w.Stopping && !(w.Target >= w.Pos-1 && w.Target < w.Pos+30) {
			bad = true
		}
	}
	if bad {
		*m = Machine{Credit: m.Credit, Games: m.Games, Tray: m.Tray, Quick: m.Quick, Stats: m.Stats, rng: m.rng}
	}
}

// Insert puts in a coin of v pfennigs and reports whether the slot takes it.
func (m *Machine) Insert(v int) bool {
	if v != 10 && v != 100 && v != 200 && v != 500 || m.Credit+v > MaxCredit {
		return false
	}
	m.Credit += v
	m.emit(EvCoin, v)
	return true
}

// Payout gives back the credit, into the tray.
func (m *Machine) Payout() int {
	n := m.Credit
	if n == 0 {
		return 0
	}
	m.Credit = 0
	m.Tray += n
	m.emit(EvPayout, n)
	return n
}

// TakeTray empties the tray.
func (m *Machine) TakeTray() int {
	n := m.Tray
	m.Tray = 0
	return n
}

// Prize is what is at stake in the risk phase.
func (m *Machine) Prize() Prize { return Ladders[m.Side][m.Level] }

// Next is what a won gamble gives.
func (m *Machine) Next() Prize {
	if m.Level+1 < len(Ladders[m.Side]) {
		return Ladders[m.Side][m.Level+1]
	}
	return Prize{}
}

// CanHalve reports whether half of the special games can be taken now.
func (m *Machine) CanHalve() bool {
	return m.Phase == Risk && !m.Halved && m.Prize().Games >= 5
}

// Halves splits n special games: put aside, and still at stake.
func (m *Machine) Halves() (aside, stay int) {
	n := m.Prize().Games
	stay = Ladders[m.Side][m.Level-1].Games
	return n - stay, stay
}

// Press pushes a button.
func (m *Machine) Press(b Button) {
	m.emit(EvPress, int(b))
	switch b {
	case Start:
		switch {
		case m.Phase == Again:
			m.again()
		case m.Phase == Idle && m.Credit >= Price:
			m.begin()
		case m.Phase == Idle:
			m.emit(EvEmpty, 0)
		case m.Phase == Rest && m.Quick && m.Credit >= Price:
			m.begin()
		case m.switching(m.AutoStart):
			m.AutoStart = !m.AutoStart
			m.emit(EvAuto, autoN(Start, m.AutoStart))
		}
	case StopAll:
		switch m.Phase {
		case SpinLeft, SpinLeft2:
			m.Early[Right] = true
		case Again: // on with it: the left disc stays
			m.Early[Right] = true
			m.enter(SpinRight)
		case SpinRight:
			m.halt(Right)
		case Risk:
			m.take()
		}
	case StopHalf:
		switch {
		case m.Phase >= SpinLeft && m.Phase <= SpinRight:
			m.Early[Middle] = true
		case m.Phase == SpinMiddle:
			m.halt(Middle)
		case m.CanHalve():
			aside, _ := m.Halves()
			m.Banked += aside
			m.Halved = true
			m.Level--
			m.T = -PickUp
			m.emit(EvHalf, aside)
			m.emit(EvRung, m.Level)
		}
	case RiskLeft, RiskRight:
		s := LeftSide
		if b == RiskRight {
			s = RightSide
		}
		switch {
		case m.Phase == Risk && s == m.Side:
			if m.T < 0 {
				break // the lights don't run yet
			}
			m.aim()
		case m.switching(m.AutoRisk[s]):
			m.AutoRisk[s] = !m.AutoRisk[s]
			m.emit(EvAuto, autoN(b, m.AutoRisk[s]))
		}
	}
}

// switching reports whether a button switches its automatic now. That only works
// while discs turn. Switching one on needs the middle disc to be the last: earlier,
// Start is pressed to turn the left disc again, and a moment too early or too
// late must do nothing.
func (m *Machine) switching(on bool) bool {
	return m.Phase == SpinMiddle || on && m.Phase >= SpinLeft && m.Phase < SpinMiddle
}

func autoN(b Button, on bool) int { return int(b)*2 + bit(on) }

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Times in ticks, as seen on the real machine.
const (
	ticksLeft    = 66
	ticksAgain   = 72
	ticksSecond  = 54
	ticksRight   = 58
	ticksMiddle  = 96
	ticksJudged  = 18
	ticksRisk    = 243 // six times both notes, then the win is taken
	ticksOwnRisk = 135 // the Risiko-Automatik presses after this
	ticksFlip    = 6
	ticksGame    = 906 // a game lasts at least 15 seconds
	ticksPrice   = 360 // when the first 10 pfennigs of the price go
	PickUp       = 15  // the note before the first two
	Clunk        = 12  // between two steps of a counter
	Speed        = 0.2
	DrawStep     = 7
	DrawTicks    = 126 // as long as its tune
	BlinkTicks   = 20
)

func (m *Machine) begin() {
	m.Due = Price
	m.Stats.Staked += Price
	m.Stats.Games++
	m.Played = m.Games
	m.Used, m.Halved, m.Climb, m.Shown = false, false, false, false
	m.Banked, m.OwedDM, m.OwedSG = 0, 0, 0
	m.Result = Result{}
	m.GameT = 0
	m.Early = [3]bool{}
	for i := range m.Wheels {
		m.Wheels[i].Turning, m.Wheels[i].Stopping = true, false
		m.Wheels[i].Pos = math.Mod(math.Round(m.Wheels[i].Pos), Stops)
	}
	m.enter(SpinLeft)
	m.emit(EvStart, 0)
}

func (m *Machine) again() {
	w := &m.Wheels[Left]
	w.Turning, w.Stopping = true, false
	w.Pos = math.Mod(math.Round(w.Pos), Stops)
	m.enter(SpinLeft2)
	m.emit(EvAgain, 0)
}

// brake tells a disc to stop. Where it stops is pure chance: any of the
// twelve places is as likely, whenever the button is pressed.
func (m *Machine) brake(d int) {
	w := &m.Wheels[d]
	if !w.Turning || w.Stopping {
		return
	}
	w.Stopping = true
	w.Target = math.Ceil(w.Pos) + 2 + float64(m.rng.IntN(Stops))
	m.emit(EvBrake, d)
}

// halt stops a disc for a player, who wants to see it brake at once and never
// speed up. The way to a stop is short, so the luck comes first: the disc skips
// a random number of whole stops. The fields still lie where they lay, and at
// full speed they are a blur, so it doesn't show. Every stop is as likely.
func (m *Machine) halt(d int) {
	w := &m.Wheels[d]
	m.Early[d] = false
	if !w.Turning || w.Stopping {
		return
	}
	w.Stopping = true
	w.Pos += float64(m.rng.IntN(Stops))
	w.Target = math.Ceil(w.Pos) + 2
	m.emit(EvBrake, d)
}

func (m *Machine) turn(d int) {
	w := &m.Wheels[d]
	if !w.Turning {
		return
	}
	if !w.Stopping {
		w.Pos += Speed
		return
	}
	left := w.Target - w.Pos
	w.Pos += min(Speed, max(left*0.2, 0.012))
	if w.Target-w.Pos < 0.02 {
		w.Pos = math.Mod(w.Target, Stops)
		w.Turning, w.Stopping = false, false
		m.emit(EvStopped, d)
	}
}

// Step runs one tick and returns what happened in it, buttons included.
func (m *Machine) Step() []Event {
	m.T++
	if m.Phase != Idle {
		m.GameT++
	}
	for d := range m.Wheels {
		m.turn(d)
	}
	if m.Due > 0 && m.GameT >= ticksPrice && (m.GameT-ticksPrice)%Clunk == 0 {
		m.Due -= 10
		m.Credit -= 10
		m.emit(EvPrice, 10)
	}
	switch m.Phase {
	case Idle:
		// Waits for Start.
	case SpinLeft:
		if m.T == ticksLeft {
			m.brake(Left)
		}
		if !m.Wheels[Left].Turning {
			m.enter(Again)
		}
	case Again:
		if m.AutoStart {
			if Top(Left, m.Wheels[Left].Stop()) == Sun {
				m.enter(SpinRight)
			} else if m.T >= 20 {
				m.again()
			}
		} else if m.T >= ticksAgain {
			m.enter(SpinRight)
		}
	case SpinLeft2:
		if m.T == ticksSecond {
			m.brake(Left)
		}
		if !m.Wheels[Left].Turning {
			m.enter(SpinRight)
		}
	case SpinRight:
		if m.Early[Right] {
			m.halt(Right)
		}
		if m.T == ticksRight {
			m.brake(Right)
		}
		if !m.Wheels[Right].Turning {
			m.enter(SpinMiddle)
		}
	case SpinMiddle:
		if m.Early[Middle] {
			m.halt(Middle)
		}
		if m.T == ticksMiddle {
			m.brake(Middle)
		}
		if !m.Wheels[Middle].Turning {
			m.judge()
		}
	case Judged:
		if m.T >= ticksJudged {
			m.pursue()
		}
	case Draw:
		m.draw()
	case Risk:
		m.risk()
	case Flip:
		if m.T >= ticksFlip {
			m.land()
		}
	case Pay:
		m.pay()
	case Rest:
		if (m.GameT >= ticksGame || m.Quick && m.T >= 40) && m.T >= 40 {
			if m.Credit >= Price && !m.Hold {
				m.begin()
			} else {
				m.enter(Idle)
			}
		}
	}
	ev := m.events
	m.events = nil
	return ev
}

func (m *Machine) judge() {
	m.Result = Judge(m.Wheels[Left].Stop(), m.Wheels[Middle].Stop(), m.Wheels[Right].Stop(), m.Played)
	if m.Result.Kind == Nothing {
		m.emit(EvNoWin, 0)
	} else {
		m.Stats.Wins++
		m.emit(EvWin, int(m.Result.Kind))
	}
	if m.Played > 0 {
		if m.Result.Kind != Nothing {
			m.Won = true
		}
		// The last special game stays until something was won.
		if m.Played > 1 || m.Won {
			m.Games--
			m.Used = true
			m.emit(EvUsed, m.Games)
		}
	}
	m.enter(Judged)
}

// pursue goes from the standing discs to whatever they gave.
func (m *Machine) pursue() {
	r := m.Result
	switch r.Kind {
	case Nothing:
		m.enter(Pay)
	case Money:
		m.offer(Prize{Money: r.Amount})
	case Three:
		if m.Games > noRiskOver && !r.Joker {
			m.OwedDM = 300
			m.enter(Pay)
			return
		}
		// 0.60 is paid at once, 2.40 can be gambled.
		m.OwedDM = 60
		m.offer(Prize{Money: 240})
	case YellowDraw:
		m.Side, m.DrawIs = r.Side, drawYellow
		m.DrawEnd = m.pick(yellowOdds[m.Side])
		m.enter(Draw)
	case RedDraw:
		m.OwedDM = Price
		m.Side, m.DrawIs = r.Side, drawRed
		m.DrawEnd = m.pick(redOdds[m.Side])
		m.enter(Draw)
	case HoneyDraw:
		m.OwedDM = Price
		m.DrawIs = drawHoney
		m.DrawEnd = m.pick(honeyOdds)
		m.enter(Draw)
	}
}

func (m *Machine) pick(odds []int) int {
	n := m.rng.IntN(100)
	for i, o := range odds {
		if n < o {
			return i
		}
		n -= o
	}
	panic("machine: odds don't add up to 100")
}

// DrawRange gives the lowest and highest rung that take part in a draw.
func (m *Machine) DrawRange() (lo, hi int) {
	first := 5 // the first rung with special games
	if m.Side == RightSide {
		first = 4
	}
	if m.DrawIs == drawYellow {
		return 1, 5
	}
	return first, len(Ladders[m.Side]) - 1
}

// DrawSteps is how many lights go on before a draw is decided.
func (m *Machine) DrawSteps() int {
	lo, hi := 0, len(Honey)-1
	if m.DrawIs != drawHoney {
		lo, hi = m.DrawRange()
	}
	span := hi - lo + 1
	const most = DrawTicks/DrawStep - 1
	return most - (most-(m.DrawEnd-lo))%span
}

func (m *Machine) draw() {
	if m.T%DrawStep == 0 && m.T/DrawStep <= m.DrawSteps() {
		m.emit(EvDraw, m.T/DrawStep)
	}
	if m.T < DrawTicks+30 {
		return
	}
	if m.DrawIs == drawHoney {
		m.offer(Prize{Games: Honey[m.DrawEnd]})
		return
	}
	m.offer(Ladders[m.Side][m.DrawEnd])
}

// offer puts a prize on its ladder, to be taken or gambled.
func (m *Machine) offer(p Prize) {
	m.Side, m.Level, _ = Rung(p)
	m.Shown = true
	if m.Level == len(Ladders[m.Side])-1 {
		m.take() // the top can't be gambled
		return
	}
	m.enter(Risk)
	m.emit(EvRung, m.Level)
	m.T = -PickUp
}

func (m *Machine) risk() {
	if m.AutoRisk[m.Side] && m.Played == 0 && m.Prize().Money > 0 && m.T >= ticksOwnRisk {
		m.Off, m.Held = 0, 0
		m.flip(m.rng.IntN(2) == 0) // the automatic doesn't look: its chance is even
		return
	}
	if m.T >= 0 && m.T < ticksRisk-3 {
		switch m.inTurn() {
		case 0:
			m.emit(EvOffer, 0)
		case m.dark():
			m.emit(EvOffer, 1)
		}
	}
	if m.T >= ticksRisk {
		m.take()
	}
}

// RiskLeftOver is how much of the time to decide is left, 1 to 0.
func (m *Machine) RiskLeftOver() float64 {
	if m.Phase != Risk {
		return 0
	}
	return 1 - float64(max(m.T, 0))/ticksRisk
}

// How long the next step is lit in each turn of the two lights, and the 00
// before it, for every step at stake. The more there is to win, the shorter the
// one and the longer the other.
var (
	litTicks  = [...]int{1: 16, 13, 11, 9, 8, 7, 6, 5, 5}
	darkTicks = [...]int{1: 22, 25, 28, 31, 34, 38, 41, 45, 48}
)

func (m *Machine) step() int { return min(max(m.Level, 1), len(litTicks)-1) }

// LitTicks is how long the next step is lit.
func (m *Machine) LitTicks() int { return litTicks[m.step()] }

func (m *Machine) dark() int { return darkTicks[m.step()] }

// inTurn is how far the present turn of the two lights has come.
func (m *Machine) inTurn() int { return m.T % (m.dark() + m.LitTicks()) }

// PrizeLit reports whether the higher step is lit now, and not the 00.
func (m *Machine) PrizeLit() bool {
	return m.Phase == Risk && m.T >= 0 && m.inTurn() >= m.dark()
}

// aim is a player's press: it takes what is lit.
func (m *Machine) aim() {
	in, dark := m.inTurn(), m.dark()
	m.Off, m.Held = 0, 0
	lit := m.PrizeLit()
	switch {
	case lit:
		m.Held = in - dark
	case m.T < dark || in >= dark/2: // nearer to the next light
		m.Off = in - dark
	default:
		m.Off = in + 1
	}
	m.flip(lit)
	m.emit(EvAimed, m.Off)
}

func (m *Machine) flip(climb bool) {
	m.Climb = climb
	m.Stats.RiskN++
	m.enter(Flip)
	m.emit(EvFlip, 0)
}

func (m *Machine) land() {
	if !m.Climb {
		m.Level = 0
		m.emit(EvLost, 0)
		m.OwedSG += m.Banked
		m.Banked = 0
		m.enter(Pay)
		return
	}
	m.Stats.RiskUp++
	m.Level++
	m.emit(EvClimbed, m.Level)
	if m.Level == len(Ladders[m.Side])-1 {
		m.take()
		return
	}
	m.enter(Risk)
	m.emit(EvRung, m.Level)
	m.T = -PickUp
}

func (m *Machine) take() {
	p := m.Prize()
	m.OwedDM += p.Money
	m.OwedSG += p.Games + m.Banked
	m.Banked = 0
	m.emit(EvTaken, m.Level)
	m.enter(Pay)
}

func (m *Machine) pay() {
	every := Clunk
	if m.Quick {
		every = 4
	}
	if m.Due > 0 {
		return // the price goes first
	}
	if m.OwedDM > 0 && m.T%every == 0 {
		m.OwedDM -= 10
		m.Credit += 10
		m.Stats.Won += 10
		m.emit(EvMoney, 10)
	}
	if m.OwedSG > 0 && m.OwedDM == 0 && m.T%every == 0 {
		if m.Games == 0 {
			m.Won = false
			m.Stats.Series++
			m.emit(EvSeries, 0)
		}
		m.OwedSG--
		if m.Games < MaxGames {
			m.Games++
			m.Stats.BestSeries = max(m.Stats.BestSeries, m.Games)
			m.emit(EvGame, m.Games)
		}
	}
	if m.OwedDM > 0 || m.OwedSG > 0 {
		return
	}
	if m.Credit >= MaxCredit {
		m.Credit -= PartPayout
		m.Tray += PartPayout
		m.emit(EvPayout, PartPayout)
	}
	if m.Used && m.Games == 0 {
		m.emit(EvSeriesEnd, 0)
	}
	m.enter(Rest)
}

// Lamps says what is lit, 0 (dark) to 1.
type Lamps struct {
	Ladder  [2][11]float64
	Honey   [8]float64
	Window  [5]float64
	Button  [NumButtons]float64
	Series  float64
	Payable bool
}

const weak = 0.3 // the glow of a button whose automatic is on

// Lamps works out the lights of this moment.
func (m *Machine) Lamps() Lamps {
	var l Lamps
	if m.AutoStart {
		l.Button[Start] = weak
	}
	for s, b := range [2]Button{RiskLeft, RiskRight} {
		if m.AutoRisk[s] {
			l.Button[b] = weak
		}
	}
	if m.Games > 0 {
		l.Series = 1
	}
	for i := range l.Window {
		l.Window[i] = 1
		if m.Phase == Idle && m.Credit < Price {
			l.Window[i] = 0.25
		}
	}
	if m.Phase >= Judged && m.Result.Kind != Nothing && m.Phase != Rest {
		for i, w := range m.Result.Win {
			if !w {
				l.Window[i] = 0.3
			} else if m.T/BlinkTicks%2 == 1 {
				l.Window[i] = 0.55
			}
		}
	}
	for d, b := range map[int]Button{Right: StopAll, Middle: StopHalf} {
		if m.Early[d] {
			l.Button[b] = weak // remembered
		}
	}
	switch m.Phase {
	case Idle:
		if m.Credit >= Price && m.T/BlinkTicks%2 == 0 {
			l.Button[Start] = 1
		}
	case Again:
		if !m.AutoStart {
			l.Button[Start] = 1
		}
	case SpinRight:
		if !m.Wheels[Right].Stopping {
			l.Button[StopAll] = 1
		}
	case SpinMiddle:
		if !m.Wheels[Middle].Stopping {
			l.Button[StopHalf] = 1
		}
	case Draw:
		n := min(m.T/DrawStep, m.DrawSteps())
		done := m.T/DrawStep > m.DrawSteps()
		if m.DrawIs == drawHoney {
			l.Honey[n%len(Honey)] = 1
			break
		}
		lo, hi := m.DrawRange()
		at := lo + n%(hi-lo+1)
		for i := lo; i <= at; i++ {
			// The lights climb together; only the last stays when it is decided.
			if i == at || !done && n < m.DrawSteps() {
				l.Ladder[m.Side][i] = 1
			}
		}
	case Risk:
		l.Ladder[m.Side][m.Level] = 1
		if m.T < 0 {
			break // the note before the first two: neither is lit
		}
		if m.PrizeLit() {
			l.Ladder[m.Side][m.Level+1] = 1
			l.Button[RiskLeft+Button(m.Side)*(RiskRight-RiskLeft)] = 1
		} else {
			l.Ladder[m.Side][0] = 1
		}
		l.Button[StopAll] = 1
		if m.CanHalve() {
			l.Button[StopHalf] = 1
		}
	case Flip:
		if m.T/4%2 == 0 {
			l.Ladder[m.Side][m.Level+1] = 1
		} else {
			l.Ladder[m.Side][0] = 1
		}
	case Pay:
		l.Ladder[m.Side][m.Level] = bitf(m.Shown)
	case Rest:
		l.Ladder[m.Side][m.Level] = bitf(m.Shown)
		if m.Quick && m.Credit >= Price {
			l.Button[Start] = 1
		}
	}
	return l
}

func bitf(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
