package machine

import (
	"encoding/json"
	"math/rand/v2"
	"testing"
)

func TestDiscsAreWhatTheVideoShows(t *testing.T) {
	for d, n := range map[int]int{Left: 3, Right: 3, Middle: 1} {
		suns := 0
		for i := range Stops {
			if Top(d, i) == Sun {
				suns++
			}
		}
		if suns != n {
			t.Errorf("disc %d has %d suns, want %d", d, suns, n)
		}
	}
	for _, d := range []int{Left, Right} {
		for i := range Stops {
			if Bottom(d, i) == Disc && Top(d, i) != Sun {
				t.Errorf("disc %d: the DISC sign at stop %d isn't under a sun", d, i)
			}
		}
	}
	// The three stops of the video: what stood on the discs, and what it gave.
	find := func(d int, top, bottom Sym) int {
		for i := range Stops {
			if Top(d, i) == top && (d == Middle || Bottom(d, i) == bottom) {
				return i
			}
		}
		t.Fatalf("disc %d has no stop %d over %d", d, top, bottom)
		return 0
	}
	if r := Judge(find(Left, Sun, Disc), find(Middle, 80, 0), find(Right, 160, 30), 5); r.Kind != Nothing {
		t.Errorf("first special game: %+v, want nothing", r)
	}
	if r := Judge(find(Left, 80, 60), 0, find(Right, 40, 30), 4); r.Kind != Three {
		t.Errorf("second special game: %+v, want 3 DM for the striped field", r)
	}
	if r := Judge(find(Left, 160, 30), 5, find(Right, 160, 30), 2); r.Kind != Three {
		t.Errorf("last special game: %+v, want 3 DM for three times 0.30", r)
	}
	if r := Judge(0, 0, 0, 0); r.Kind != YellowDraw || r.Side != RightSide || r.Amount != 40 {
		t.Errorf("three times 0.40: %+v, want the right draw", r)
	}
}

func TestSuns(t *testing.T) {
	plain := map[int]int{Left: 3, Right: 9} // a sun without a sign below
	sign := map[int]int{Left: 7, Right: 1}  // with one
	for _, c := range []struct {
		l, r int
		kind Kind
		side Side
	}{
		{plain[Left], plain[Right], RedDraw, RightSide},
		{sign[Left], plain[Right], RedDraw, LeftSide},
		{plain[Left], sign[Right], RedDraw, LeftSide},
		{sign[Left], sign[Right], HoneyDraw, LeftSide},
	} {
		for _, counter := range []int{0, 5, 13} {
			if got := Judge(c.l, 4, c.r, counter); got.Kind != c.kind || got.Side != c.side {
				t.Errorf("%+v with %d games: got %+v", c, counter, got)
			}
		}
	}
	for counter, want := range map[int]Kind{13: RedDraw, 17: RedDraw, 12: Three, 1: Three, 0: YellowDraw} {
		if got := Judge(0, 4, 2, counter); counter != 0 && got.Kind != want {
			t.Errorf("a sun in the middle with %d games: %+v", counter, got)
		}
	}
	// Two amounts possible with the joker: the higher counts.
	if got := Judge(1, 4, 7, 0); got.Kind != Money || got.Amount != 80 {
		t.Errorf("0.80 and 0.60 with the joker: %+v", got)
	}
	// Nothing in common: the sun alone counts as 0.30.
	if got := Judge(1, 4, 0, 0); got.Amount == 30 && got.Kind != YellowDraw {
		t.Errorf("sun alone: %+v", got)
	}
}

func TestOddsAddUp(t *testing.T) {
	for _, o := range [][]int{yellowOdds[0], yellowOdds[1], redOdds[0], redOdds[1], honeyOdds} {
		sum := 0
		for _, p := range o {
			sum += p
		}
		if sum != 100 {
			t.Errorf("%v adds up to %d", o, sum)
		}
	}
	for s := range 2 {
		if len(yellowOdds[s]) > len(Ladders[s]) || len(redOdds[s]) != len(Ladders[s]) {
			t.Errorf("side %d: odds don't fit the ladder", s)
		}
	}
	for _, n := range Honey {
		if _, _, ok := Rung(games(n)); !ok {
			t.Errorf("%d games are on no ladder", n)
		}
	}
}

