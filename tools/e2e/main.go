// Command e2e tests the finished program from the outside. It starts the real
// game without a window, plays it with the keys, listens to the notes it makes,
// looks at what it draws, quits, and checks what was saved. The display must
// be awake.
//
//	go run ./tools/e2e
package main

import (
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/vmhost"

	"github.com/vanvonvan/disc83/internal/machine"
	"github.com/vanvonvan/disc83/internal/store"
)

const width, height = 1280, 800

type host struct {
	game   *vmhost.GuestSession
	stream *vmhost.GuestAudioStream
	screen *ebiten.Image
	shots  int
	err    error
	rung   int // 0: a first start
}

func (h *host) wait(ticks int) { h.game.AdvanceTicks(ticks) }

func (h *host) key(k ebiten.Key) {
	h.game.PressKey(k)
	h.wait(2)
	h.game.ReleaseKey(k)
	h.wait(2)
}

// brightness draws a frame and measures how bright it is, 0 to 1.
func (h *host) brightness() (float64, error) {
	h.game.AdvanceFrame()
	if !h.game.WaitFrame() {
		return 0, fmt.Errorf("the game stopped: %w", h.game.Err())
	}
	if !h.game.CompositeFrame() {
		return 0, errors.New("the game drew nothing")
	}
	b := h.screen.Bounds()
	px := make([]byte, b.Dx()*b.Dy()*4)
	h.screen.ReadPixels(px)
	if dir := os.Getenv("E2E_FRAMES"); dir != "" {
		h.shots++
		img := &image.RGBA{Pix: px, Stride: b.Dx() * 4, Rect: b}
		if f, err := os.Create(filepath.Join(dir, fmt.Sprintf("e2e-%d.png", h.shots))); err == nil {
			png.Encode(f, img)
			f.Close()
		}
	}
	var sum float64
	for i := 0; i < len(px); i += 4 {
		sum += float64(px[i]) + float64(px[i+1]) + float64(px[i+2])
	}
	return sum / float64(len(px)/4) / 765, nil
}

// loudness plays on for a second of game time and measures its sound.
func (h *host) loudness() float64 { return h.loudFor(60) }

// loudFor plays on for ticks and measures the sound.
func (h *host) loudFor(ticks int) float64 {
	if h.stream == nil {
		return 0
	}
	buf := make([]byte, int(h.game.AudioSampleRate())/60*8)
	var sum float64
	var n int
	for range ticks {
		h.wait(1)
		got, err := h.stream.Read(buf)
		for i := 0; i+4 <= got; i += 4 {
			v := float64(math.Float32frombits(binary.LittleEndian.Uint32(buf[i:])))
			sum += v * v
			n++
		}
		if err != nil {
			break
		}
	}
	if n == 0 {
		return 0
	}
	return math.Sqrt(sum / float64(n))
}

// tone listens for ticks and says how strong each frequency is.
func (h *host) tone(ticks int, freqs []float64) []float64 {
	rate := float64(h.game.AudioSampleRate())
	buf := make([]byte, int(rate)/60*8)
	var x []float64
	for range ticks {
		h.wait(1)
		got, err := h.stream.Read(buf)
		for i := 0; i+8 <= got; i += 8 {
			x = append(x, float64(math.Float32frombits(binary.LittleEndian.Uint32(buf[i:]))))
		}
		if err != nil {
			break
		}
	}
	out := make([]float64, len(freqs))
	for k, f := range freqs {
		var re, im float64
		for i, v := range x {
			w := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(len(x)))
			s, c := math.Sincos(2 * math.Pi * f * float64(i) / rate)
			re += v * w * c
			im += v * w * s
		}
		out[k] = math.Hypot(re, im) / float64(max(len(x), 1))
	}
	return out
}

// rungs are the two notes of the first eight steps, measured on the machine.
var rungs = [][2]float64{{113, 133.8}, {126.4, 150.3}, {168.8, 200.7}, {225.6, 267.8}, {300.4, 357.8},
	{401.2, 535.8}, {507, 601}, {601, 715}}

