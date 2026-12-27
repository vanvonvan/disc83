package ui

import (
	_ "embed"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

//go:embed wall.kage
var wallSrc []byte

//go:embed metal.kage
var metalSrc []byte

func mustShader(src []byte) *ebiten.Shader {
	s, err := ebiten.NewShader(src)
	if err != nil {
		panic(err) // the shaders are part of the program
	}
	return s
}

var (
	wallShader  = mustShader(wallSrc)
	metalShader = mustShader(metalSrc)
	white       = func() *ebiten.Image {
		img := ebiten.NewImage(3, 3)
		img.Fill(color.White)
		return img.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image)
	}()
)

type rgb = color.RGBA

func hex(v uint32) rgb { return rgb{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255} }

// fade makes a colour see-through.
func fade(c rgb, a float64) rgb {
	a = min(max(a, 0), 1)
	return rgb{R: uint8(float64(c.R) * a), G: uint8(float64(c.G) * a), B: uint8(float64(c.B) * a), A: uint8(float64(c.A) * a)}
}

func mix(a, b rgb, t float64) rgb {
	t = min(max(t, 0), 1)
	f := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return rgb{R: f(a.R, b.R), G: f(a.G, b.G), B: f(a.B, b.B), A: f(a.A, b.A)}
}

// pen draws in the machine's own units: those of the picture it was measured
// in. ox, oy is the unit at the image's corner, k the pixels per unit.
type pen struct {
	dst       *ebiten.Image
	ox, oy, k float64
}

func (p pen) at(x, y float64) (float32, float32) {
	return float32((x - p.ox) * p.k), float32((y - p.oy) * p.k)
}

type pt struct{ x, y float64 }

func (p pen) poly(pts ...pt) *vector.Path {
	var path vector.Path
	for i, q := range pts {
		x, y := p.at(q.x, q.y)
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Close()
	return &path
}

func (p pen) circle(x, y, r float64) *vector.Path {
	var path vector.Path
	px, py := p.at(x, y)
	path.Arc(px, py, float32(r*p.k), 0, 2*math.Pi, vector.Clockwise)
	path.Close()
	return &path
}

func (p pen) round(x, y, w, h, r float64) *vector.Path {
	var path vector.Path
	x0, y0 := p.at(x, y)
	x1, y1 := p.at(x+w, y+h)
	q := float32(min(r, w/2, h/2) * p.k)
	path.MoveTo(x0+q, y0)
	path.ArcTo(x1, y0, x1, y1, q)
	path.ArcTo(x1, y1, x0, y1, q)
	path.ArcTo(x0, y1, x0, y0, q)
	path.ArcTo(x0, y0, x1, y0, q)
	path.Close()
	return &path
}

// hexagon lies flat: its points are left and right. w and h are whole sizes.
func (p pen) hexagon(x, y, w, h float64) *vector.Path {
	c := h * 0.5 * 0.62
	a, b := w/2, h/2
	return p.poly(pt{x - a, y}, pt{x - a + c, y - b}, pt{x + a - c, y - b}, pt{x + a, y}, pt{x + a - c, y + b}, pt{x - a + c, y + b})
}

func (p pen) fill(path *vector.Path, c color.Color) {
	o := &vector.DrawPathOptions{AntiAlias: true}
	o.ColorScale.ScaleWithColor(c)
	vector.FillPath(p.dst, path, nil, o)
}

func (p pen) stroke(path *vector.Path, w float64, c color.Color) {
	o := &vector.DrawPathOptions{AntiAlias: true}
	o.ColorScale.ScaleWithColor(c)
	vector.StrokePath(p.dst, path, &vector.StrokeOptions{Width: float32(w * p.k), LineJoin: vector.LineJoinRound, LineCap: vector.LineCapRound}, o)
}

// shade fills a path with a colour running from a at (x0, y0) to b at (x1, y1).
func (p pen) shade(path *vector.Path, x0, y0 float64, a rgb, x1, y1 float64, b rgb) {
	mask := ebiten.NewImageWithOptions(p.dst.Bounds(), nil)
	defer mask.Deallocate()
	pen{mask, p.ox, p.oy, p.k}.fill(path, color.White)
	p.ramp(mask, x0, y0, a, x1, y1, b, nil, nil)
	p.dst.DrawImage(mask, nil)
}

// ramp paints a gradient over what is in mask, keeping its shape.
func (p pen) ramp(mask *ebiten.Image, x0, y0 float64, a rgb, x1, y1 float64, b rgb, sh *ebiten.Shader, un map[string]any) {
	ax, ay := p.at(x0, y0)
	bx, by := p.at(x1, y1)
	dx, dy := float64(bx-ax), float64(by-ay)
	n := math.Hypot(dx, dy)
	dx, dy = dx/n, dy/n
	const far = 9000
	v := func(t float64, side float64, c rgb) ebiten.Vertex {
		return ebiten.Vertex{DstX: float32(float64(ax) + dx*t - dy*side), DstY: float32(float64(ay) + dy*t + dx*side), SrcX: 1.5, SrcY: 1.5,
			ColorR: float32(c.R) / 255, ColorG: float32(c.G) / 255, ColorB: float32(c.B) / 255, ColorA: float32(c.A) / 255}
	}
	var vs []ebiten.Vertex
	for _, s := range []struct {
		t float64
		c rgb
	}{{-far, a}, {0, a}, {n, b}, {n + far, b}} {
		vs = append(vs, v(s.t, -far, s.c), v(s.t, far, s.c))
	}
	is := []uint16{0, 1, 2, 1, 2, 3, 2, 3, 4, 3, 4, 5, 4, 5, 6, 5, 6, 7}
	if sh != nil {
		mask.DrawTrianglesShader(vs, is, sh, &ebiten.DrawTrianglesShaderOptions{Uniforms: un, Blend: ebiten.BlendSourceIn})
		return
	}
	mask.DrawTriangles(vs, is, white, &ebiten.DrawTrianglesOptions{Blend: ebiten.BlendSourceIn, ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha})
}

// metal fills a path with brushed metal.
func (p pen) metal(path *vector.Path, x0, y0 float64, a rgb, x1, y1 float64, b rgb, upright bool) {
	mask := ebiten.NewImageWithOptions(p.dst.Bounds(), nil)
	defer mask.Deallocate()
	pen{mask, p.ox, p.oy, p.k}.fill(path, color.White)
	along := []float32{1, 0}
	if upright {
		along = []float32{0, 1}
	}
	p.ramp(mask, x0, y0, a, x1, y1, b, metalShader, map[string]any{"Along": along, "Unit": float32(p.k)})
	p.dst.DrawImage(mask, nil)
}

// soft draws what f paints, blurred over about r units.
func (p pen) soft(r, alpha float64, f func(q pen)) {
	b := p.dst.Bounds()
	step := max(r*p.k/2, 1)
	w, h := int(float64(b.Dx())/step)+4, int(float64(b.Dy())/step)+4
	small := ebiten.NewImage(w, h)
	defer small.Deallocate()
	f(pen{small, p.ox - 2*step/p.k, p.oy - 2*step/p.k, p.k / step})
	twice := ebiten.NewImage(w, h)
	defer twice.Deallocate()
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			o := &ebiten.DrawImageOptions{Blend: ebiten.BlendLighter}
			o.GeoM.Translate(float64(dx), float64(dy))
			o.ColorScale.ScaleAlpha([]float32{0.25, 0.125, 0.0625}[dx*dx+dy*dy])
			twice.DrawImage(small, o)
		}
	}
	o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	o.GeoM.Translate(-2, -2)
	o.GeoM.Scale(step, step)
	o.ColorScale.ScaleAlpha(float32(alpha))
	p.dst.DrawImage(twice, o)
}

