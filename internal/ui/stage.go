package ui

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/disc83/internal/machine"
	"github.com/vanvonvan/disc83/internal/store"
)

// Stages are the screens the picture tool can show.
var Stages = []string{"first", "spin", "again", "risk", "half", "suns", "honey", "series", "lost", "broke", "full", "menu", "rules", "rules-ladder", "rules-german", "settings", "keys"}

func stand(m *machine.Machine, l, mid, r int) {
	for d, s := range []int{l, mid, r} {
		m.Wheels[d] = machine.Wheel{Pos: float64((machine.Stops - s) % machine.Stops)}
	}
	m.Result = machine.Judge(l, mid, r, m.Played)
}

// Stage sets up a screen by name.
func stage(name string) (*App, error) {
	st := store.Fresh("")
	a := newApp(st, nil)
	m := a.m
	m.Seed(5)
	st.Purse = 1460
	m.Credit = 390
	m.Stats = machine.Stats{Games: 41, Series: 2, BestSeries: 12}
	on := func(phase machine.Phase, t int) { m.Phase, m.T, m.GameT = phase, t, 500 }
	switch name {
	case "first":
		st.Purse, m.Credit, m.Stats = store.Pocket, 0, machine.Stats{}
	case "spin":
		m.Press(machine.Start)
		for range 40 {
			m.Step()
		}
	case "again":
		stand(m, 1, 0, 0)
		m.Result = machine.Result{}
		m.Wheels[1] = machine.Wheel{Pos: 3.4, Turning: true}
		m.Wheels[2] = machine.Wheel{Pos: 7.7, Turning: true}
		on(machine.Again, 20)
	case "risk":
		stand(m, 0, 0, 0)
		m.Side, m.Level, m.Shown = machine.RightSide, 3, true
		on(machine.Risk, 70)
		a.last = "A win of 0.40 DM: the lights draw for more."
	case "half":
		stand(m, 3, 4, 9)
		a.aim = "In time: 0.12 s after the light."
		m.Side, m.Level, m.Shown = machine.LeftSide, 8, true
		on(machine.Risk, 30)
		a.last = "SUNS! The lights draw your special games."
	case "suns":
		stand(m, 7, 4, 9)
		m.Side, m.DrawIs, m.DrawEnd = machine.LeftSide, 1, 7
		on(machine.Draw, 55)
		a.last = "SUNS! The lights draw your special games."
	case "honey":
		stand(m, 7, 4, 1)
		m.DrawIs, m.DrawEnd = 2, 3
		on(machine.Draw, 150)
		a.last = "SUNS WITH TWO DISCS! At least 10 special games."
	case "series":
		m.Games, m.Played = 13, 13
		stand(m, 3, 0, 9)
		m.Wheels[1] = machine.Wheel{Pos: 5.2, Turning: true}
		m.Result = machine.Result{}
		on(machine.SpinMiddle, 30)
	case "lost":
		stand(m, 0, 0, 0)
		m.Side, m.Shown = machine.RightSide, true
		on(machine.Pay, 5)
		a.last, a.aim = "Lost it.", "0.12 seconds too late."
	case "broke":
		st.Purse, m.Credit = 10, 10
	case "full":
		st.Purse, m.Credit, m.Games, m.Tray = 123450, 9990, 110, 5000
		m.AutoStart, m.AutoRisk = true, [2]bool{true, true}
		a.say("The machine is full: it holds 100 DM.", 150)
	case "menu":
		a.open(pageMain)
	case "rules":
		a.open(pageRules)
	case "rules-ladder":
		a.open(pageRules)
		a.menu.at = 3
	case "rules-german":
		a.open(pageRules)
		a.menu.at = len(rulesBook) - 1
	case "settings":
		a.open(pageSettings)
	case "keys":
		a.open(pageKeys)
	default:
		return nil, fmt.Errorf("there is no screen called %q", name)
	}
	a.shown = float64(st.Purse)
	a.v.settle(m)
	return a, nil
}

// Stage draws a screen by name into dst.
func Stage(name string, dst *ebiten.Image) error {
	a, err := stage(name)
	if err != nil {
		return err
	}
	a.Draw(dst)
	return nil
}

// StageDrawer gives a function that draws a screen again and again, for timing.
func StageDrawer(name string, w, h int) (func(dst *ebiten.Image), error) {
	a, err := stage(name)
	if err != nil {
		return nil, err
	}
	return a.Draw, nil
}

// PaintArt paints the icon and the banner from the real machine.
func PaintArt(kind string, dst *ebiten.Image) {
	a, _ := stage("suns")
	b := dst.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	switch kind {
	case "icon":
		img := ebiten.NewImage(b.Dx(), b.Dy())
		k := 2.4 * w / 1024
		a.v.resize(k)
		a.v.settle(a.m)
		a.v.draw(img, a.m, w/2-(746-mx0)*k, h/2-(363-my0)*k)
		p := pen{dst, 0, 0, w / 1024}
		p.fill(p.round(100, 100, 824, 824, 186), hex(0xffffff))
		dst.DrawImage(img, &ebiten.DrawImageOptions{Blend: ebiten.BlendSourceAtop})
		p.stroke(p.round(106, 106, 812, 812, 180), 12, hex(0xd9b85f))
	default:
		wall := ebiten.NewImage(b.Dx(), b.Dy())
		wall.DrawRectShader(b.Dx(), b.Dy(), wallShader, &ebiten.DrawRectShaderOptions{Uniforms: map[string]any{
			"Size": []float32{float32(w), float32(h)}, "Light": []float32{float32(w) * 0.25, float32(h) * 0.5}, "Unit": float32(h / 700)}})
		dst.DrawImage(wall, nil)
		k := w * 0.50 / mw
		a.v.resize(k)
		a.v.settle(a.m)
		a.v.draw(dst, a.m, w*0.47, h/2-(440-my0)*k)
		p := pen{dst, 0, 0, 1}
		p.words("Disc ’83", w*0.235, h*0.42, min(h*0.17, w*0.066), fat, hex(0xf2c14a), 0, 1)
		p.words("Three discs, two ladders, one more risk", w*0.235, h*0.60, min(h*0.046, w*0.0172), bold, cream, 0, 1)
	}
}