// player presses buttons by a plan.
type player func(m *Machine)

func taker(m *Machine) {
	if m.Phase == Risk && m.T > 0 {
		m.Press(StopAll)
	}
}

// blind presses at any moment, without looking at the lights.
func blind(m *Machine) bool {
	// A moment that is different for every risk, and as good as random.
	return m.Phase == Risk && m.T == rand.New(rand.NewPCG(uint64(m.Stats.RiskN), 11)).IntN(12*BlinkTicks)
}

// sharp always presses while the higher step is lit.
func sharp(m *Machine) {
	if m.PrizeLit() {
		m.Press(RiskLeft + Button(m.Side)*4)
	}
}

// automatic leaves the risk to the machine.
func automatic(m *Machine) { m.AutoRisk = [2]bool{true, true} }

func gambler(m *Machine) {
	if blind(m) {
		m.Press(RiskLeft + Button(m.Side)*4)
	}
}

// smart starts the left disc again unless it shows a sun, takes special games.
func smart(m *Machine) {
	m.AutoStart = true
	if m.Phase == Risk && m.T >= 0 {
		if m.Prize().Games > 0 {
			m.Press(StopAll)
		} else if blind(m) {
			m.Press(RiskLeft + Button(m.Side)*4)
		}
	}
}

func run(t testing.TB, m *Machine, n int, p player) {
	start := m.Stats.Games
	for ticks := 0; m.Stats.Games-start < n || m.Phase != Idle && m.Phase != SpinLeft; ticks++ {
		if ticks > n*20000 {
			t.Fatalf("stuck in phase %d", m.Phase)
		}
		if m.Phase == Idle {
			for m.Credit < Price {
				m.Insert(500)
			}
			m.Press(Start)
		}
		p(m)
		before := m.Credit + m.Tray
		due, owed := m.Due, m.OwedDM
		ev := m.Step()
		d := m.Credit + m.Tray - before
		if d != 0 && !(d == m.Due-due || d == owed-m.OwedDM) {
			t.Fatalf("money moved by %d for no reason: %v", d, ev)
		}
		if m.Credit < 0 || m.Games < 0 || m.Games > MaxGames {
			t.Fatalf("impossible: credit %d, games %d", m.Credit, m.Games)
		}
	}
}

func TestPayback(t *testing.T) {
	n := 60000
	if testing.Short() {
		n = 6000
	}
	for name, p := range map[string]player{"nothing": func(*Machine) {}, "taker": taker, "gambler": gambler, "smart": smart, "sharp": sharp, "automatic": automatic} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := New(uint64(len(name)))
			m.Quick = true
			run(t, m, n, p)
			back := float64(m.Stats.Won) / float64(m.Stats.Staked)
			t.Logf("%s: pays back %.1f%%, wins %.1f%% of games, a series every %.0f games, longest %d",
				name, back*100, 100*float64(m.Stats.Wins)/float64(m.Stats.Games), float64(m.Stats.Games)/float64(max(1, m.Stats.Series)), m.Stats.BestSeries)
			if (name == "taker" || name == "nothing" || name == "automatic") && n > 10000 && (back < 0.6 || back > 0.99) {
				t.Errorf("pays back %.1f%%: the law asked for at least 60, and more than 99 is no gamble", back*100)
			}
		})
	}
}

func TestChancesOfRisk(t *testing.T) {
	for _, c := range []struct {
		name   string
		p      player
		lo, hi float64
	}{
		{"the automatic is fair", automatic, 0.47, 0.53},
		{"not looking is worse", gambler, 0.25, 0.45},
		{"looking wins", sharp, 1, 1},
	} {
		m := New(5)
		m.Quick = true
		run(t, m, 8000, c.p)
		p := float64(m.Stats.RiskUp) / float64(m.Stats.RiskN)
		if m.Stats.RiskN < 1000 || p < c.lo || p > c.hi {
			t.Errorf("%s: won %d of %d", c.name, m.Stats.RiskUp, m.Stats.RiskN)
		}
	}
}