// words draws a line centred on (x, y), turned by rot, squeezed by sx.
func (p pen) words(s string, x, y, size float64, f font, c color.Color, rot, sx float64) {
	fc := face(size*p.k, f)
	m := fc.Metrics()
	capH := m.CapHeight
	if capH == 0 {
		capH = size * p.k * 0.7
	}
	px, py := p.at(x, y)
	o := &text.DrawOptions{}
	o.PrimaryAlign = center
	o.GeoM.Translate(0, -m.HAscent+capH/2)
	o.GeoM.Scale(sx, 1)
	o.GeoM.Rotate(rot)
	o.GeoM.Translate(float64(px), float64(py))
	o.ColorScale.ScaleWithColor(c)
	o.Filter = ebiten.FilterLinear
	text.Draw(p.dst, s, fc, o)
}

// outlined draws words with an edge of width w.
func (p pen) outlined(s string, x, y, size float64, f font, c, edge color.Color, w, rot, sx float64) {
	for i := range 16 {
		sin, cos := math.Sincos(float64(i) * math.Pi / 8)
		p.words(s, x+cos*w, y+sin*w, size, f, edge, rot, sx)
	}
	p.words(s, x, y, size, f, c, rot, sx)
}

// block draws words as the thick, shadowed numbers of the ladders.
func (p pen) block(s string, x, y, size float64, c, edge, shadow color.Color, sx float64) {
	for i := 6; i >= 1; i-- {
		d := float64(i) * size * 0.017
		for j := range 8 {
			sin, cos := math.Sincos(float64(j) * math.Pi / 4)
			p.words(s, x+d+cos*size*0.03, y+d+sin*size*0.03, size, fat, shadow, 0, sx)
		}
	}
	p.outlined(s, x, y, size, fat, c, edge, size*0.035, 0, sx)
}

// rect fills a plain rectangle, quickly.
func (p pen) rect(x, y, w, h float64, c color.Color) {
	x0, y0 := p.at(x, y)
	vector.FillRect(p.dst, x0, y0, float32(w*p.k), float32(h*p.k), c, false)
}
