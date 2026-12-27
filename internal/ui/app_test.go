package ui

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/disc83/internal/machine"
	"github.com/vanvonvan/disc83/internal/store"
)

func table() *App {
	a := newApp(store.Fresh(""), nil)
	a.l = plan(1360, 1000)
	return a
}

func (a *App) idle(n int) {
	for range n {
		a.step(&input{focused: true})
	}
}

func (a *App) hits(acts ...action) {
	in := &input{focused: true}
	for _, x := range acts {
		in.hit[x] = true
	}
	a.step(in)
}

func (a *App) clickAt(b box) {
	a.step(&input{focused: true, mx: b.x + b.w/2, my: b.y + b.h/2, click: true})
}

func worth(a *App) int {
	n := a.st.Purse + a.m.Credit + a.m.Tray
	for _, f := range a.fly {
		n += f.v
	}
	return n
}

func TestCoinsByKeyAndMouse(t *testing.T) {
	a := table()
	a.hits(actCoin1)
	a.clickAt(a.l.coin[3])
	if a.st.Purse != store.Pocket-600 || worth(a) != store.Pocket {
		t.Fatalf("purse %d, all %d", a.st.Purse, worth(a))
	}
	a.idle(flightTicks + 2)
	if a.m.Credit != 600 {
		t.Fatalf("credit %d", a.m.Credit)
	}
	// Pay out by mouse: the coins fall, then they are in the purse again.
	if a.m.Phase != machine.Idle {
		t.Skip("the machine started by itself")
	}
	a.clickAt(a.l.payout)
	a.idle(130)
	if a.st.Purse != store.Pocket || a.m.Credit != 0 {
		t.Errorf("after paying out: purse %d, credit %d", a.st.Purse, a.m.Credit)
	}
}

func TestFullMachineAndEmptyPurse(t *testing.T) {
	a := table()
	a.st.Purse = 50000
	for range 30 {
		a.hits(actCoin5)
	}
	if worth(a) != 50000 {
		t.Errorf("money went missing: %d", worth(a))
	}
	a.idle(40)
	if a.m.Credit > machine.MaxCredit {
		t.Errorf("credit %d", a.m.Credit)
	}
	b := table()
	b.st.Purse = 20
	b.hits(actCoin5)
	if b.st.Purse != 20 || len(b.fly) != 0 {
		t.Error("a coin that isn't there was thrown in")
	}
	if !b.broke() {
		t.Fatal("0.20 DM is broke")
	}
	b.step(&input{focused: true, confirm: true})
	if b.st.Purse != 20+store.Pocket || b.net() != 20-store.Pocket {
		t.Errorf("fetched: purse %d, net %d", b.st.Purse, b.net())
	}
}

func TestStartByMouseAndAway(t *testing.T) {
	a := table()
	a.m.Hold = true
	a.hits(actCoin1)
	a.idle(flightTicks + 2)
	b := buttonAt[machine.Start]
	x, y := a.l.mx+(b.x-mx0)*a.l.k, a.l.my+(b.y-my0)*a.l.k
	a.step(&input{focused: true, mx: x, my: y, click: true})
	if a.m.Phase == machine.Idle {
		a.idle(2)
	}
	if a.m.Phase == machine.Idle {
		t.Fatal("the start button does nothing")
	}
	at := a.m.T
	for range 100 {
		a.step(&input{})
	}
	if a.m.T != at {
		t.Error("the machine plays on while the player is elsewhere")
	}
}

func TestMenuStopsTheMachine(t *testing.T) {
	a := table()
	a.hits(actCoin5)
	a.hits(actStart)
	a.idle(60)
	a.hits(actStart)
	a.idle(5)
	a.step(&input{focused: true, back: true})
	if a.menu == nil {
		t.Fatal("no menu")
	}
	at, phase := a.m.T, a.m.Phase
	a.idle(200)
	if a.m.T != at || a.m.Phase != phase {
		t.Error("the machine plays on behind the menu")
	}
	a.step(&input{focused: true, back: true})
	if a.menu != nil {
		t.Error("Escape doesn't close the menu")
	}
}

func TestSettings(t *testing.T) {
	a := table()
	a.open(pageSettings)
	a.step(&input{focused: true, right: true})
	if a.st.Volume != 0.9 {
		t.Errorf("volume %v", a.st.Volume)
	}
	a.menu.at = 2
	a.step(&input{focused: true, confirm: true})
	if !a.m.Quick {
		t.Error("pace doesn't change")
	}
	for p := pageMain; p <= pageKeys; p++ {
		a.open(p)
		for i := 0; i < 5 && a.menu != nil; i++ {
			a.step(&input{focused: true, back: true})
		}
		if a.menu != nil {
			t.Errorf("page %d can't be left", p)
		}
	}
}