func TestEarlyStopGivesNoEdge(t *testing.T) {
	var count [Stops]int
	m := New(9)
	for range 6000 {
		m.Wheels[Right] = Wheel{Turning: true, Pos: 3.3}
		m.brake(Right)
		for m.Wheels[Right].Turning {
			m.turn(Right)
		}
		count[m.Wheels[Right].Stop()]++
	}
	for i, n := range count {
		if n < 400 || n > 600 {
			t.Errorf("stop %d came %d times of 6000", i, n)
		}
	}
}

// until steps until cond holds.
func until(t *testing.T, m *Machine, cond func() bool) []Event {
	t.Helper()
	var all []Event
	for range 5000 {
		if cond() {
			return all
		}
		all = append(all, m.Step()...)
	}
	t.Fatal("never happened")
	return nil
}

func TestTimesOfAGame(t *testing.T) {
	m := New(1)
	m.Insert(100)
	m.Press(Start)
	if m.Credit != 100 {
		t.Error("the price goes only while the discs turn")
	}
	until(t, m, func() bool { return m.Due == 0 })
	if m.GameT < 380 || m.GameT > 390 || m.Credit != 70 {
		t.Errorf("paid at tick %d, credit %d", m.GameT, m.Credit)
	}
	until(t, m, func() bool { return m.Phase == Judged })
	if m.GameT < 380 || m.GameT > 560 {
		t.Errorf("the last disc stopped at tick %d; the real one takes about 455", m.GameT)
	}
	games := m.Stats.Games
	until(t, m, func() bool { return m.Stats.Games > games })
}

func TestNoGameWithoutMoney(t *testing.T) {
	m := New(1)
	m.Insert(10)
	m.Insert(10)
	m.Press(Start)
	if m.Phase != Idle {
		t.Error("a game began with 20 pfennigs")
	}
	if m.Insert(50) || m.Insert(-10) || m.Insert(0) {
		t.Error("took a coin that isn't one")
	}
	if m.Payout() != 20 || m.TakeTray() != 20 || m.Credit != 0 || m.Tray != 0 {
		t.Error("the money wasn't given back")
	}
}

func at(side Side, level int) *Machine {
	m := New(3)
	m.Side, m.Level, m.Phase, m.Shown = side, level, Risk, true
	m.Result.Kind = Money
	m.GameT = 500
	return m
}

func TestTakingHalf(t *testing.T) {
	for _, c := range []struct {
		side               Side
		level, aside, stay int
	}{{RightSide, 5, 3, 2}, {LeftSide, 6, 3, 3}, {LeftSide, 7, 6, 6}, {LeftSide, 8, 13, 12}, {LeftSide, 9, 25, 25}, {RightSide, 8, 20, 20}} {
		m := at(c.side, c.level)
		m.Press(StopHalf)
		if m.Banked != c.aside || m.Prize().Games != c.stay {
			t.Errorf("%+v: put aside %d, at stake %d", c, m.Banked, m.Prize().Games)
		}
		m.Press(StopHalf)
		if m.Banked != c.aside {
			t.Error("half was taken twice in one game")
		}
		m.Climb = false
		m.enter(Flip)
		until(t, m, func() bool { return m.Phase == Rest })
		if m.Games != c.aside {
			t.Errorf("%+v: after losing the rest there are %d games", c, m.Games)
		}
	}
	m := at(RightSide, 4)
	if m.CanHalve() {
		t.Error("2 games can't be halved")
	}
	// 40 halved, then climbed to 90, gives 110: the most there is.
	m = at(RightSide, 8)
	m.Press(StopHalf)
	for m.Level < 9 {
		m.Climb = true
		m.enter(Flip)
		until(t, m, func() bool { return m.Phase != Flip })
	}
	until(t, m, func() bool { return m.Phase == Rest })
	if m.Games != 110 {
		t.Errorf("40 halved and climbed to 90 gives %d", m.Games)
	}
}

