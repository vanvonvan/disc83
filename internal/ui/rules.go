package ui

import (
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// The rules in plain English. The machine itself speaks only German, as it did.
// Words in braces become the keys that are set now.

type entry struct{ title, text string }

type topic struct {
	name    string
	entries []entry
}

var rulesBook = []topic{
	{"In short", []entry{
		{"The aim", "Get three suns. They bring special games, and at least every second one of those pays 3 DM."},
		{"A game", "It costs 0.30 DM. Three discs turn and stop. If they match, you win."},
		{"After a win", "A ladder lights up. Take the win, or risk it to climb to a bigger one."},
		{"You do", "Put in a coin. Press Start {start}. Then watch the card on the left: it says what you can press now."},
		{"The money", "It is play money. If you never risk, the machine gives back about 90 of every 100 DM. Good timing on the ladders beats it."},
	}},
	{"A game, step by step", []entry{
		{"1. Start", "Press Start {start}. All three discs turn. While there is money in the machine, the next games start by themselves."},
		{"2. Left disc", "It stops first, by itself. Start lights up for about a second: press it to turn this disc once more. Do that unless it shows a sun."},
		{"3. Right disc", "It stops next. The right Stop {stop} stops it early."},
		{"4. Middle disc", "It stops last. The middle Stop {half} stops it early."},
		{"5. The result", "The machine shows what you won. If it can be risked, a ladder lights up."},
		{"Luck", "You can't aim a disc. Wherever you press Stop, every place is as likely."},
		{"Time", "A game lasts at least 15 seconds, as the law asked in 1983. Settings, Pace makes it quicker."},
	}},
	{"What wins", []entry{
		{"The windows", "The left and right discs have two windows each, an upper and a lower one. The middle disc has one. All five count."},
		{"Three equal", "The same amount left, middle and right wins that amount. Left and right, it may be in the upper or the lower window."},
		{"The middle sun", "It stands for any amount. So with the middle sun, two equal amounts left and right are enough."},
		{"Two chances", "If two amounts win at once, you get the higher one."},
		{"Sun alone", "The middle sun with nothing to match still counts as 0.30 DM."},
		{"Three suns", "Suns in both upper windows and in the middle: special games. See Three suns."},
	}},
	{"When a ladder lights up", []entry{
		{"0.60 to 2.40", "You win that amount. It lights up on its ladder, and you can take it or risk it."},
		{"0.30 and 0.40", "First comes a draw: lights run up the yellow part of a ladder. 0.30 draws on the left, 0.40 on the right. You get at least that amount, at best 3 or 5 special games."},
		{"Three suns", "The lights draw your special games on the red part of a ladder, or in the ring in the middle."},
		{"3 DM", "A win in a special game: 0.60 is paid at once, and 2.40 lights up on the left ladder."},
		{"Which ladder", "The left one has 0.30, 0.60, 1.20 and 2.40 DM, then 3 to 100 special games. The right one has 0.40, 0.80 and 1.60 DM, then 2 to 90 special games."},
		{"No ladder", "A win of 3 DM is paid at once if more than 9 special games are left, unless the middle sun helped. The top of a ladder is always paid at once."},
	}},
	{"Risk: climbing", []entry{
		{"The lights", "Your win stays lit. The next step up and 00 light up in turn. The next step comes with the higher note."},
		{"Climb", "Press the yellow Risiko button on that side while the next step is lit: {riskLeft} for the left ladder, {riskRight} for the right one. You climb one step."},
		{"Lose", "Press while 00 is lit, and the win is gone. The card says how much too early or too late you were."},
		{"Take it", "The right Stop {stop} takes the win. If you do nothing for four seconds, you get it too."},
		{"Take half", "From 5 special games on, the middle Stop {half} puts about half aside, once a game. Those are safe. With 25 you keep 13 and risk 12."},
		{"Higher up", "With each step the next one goes out sooner, and 00 is lit for longer. The beat of the notes stays the same."},
	}},
	{"Three suns", []entry{
		{"What to see", "A sun in the upper left, the middle and the upper right window. Now look at the two lower windows: how many show the small DISC sign?"},
		{"No sign", "A draw on the right ladder: 2, 5, 10, 20, 40 or 90 special games."},
		{"One sign", "A draw on the left ladder: 3, 6, 12, 25, 50 or 100 special games."},
		{"Two signs", "A draw in the ring in the middle: 10, 12, 20, 25, 40, 50, 90 or 100. Mostly it is 10 or 12."},
		{"And then", "You get 0.30 DM as well. You can risk the special games on the ladder, or take them."},
		{"13 or 17", "While the counter shows 13 or 17 special games, the middle sun alone is enough for a draw on the right ladder."},
	}},
	{"Special games", []entry{
		{"The counter", "The drum at the upper left shows how many you have. The red Serie sign is lit while they last."},
		{"What wins", "Any win with amounts pays 3 DM. So does a striped field on the middle disc, whatever the others show, and every second field is striped."},
		{"The price", "Each still costs 0.30 DM, and each takes one off the counter."},
		{"The last one", "It stays at 1 until you have won 3 DM at least once in this series."},
		{"More suns", "Three suns bring more special games on top. The counter ends at 110."},
	}},
	{"Automatics", []entry{
		{"Start", "The left disc turns again by itself, unless it shows a sun."},
		{"Risiko", "The machine risks money on that ladder by itself, until it has special games or has lost. Its chance is even each time. It rests during special games."},
		{"On", "Press Start {start} or Risiko {riskLeft} {riskRight} while only the middle disc turns. The button then glows faintly, and the card on the left says which are on."},
		{"Off", "Press the same button again while discs turn."},
	}},
	{"Coins and credit", []entry{
		{"Coins", "The machine takes 10 Pf, 1, 2 and 5 DM. 100 Pf are 1 DM. Click a coin or press {coin10} {coin1} {coin2} {coin5}."},
		{"Credit", "The red numbers at the upper right. Each game takes 0.30 DM from it, and wins are added."},
		{"Pay out", "The button under your coins, or {payout}, gives the credit back, between two games."},
		{"Full", "At 100 DM the machine pays 50 DM into the tray by itself."},
		{"No money", "When you are broke, you can fetch 20 DM more. The line “Since you came in” keeps an honest count."},
	}},
	{"German words", []entry{
		{"Sonderspiele", "Special games."},
		{"Serie", "A series: special games are running."},
		{"Münzspeicher", "Your credit."},
		{"Münzeinwurf", "Coin slot."},
		{"Ausspielung", "A draw: the lights choose what you get."},
		{"bei 13 oder 17", "With 13 or 17 special games left."},
		{"Risiko-Leiter", "Risk ladder."},
		{"Risiko 1:1", "Risk it: win or lose."},
		{"Spiel starten", "Start a game."},
		{"Teil-Gewinn-Übernahme", "Take a part of the win."},
		{"Volle Gewinn-Übernahme", "Take the whole win."},
		{"…-Automatik", "Automatic. Ein-/Ausschaltung: on and off."},
		{"Auszahlung", "Paying out."},
		{"Münzspiel", "Coin game."},
		{"Vorsicht Netzspannung!", "Careful, mains voltage! Unplug before opening."},
		{"The small print", "The rules, in German. They are what you read here."},
	}},
}

const (
	rulesW, rulesH = 900.0, 640.0
	rulesList      = 240.0 // width of the list of topics
	rulesTop       = 92.0
	rulesSize      = 15.0
	rulesLine      = 20.5
)

type ruleLine struct {
	x, y float64
	s    string
	f    font
	c    rgb
}

// setRules lays out a topic, in units from the corner of its column.
func setRules(t topic, b *binds) (lines []ruleLine, height float64) {
	keys := func(s string) string {
		for i, id := range actionIDs {
			s = strings.ReplaceAll(s, "{"+id+"}", "["+b.short(action(i))+"]")
		}
		return s
	}
	const w = rulesW - rulesList - 68
	titles, gap := 124.0, 9.0
	if t.name == "German words" {
		titles, gap = 210, 7
	}
	y := 0.0
	for _, e := range t.entries {
		lines = append(lines, ruleLine{0, y, e.title, bold, hex(0xffb35c)})
		for _, l := range wrap(keys(e.text), rulesSize*4, body, (w-titles)*4) {
			lines = append(lines, ruleLine{titles, y, l, body, cream})
			y += rulesLine
		}
		y += gap
	}
	return lines, y - gap
}

func (m *menu) drawRules(a *App, dst *ebiten.Image, b box, u float64) {
	p := pen{dst, 0, 0, 1}
	x := b.x + 34*u
	for i := range len(rulesBook) + 1 {
		name := "Back"
		y := b.y + b.h - 62*u
		if i < len(rulesBook) {
			name = rulesBook[i].name
			y = b.y + (rulesTop-20+float64(i)*43)*u
		}
		r := box{x - 10*u, y, (rulesList - 24) * u, 38 * u}
		m.rows = append(m.rows, r)
		if i == m.at {
			p.fill(p.round(r.x, r.y, r.w, r.h, 6*u), hex(0x5c3a24))
			p.stroke(p.round(r.x, r.y, r.w, r.h, 6*u), 1.2*u, hex(0xe6c678))
		}
		drawText(dst, name, x+2*u, y+25*u, 15.5*u, bold, left, cream)
	}
	if m.at < len(rulesBook) {
		m.topic = m.at
	}
	cx := x + rulesList*u
	p.rect(cx-20*u, b.y+(rulesTop-20)*u, max(1, 1.2*u), b.h-(rulesTop+4)*u, hex(0x5a4320))
	lines, _ := setRules(rulesBook[m.topic], &a.binds)
	for _, l := range lines {
		drawText(dst, l.s, cx+l.x*u, b.y+(rulesTop+l.y)*u, rulesSize*u, l.f, left, l.c)
	}
}
