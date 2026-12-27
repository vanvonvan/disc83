package ui

import (
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// action is something the player does that can be given a key.
type action int

const (
	actRiskLeft action = iota // the five buttons, from left to right
	actStart
	actHalf
	actStop
	actRiskRight
	actPayout
	actCoin10
	actCoin1
	actCoin2
	actCoin5
	numActions
)

// actionIDs are how actions are saved.
var actionIDs = [numActions]string{"riskLeft", "start", "half", "stop", "riskRight", "payout", "coin10", "coin1", "coin2", "coin5"}

var actionLabels = [numActions]string{"Risiko, left ladder", "Start", "Middle Stop: half", "Right Stop: take it", "Risiko, right ladder",
	"Pay out the credit", "Insert 10 Pf", "Insert 1 DM", "Insert 2 DM", "Insert 5 DM"}

// Mouse buttons are named like keys, so either can do anything.
const (
	mouseLeft   = "MouseLeft"
	mouseRight  = "MouseRight"
	mouseMiddle = "MouseMiddle"
)

// binds holds two inputs for each action, by name; "" is none.
type binds [numActions][2]string

func defaultBinds() binds {
	return binds{
		actRiskLeft:  {"A", "ArrowLeft"},
		actStart:     {"Space", "S"},
		actHalf:      {"D", "ArrowDown"},
		actStop:      {"F", "ArrowUp"},
		actRiskRight: {"G", "ArrowRight"},
		actPayout:    {"P", ""},
		actCoin10:    {"Digit1", "Numpad1"},
		actCoin1:     {"Digit2", "Numpad2"},
		actCoin2:     {"Digit3", "Numpad3"},
		actCoin5:     {"Digit4", "Numpad4"},
	}
}

// reserved inputs always do the same thing (Escape, full screen, Enter, M
// for mute, the command key) and can't be given to an action.
func reserved(name string) bool {
	return name == "Escape" || name == "F11" || name == "Enter" || name == "NumpadEnter" || name == "M" || strings.HasPrefix(name, "Meta")
}

// validBind reports whether name is a key or mouse button the game knows.
func validBind(name string) bool {
	switch name {
	case mouseRight, mouseMiddle: // the left button points and clicks
		return true
	}
	var k ebiten.Key
	return k.UnmarshalText([]byte(name)) == nil && !reserved(name)
}

// loadBinds reads saved controls over the defaults, ignoring anything broken.
func loadBinds(saved map[string][]string) binds {
	b := defaultBinds()
	for a, id := range actionIDs {
		names, ok := saved[id]
		if !ok {
			continue
		}
		var got [2]string
		n := 0
		for _, name := range names {
			if n < 2 && validBind(name) {
				got[n] = name
				n++
			}
		}
		if n > 0 {
			b[a] = got
		}
	}
	// One input does one thing: later uses of a name lose it.
	seen := map[string]bool{}
	for a := range b {
		for s := range b[a] {
			if n := b[a][s]; n != "" {
				if seen[n] {
					b[a][s] = ""
				}
				seen[n] = true
			}
		}
	}
	for a := range b {
		if b[a][0] == "" && b[a][1] == "" {
			return defaultBinds() // an action without a key can't be used
		}
	}
	return b
}

func (b binds) save() map[string][]string {
	out := map[string][]string{}
	for a, id := range actionIDs {
		var names []string
		for _, n := range b[a] {
			if n != "" {
				names = append(names, n)
			}
		}
		out[id] = names
	}
	return out
}

// set gives name to slot s of action a. If another action had it, that one
// gets what a's slot had; it is refused if that would leave it without a key.
func (b *binds) set(a action, s int, name string) bool {
	old := b[a][s]
	if b[a][1-s] == name {
		b[a][0], b[a][1] = b[a][1], b[a][0]
		return true
	}
	for a2 := range b {
		for s2 := range b[a2] {
			if b[a2][s2] == name && action(a2) != a {
				if old == "" && b[a2][1-s2] == "" {
					return false
				}
				b[a2][s2] = old
			}
		}
	}
	b[a][s] = name
	return true
}

// clear empties a slot, unless it is the action's only input.
func (b *binds) clear(a action, s int) bool {
	if b[a][1-s] == "" {
		return false
	}
	b[a][s] = ""
	return true
}

// bindLabel is how an input is written for people.
func bindLabel(name string) string {
	switch name {
	case "":
		return "—"
	case mouseLeft:
		return "Left click"
	case mouseRight:
		return "Right click"
	case mouseMiddle:
		return "Middle click"
	case "ArrowUp":
		return "Up"
	case "ArrowDown":
		return "Down"
	case "ArrowLeft":
		return "Left"
	case "ArrowRight":
		return "Right"
	case "ShiftLeft", "ShiftRight":
		return "Shift"
	case "ControlLeft", "ControlRight":
		return "Ctrl"
	case "AltLeft", "AltRight":
		return "Alt"
	case "MetaLeft", "MetaRight":
		return "Cmd"
	case "Space":
		return "Space"
	}
	for _, p := range []string{"Digit", "Numpad"} {
		if strings.HasPrefix(name, p) && len(name) == len(p)+1 {
			if p == "Numpad" {
				return "Num " + name[len(p):]
			}
			return name[len(p):]
		}
	}
	return name
}

// label writes an action's inputs, such as "Left click or Space".
func (b binds) label(a action) string {
	var parts []string
	for _, n := range b[a] {
		if l := bindLabel(n); n != "" && (len(parts) == 0 || parts[0] != l) {
			parts = append(parts, l)
		}
	}
	return strings.Join(parts, " or ")
}

// short is the first input of an action, for the HUD.
func (b binds) short(a action) string {
	for _, n := range b[a] {
		if n != "" {
			return bindLabel(n)
		}
	}
	return "—"
}

func mouseButton(name string) (ebiten.MouseButton, bool) {
	switch name {
	case mouseLeft:
		return ebiten.MouseButtonLeft, true
	case mouseRight:
		return ebiten.MouseButtonRight, true
	case mouseMiddle:
		return ebiten.MouseButtonMiddle, true
	}
	return 0, false
}

func keyNamed(name string) (ebiten.Key, bool) {
	var k ebiten.Key
	if name == "" || k.UnmarshalText([]byte(name)) != nil {
		return 0, false
	}
	return k, true
}

// hit reports whether an input of a went down this tick.
func (b binds) hit(a action) bool {
	for _, n := range b[a] {
		if m, ok := mouseButton(n); ok && inpututil.IsMouseButtonJustPressed(m) {
			return true
		}
		if k, ok := keyNamed(n); ok && inpututil.IsKeyJustPressed(k) {
			return true
		}
	}
	return false
}

// justPressedNames lists the keys and mouse buttons that went down this tick.
func justPressedNames() []string {
	var out []string
	for _, k := range inpututil.AppendJustPressedKeys(nil) {
		if t, err := k.MarshalText(); err == nil {
			out = append(out, string(t))
		}
	}
	for _, n := range []string{mouseLeft, mouseRight, mouseMiddle} {
		if m, _ := mouseButton(n); inpututil.IsMouseButtonJustPressed(m) {
			out = append(out, n)
		}
	}
	return out
}