func TestLastSpecialGameWaitsForAWin(t *testing.T) {
	m := New(1)
	m.Games, m.Played = 1, 1
	m.Wheels[Left].Pos, m.Wheels[Middle].Pos, m.Wheels[Right].Pos = 12-7, 12-7, 12-3 // nothing
	m.judge()
	if m.Games != 1 {
		t.Error("the last special game went without a win")
	}
	m.Wheels[Middle].Pos = 0 // striped
	m.judge()
	if m.Games != 0 {
		t.Error("the last special game stayed after a win")
	}
}

func TestWinIsTakenByItself(t *testing.T) {
	m := at(LeftSide, 4)
	m.T = -PickUp
	ev := until(t, m, func() bool { return m.Phase == Pay })
	n := 0
	for _, e := range ev {
		if e.Kind == EvOffer {
			n++
		}
	}
	if n != 12 {
		t.Errorf("the two notes came %d times, want 12", n)
	}
	until(t, m, func() bool { return m.Phase == Rest })
	if m.Credit != 240 {
		t.Errorf("credit %d, want 240", m.Credit)
	}
}

func TestAutomatics(t *testing.T) {
	m := New(2)
	m.Insert(500)
	m.Press(Start)
	for m.Phase != SpinMiddle {
		if m.Step(); m.Phase != Again && m.Phase != SpinMiddle {
			m.Press(Start) // too early or too late to turn the left disc again
			m.Press(RiskLeft)
		}
	}
	if m.AutoStart || m.AutoRisk[LeftSide] {
		t.Fatal("an automatic went on before the middle disc was the last")
	}
	m.Press(Start)
	if !m.AutoStart {
		t.Fatal("Start-Automatik is off")
	}
	m.Press(RiskLeft)
	if !m.AutoRisk[LeftSide] || m.AutoRisk[RightSide] {
		t.Error("Risiko-Automatik is wrong")
	}
	m = at(LeftSide, 1)
	m.AutoRisk[LeftSide] = true
	for range 3 {
		m.rng = New(uint64(m.T + 1)).rng
	}
	until(t, m, func() bool { return m.Phase == Pay })
	if p := m.Prize(); p.Money != 0 || p.Games > 3 {
		t.Errorf("the Risiko-Automatik stopped at %+v", p)
	}
	m = at(LeftSide, 4)
	m.AutoRisk[LeftSide], m.Played = true, 3
	until(t, m, func() bool { return m.Phase == Pay })
	if m.Level != 4 {
		t.Error("the Risiko-Automatik must rest in special games")
	}
}

func TestLampsShowTheDraw(t *testing.T) {
	for is, ends := range map[int][]int{drawYellow: {1, 2, 3, 4, 5}, drawRed: {5, 6, 7, 8, 9, 10}, drawHoney: {0, 1, 2, 3, 4, 5, 6, 7}} {
		for _, end := range ends {
			m := New(1)
			m.Phase, m.DrawIs, m.DrawEnd, m.Side = Draw, is, end, LeftSide
			m.T = DrawTicks + 10
			l := m.Lamps()
			lit := 0
			row := l.Ladder[LeftSide][:]
			if is == drawHoney {
				row = l.Honey[:]
			}
			for _, v := range row {
				if v > 0 {
					lit++
				}
			}
			if lit != 1 || row[end] != 1 {
				t.Errorf("draw %d ends at %d but shows %v", is, end, row)
			}
		}
	}
}

func TestSavedAndDamaged(t *testing.T) {
	m := New(4)
	m.Insert(500)
	m.Press(Start)
	for range 700 {
		raw, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		n := &Machine{}
		if err := json.Unmarshal(raw, n); err != nil {
			t.Fatal(err)
		}
		before := n.Phase
		n.Seed(1)
		n.Mend()
		if n.Phase != before {
			t.Fatalf("a good machine in phase %d was mended away", before)
		}
		m.Step()
	}
	for _, bad := range []string{`{"Phase":99}`, `{"Level":50,"Phase":8}`, `{"Side":7}`, `{"Phase":7,"DrawEnd":40}`, `{"Credit":-5}`,
		`{"Phase":4,"Wheels":[{"Turning":true,"Stopping":true,"Target":1e18},{},{}]}`} {
		n := &Machine{}
		if err := json.Unmarshal([]byte(bad), n); err != nil {
			t.Fatal(err)
		}
		n.Seed(1)
		n.Mend()
		for range 2000 {
			n.Step()
			n.Lamps()
		}
	}
}