func (h *host) play() error {
	scale := ebiten.Monitor().DeviceScaleFactor()
	h.screen = ebiten.NewImage(int(width*scale), int(height*scale))
	if err := h.game.SetOutsideScreen(h.screen); err != nil {
		return err
	}
	h.wait(2)
	for i := 0; h.stream == nil && i < 600; i++ {
		h.wait(1)
		time.Sleep(10 * time.Millisecond)
	}
	if h.stream == nil {
		return errors.New("the game made no sound stream")
	}
	lit, err := h.brightness()
	if err != nil {
		return err
	}
	if lit < 0.05 {
		return fmt.Errorf("the machine should be seen; brightness %.3f", lit)
	}
	if h.rung > 0 {
		// The saved machine offers this step. Listen for the third and fifth
		// harmonics, as the little speaker swallows the notes themselves. Only
		// a note that sounds has both; one alone may belong to a neighbour.
		var harmonics []float64
		for _, f := range rungs {
			harmonics = append(harmonics, 3*f[0], 5*f[0], 3*f[1], 5*f[1])
		}
		all := h.tone(120, harmonics)
		var got []float64
		for i := 0; i < len(all); i += 2 {
			got = append(got, min(all[i], all[i+1]))
		}
		weaker := min(got[h.rung*2-2], got[h.rung*2-1])
		for i, l := range got {
			// Two steps may share a note, as 7 and 8 do on the machine.
			f := rungs[i/2][i%2]
			mine := f == rungs[h.rung-1][0] || f == rungs[h.rung-1][1]
			if mine && l < 0.0005 || !mine && l > weaker/2 {
				return fmt.Errorf("step %d of the ladder: %.0f Hz at %.4f; all: %.4f", h.rung, harmonics[2*i]/3, l, got)
			}
		}
		h.key(ebiten.KeyF) // take it
		h.wait(60)
	} else {
		if l := h.loudFor(60); l > 0.002 {
			return fmt.Errorf("an empty machine should be silent; loudness %.4f", l)
		}
		h.key(ebiten.KeyDigit3) // 2 DM
		if l := h.loudFor(60); l < 0.002 {
			return fmt.Errorf("the coin wasn't heard; loudness %.4f", l)
		}
		h.key(ebiten.KeySpace)
		if l := h.loudFor(90); l < 0.002 {
			return fmt.Errorf("the discs weren't heard; loudness %.4f", l)
		}
		if _, err := h.brightness(); err != nil {
			return err
		}
		h.key(ebiten.KeyEscape)
		h.loudFor(60)
		if l := h.loudFor(60); l > 0.002 {
			return fmt.Errorf("the menu should stop the machine; loudness %.4f", l)
		}
		if _, err := h.brightness(); err != nil {
			return err
		}
	}
	h.key(ebiten.KeyM)
	h.game.PressKey(ebiten.KeyMetaLeft)
	h.key(ebiten.KeyQ)
	h.game.ReleaseKey(ebiten.KeyMetaLeft)
	// Ticks are only queued: stay until the game has gone.
	for range 200 {
		h.wait(1)
		h.game.AdvanceFrame()
		if !h.game.WaitFrame() {
			return nil
		}
	}
	return errors.New("the game doesn't quit")
}

func (h *host) Update() error {
	h.err = h.play()
	if err := h.game.Close(); h.err == nil {
		h.err = err
	}
	return ebiten.Termination
}
func (h *host) Draw(*ebiten.Image)         {}
func (h *host) Layout(w, l int) (int, int) { return w, l }

func run(rung int) error {
	dir, err := os.MkdirTemp("", "disc83") // short, because socket paths must be
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	ln, err := net.Listen("unix", filepath.Join(dir, "s"))
	if err != nil {
		return err
	}
	defer ln.Close()
	endpoint, err := vmhost.EndpointURLFromAddr(ln.Addr())
	if err != nil {
		return err
	}
	bin := filepath.Join(dir, "disc83")
	if out, err := exec.Command("go", "build", "-tags", "ebitenginevmguest", "-o", bin, ".").CombinedOutput(); err != nil {
		return fmt.Errorf("building the game: %w\n%s", err, out)
	}
	if rung > 0 {
		st := store.Fresh(filepath.Join(dir, "disc83.json"))
		st.Machine = &machine.Machine{Credit: 90, Phase: machine.Risk, Level: rung, Shown: true}
		if err := st.Save(); err != nil {
			return err
		}
	}
	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(), "EBITENGINE_VM_ENDPOINT="+endpoint, "DISC83_DATA="+dir)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	defer cmd.Process.Kill()

	if err := ln.(*net.UnixListener).SetDeadline(time.Now().Add(20 * time.Second)); err != nil {
		return err
	}
	conn, err := ln.Accept()
	if err != nil {
		return fmt.Errorf("the game didn't start: %w", err)
	}
	h := &host{rung: rung}
	h.game, err = vmhost.NewGuestSession(conn, &vmhost.NewGuestSessionOptions{
		IdleTimeout:   20 * time.Second,
		OnAudioStream: func(s *vmhost.GuestAudioStream) { h.stream = s },
	})
	if err != nil {
		return err
	}
	ebiten.SetWindowVisible(false)
	if err := ebiten.RunGame(h); err != nil {
		return err
	}
	if h.err != nil {
		return h.err
	}
	select {
	case err := <-ended:
		if err != nil {
			return fmt.Errorf("the game ended badly: %w", err)
		}
	case <-time.After(15 * time.Second):
		return errors.New("the game doesn't end")
	}
	s, err := store.Open(filepath.Join(dir, "disc83.json"))
	if err != nil {
		return err
	}
	if !s.Muted {
		return errors.New("the mute wasn't saved")
	}
	if rung == 0 && (s.Purse != store.Pocket-200 || s.Machine.Credit != 200) {
		return fmt.Errorf("what was saved is wrong: purse %d, credit %d", s.Purse, s.Machine.Credit)
	}
	if rung > 0 && s.Machine.Phase == machine.Risk {
		return errors.New("the win wasn't taken")
	}
	return nil
}

func main() {
	log.SetFlags(0)
	rung := flag.Int("rung", -1, "test only this step of the ladder (0: a first start)")
	flag.Parse()
	// The engine runs once in a process, so every start is a process of its own.
	if *rung >= 0 {
		if err := run(*rung); err != nil {
			log.Fatal("FAIL: ", err)
		}
		return
	}
	self, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	for r := range len(rungs) + 1 {
		if out, err := exec.Command(self, "-rung", fmt.Sprint(r)).CombinedOutput(); err != nil {
			log.Fatalf("start %d: %s", r, out)
		}
	}
	fmt.Println("ok: a first start, coin, discs, menu, mute, quit, saved; and each of the first eight steps of the ladder plays its own two notes")
}