func TestKeys(t *testing.T) {
	a := table()
	a.open(pageKeys)
	a.menu.at = int(actStart) * 2
	a.step(&input{focused: true, confirm: true})
	a.step(&input{focused: true, pressed: []string{"M"}})
	if a.menu.waiting == nil || a.menu.msg == "" {
		t.Error("M is taken by the sound")
	}
	a.step(&input{focused: true, pressed: []string{"F"}})
	if a.binds[actStart][0] != "F" || a.binds[actStop][0] != "Space" {
		t.Errorf("not swapped: %v", a.binds)
	}
	if got := loadBinds(a.binds.save()); got != a.binds {
		t.Errorf("saved and loaded: %v", got)
	}
	// P is the only key for paying out: it can't be taken for an empty slot.
	a.binds[actStart][1] = ""
	if a.binds.set(actStart, 1, "P") {
		t.Error("paying out was left without a key")
	}
	a.menu.at = int(numActions) * 2
	a.step(&input{focused: true, confirm: true})
	if a.binds != defaultBinds() {
		t.Error("no way back to the first keys")
	}
}

// Play wildly for hours: no money may appear or vanish outside the machine's
// own wins and prices, and nothing may crash or get stuck.
func TestWildPlay(t *testing.T) {
	a := table()
	r := rand.New(rand.NewPCG(3, 4))
	a.m.Seed(9)
	a.m.Quick = true
	started, last := 0, 0
	for i := range 400000 {
		in := &input{focused: true}
		if r.IntN(12) == 0 {
			in.hit[r.IntN(int(numActions))] = true
		}
		if r.IntN(60) == 0 {
			in.mx, in.my, in.click = r.Float64()*1360, r.Float64()*1000, true
		}
		in.back = a.menu != nil
		in.confirm = a.menu == nil && r.IntN(50) == 0
		a.quit = false
		a.step(in)
		if a.m.Stats.Games != started {
			started, last = a.m.Stats.Games, i
		}
		if i-last > 60000 {
			t.Fatalf("stuck in phase %d", a.m.Phase)
		}
		if a.st.Purse < 0 || a.m.Credit < 0 || a.st.Purse%10 != 0 {
			t.Fatalf("purse %d, credit %d", a.st.Purse, a.m.Credit)
		}
		a.hint()
	}
	if started < 200 {
		t.Errorf("only %d games", started)
	}
}

func TestLayoutFits(t *testing.T) {
	for _, s := range [][2]float64{{900, 640}, {1000, 1000}, {1280, 720}, {1360, 1000}, {1920, 1080}, {3440, 1440}, {5120, 2160}, {640, 1100}} {
		l := plan(s[0], s[1])
		m := box{l.mx, l.my, mw * l.k, mh * l.k}
		all := []box{l.now, l.purse, m}
		for i, b := range all {
			if b.x < 0 || b.y < 0 || b.x+b.w > s[0]+1 || b.y+b.h > s[1]+1 {
				t.Errorf("%v: piece %d leaves the window: %+v", s, i, b)
			}
			for j, c := range all[:i] {
				if b.x < c.x+c.w-1 && c.x < b.x+b.w-1 && b.y < c.y+c.h-1 && c.y < b.y+b.h-1 {
					t.Errorf("%v: pieces %d and %d overlap", s, i, j)
				}
			}
		}
		if c := l.now; l.menu.y+l.menu.h > c.y && l.menu.x < c.x+c.w {
			t.Errorf("%v: the menu button is on a card", s)
		}
	}
}

func TestNamesAreKeys(t *testing.T) {
	for i, b := range defaultBinds() {
		for _, n := range b {
			var k ebiten.Key
			if n != "" && k.UnmarshalText([]byte(n)) != nil {
				t.Errorf("%s: no key %q", actionLabels[i], n)
			}
		}
	}
}

// Every page of the rules fits its card, names real keys, and says what the
// machine does.
func TestRules(t *testing.T) {
	b := defaultBinds()
	all := ""
	for _, tp := range rulesBook {
		lines, h := setRules(tp, &b)
		if rulesTop+h > rulesH-24 {
			t.Errorf("%s is too long: %.0f", tp.name, rulesTop+h)
		}
		for _, l := range lines {
			w := textWidth(l.s, rulesSize*4, l.f) / 4
			room := rulesW - rulesList - 68 - l.x
			if l.x == 0 { // a title has only its own column
				room = 118
				if tp.name == "German words" {
					room = 204
				}
			}
			if w > room {
				t.Errorf("%s: %q is %.0f wide, there is room for %.0f", tp.name, l.s, w, room)
			}
			if strings.ContainsAny(l.s, "{}") {
				t.Errorf("%s: no such key in %q", tp.name, l.s)
			}
			all += l.s + " "
		}
	}
	for s, l := range machine.Ladders {
		for _, p := range l[1:] {
			if n := fmt.Sprint(p.Games); p.Games > 0 && !strings.Contains(all, n) {
				t.Errorf("ladder %d: %s special games aren't in the rules", s, n)
			}
		}
	}
	a := table()
	a.open(pageRules)
	for range len(rulesBook) {
		a.step(&input{focused: true, down: true})
	}
	a.step(&input{focused: true, confirm: true}) // Back
	if a.menu.page != pageMain {
		t.Error("the rules can't be left")
	}
}