// A disc stands soon after its Stop is pressed, also when that was too early,
// and every stop is as likely, whenever it is pressed.
func TestStopStopsAtOnce(t *testing.T) {
	for _, c := range []struct {
		disc int
		b    Button
		at   Phase
	}{{Right, StopAll, SpinRight}, {Middle, StopHalf, SpinMiddle}, {Right, StopAll, SpinLeft}, {Right, StopAll, Again}, {Middle, StopHalf, SpinRight}, {Middle, StopHalf, SpinLeft}} {
		var seen [Stops]int
		const n = 6000
		for i := range n {
			m := New(uint64(i))
			m.Insert(100)
			m.Press(Start)
			for m.Phase != c.at {
				m.Step()
			}
			m.Press(c.b)
			turn := SpinRight
			if c.disc == Middle {
				turn = SpinMiddle
			}
			for m.Phase != turn {
				m.Step()
			}
			ticks := 0
			last := Speed
			for m.Wheels[c.disc].Turning {
				from := m.Wheels[c.disc].Pos
				early := m.Early[c.disc] // it may skip ahead in this step
				m.Step()
				ticks++
				if v := m.Wheels[c.disc].Pos - from; m.Wheels[c.disc].Turning && !early {
					if v > last+1e-9 {
						t.Fatalf("disc %d speeds up from %.3f to %.3f", c.disc, last, v)
					}
					last = v
				}
			}
			if ticks > 36 {
				t.Fatalf("disc %d, pressed in phase %d: stands after %d ticks", c.disc, c.at, ticks)
			}
			seen[m.Wheels[c.disc].Stop()]++
		}
		for s, k := range seen {
			if k < n/Stops*8/10 || k > n/Stops*12/10 {
				t.Errorf("disc %d, phase %d: stop %d came %d times of %d", c.disc, c.at, s, k, n)
			}
		}
	}
}

// Pressing on when a ladder has ended must not switch an automatic.
func TestOnePressTooManyOnTheLadder(t *testing.T) {
	ends := map[bool]int{}
	for seed := range uint64(300) {
		m := New(seed)
		m.Insert(500)
		m.Press(Start)
		for range 4000 {
			if m.Phase == Risk || m.Phase == Flip {
				b := RiskLeft
				if m.Side == RightSide {
					b = RiskRight
				}
				for m.Phase == Risk || m.Phase == Flip {
					if seed%2 == 0 || m.PrizeLit() { // some lose at once, some climb to the top
						m.Press(b)
					}
					for _, e := range m.Step() {
						if e.Kind == EvLost || e.Kind == EvTaken {
							ends[e.Kind == EvLost]++
						}
					}
				}
				for m.Phase > SpinMiddle { // and on, until the next game or none
					for x := range NumButtons {
						m.Press(x)
					}
					m.Step()
				}
				if m.AutoStart || m.AutoRisk[0] || m.AutoRisk[1] {
					t.Fatalf("seed %d: an automatic went on after the ladder", seed)
				}
				break
			}
			m.Step()
		}
	}
	if len(ends) < 2 {
		t.Errorf("only one kind of end was seen: %v", ends)
	}
}

// Risiko takes what is lit, and says how far off the press was.
func TestTheLightDecides(t *testing.T) {
	before, dark := 99, 0
	for level := 1; level < len(Ladders[LeftSide])-1; level++ {
		on := 0
		const turn = 2 * BlinkTicks
		for tick := range 6 * turn {
			m := at(LeftSide, level)
			m.T = tick
			l := m.Lamps()
			lit := l.Ladder[LeftSide][level+1] == 1
			if lit == (l.Ladder[LeftSide][0] == 1) {
				t.Fatalf("step %d, tick %d: exactly one of the two must be lit", level, tick)
			}
			m.Press(RiskLeft)
			if m.Climb != lit || lit != (m.Off == 0) {
				t.Fatalf("step %d, tick %d: lit %v, climbs %v, off %d", level, tick, lit, m.Climb, m.Off)
			}
			if lit {
				on++
				continue
			}
			// Pressed that much later or earlier, it would have been in time,
			// and a tick less would not have done.
			n := at(LeftSide, level)
			n.T = tick - m.Off
			if !n.PrizeLit() {
				t.Fatalf("step %d, tick %d: %d ticks off is wrong", level, tick, m.Off)
			}
			n.T += max(-1, min(1, m.Off))
			if n.PrizeLit() {
				t.Fatalf("step %d, tick %d: less than %d ticks off", level, tick, m.Off)
			}
		}
		on /= 6 // turns
		if on > before || on < 5 {
			t.Errorf("step %d is lit for %d ticks, the one below for %d", level, on, before)
		}
		if off := turn - on; off < dark {
			t.Errorf("step %d: 00 is lit for %d ticks, one below for %d", level, off, dark)
		} else {
			dark = off
		}
		before = on
	}
	// Before the lights run, a press does nothing.
	m := at(LeftSide, 2)
	m.T = -5
	m.Press(RiskLeft)
	if m.Phase != Risk {
		t.Error("a press before the lights counted")
	}
}

// steady is a person who knows the rhythm and is off by sd seconds, more or less.
func steady(sd float64, seed uint64) player {
	r := rand.New(rand.NewPCG(seed, 5))
	last, when := -1, 0
	return func(m *Machine) {
		if m.Phase != Risk {
			return
		}
		if last != m.Stats.RiskN { // aim at the middle of the second light
			last = m.Stats.RiskN
			mid := 3*BlinkTicks + 0.5*float64(m.LitTicks())
			when = int(max(1, mid+r.NormFloat64()*sd*60))
		}
		if m.T == when {
			m.Press(RiskLeft + Button(m.Side)*4)
		}
	}
}

// From the first step to the top: hard, but it can be done.
func TestClimbingToTheTop(t *testing.T) {
	for _, c := range []struct{ sd, lo, hi float64 }{{0.02, 0.6, 1}, {0.04, 0.15, 0.4}, {0.07, 0, 0.1}} {
		p, top := steady(c.sd, 3), 0
		const n = 4000
		for i := range n {
			m := at(LeftSide, 1)
			m.Seed(uint64(i))
			m.T = 0
			for m.Phase == Risk || m.Phase == Flip {
				p(m)
				m.Step()
			}
			if m.Level == len(Ladders[LeftSide])-1 {
				top++
			}
			p(&Machine{Phase: Risk, Stats: Stats{RiskN: -i - 2}}) // forget the last climb
		}
		share := float64(top) / n
		t.Logf("off by %.2f s: %.1f%% of climbs reach the top", c.sd, 100*share)
		if share < c.lo || share > c.hi {
			t.Errorf("off by %.2f s: %.1f%% reach the top", c.sd, 100*share)
		}
	}
}

// The notes keep the beat of the recording on every step, whatever the lights do.
func TestTheBeatNeverChanges(t *testing.T) {
	for _, side := range []Side{LeftSide, RightSide} {
		for level := 1; level < len(Ladders[side])-1; level++ {
			m := at(side, level)
			m.T = -1
			for tick := range 230 {
				got := -1
				for _, e := range m.Step() {
					if e.Kind == EvOffer {
						got = e.N
					}
				}
				want := -1
				if tick%BlinkTicks == 0 {
					want = tick / BlinkTicks % 2
				}
				if got != want {
					t.Fatalf("side %d, step %d, tick %d: note %d, want %d", side, level, tick, got, want)
				}
				if got == 1 && !m.PrizeLit() || got == 0 && m.PrizeLit() {
					t.Fatalf("side %d, step %d: the light doesn't come with its note", side, level)
				}
			}
		}
	}
}
