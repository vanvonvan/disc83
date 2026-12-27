package ui

import (
	"bytes"
	_ "embed"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

//go:embed fonts/BowlbyOne-Regular.ttf
var bowlbyTTF []byte

//go:embed fonts/Antonio.ttf
var antonioTTF []byte

//go:embed fonts/Archivo.ttf
var archivoTTF []byte

type font int

const (
	fat    font = iota // the machine's own lettering, and headings
	narrow             // the numbers on the discs
	body
	bold
	numFonts
)

var fontSources = func() (out [numFonts]*text.GoTextFaceSource) {
	for i, raw := range [numFonts][]byte{bowlbyTTF, antonioTTF, archivoTTF, archivoTTF} {
		var err error
		if out[i], err = text.NewGoTextFaceSource(bytes.NewReader(raw)); err != nil {
			panic(err) // the fonts are part of the program
		}
	}
	return
}()

type align = text.Align

const (
	left   = text.AlignStart
	center = text.AlignCenter
	right  = text.AlignEnd
)

type faceKey struct {
	size float64
	f    font
}

var faces = map[faceKey]*text.GoTextFace{}

func face(size float64, f font) *text.GoTextFace {
	size = max(math.Round(size*2)/2, 1)
	k := faceKey{size, f}
	if fc, ok := faces[k]; ok {
		return fc
	}
	if len(faces) > 400 {
		clear(faces)
	}
	fc := &text.GoTextFace{Source: fontSources[f], Size: size}
	switch f {
	case narrow, bold:
		fc.SetVariation(text.MustParseTag("wght"), 700)
	case body:
		fc.SetVariation(text.MustParseTag("wght"), 450)
	}
	faces[k] = fc
	return fc
}

// drawText draws one line with its baseline at y. Sizes are in pixels.
func drawText(dst *ebiten.Image, s string, x, y, size float64, f font, a align, col color.Color) {
	if s == "" {
		return
	}
	fc := face(size, f)
	o := &text.DrawOptions{}
	o.PrimaryAlign = a
	o.GeoM.Translate(math.Round(x), math.Round(y-fc.Metrics().HAscent))
	o.ColorScale.ScaleWithColor(col)
	text.Draw(dst, strings.ReplaceAll(s, "'", "’"), fc, o)
}

func textWidth(s string, size float64, f font) float64 {
	return text.Advance(strings.ReplaceAll(s, "'", "’"), face(size, f))
}

// wrap breaks s into lines no wider than width.
func wrap(s string, size float64, f font, width float64) []string {
	var lines []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, w := range strings.FieldsFunc(para, func(r rune) bool { return r == ' ' }) {
			try := w
			if line != "" {
				try = line + " " + w
			}
			if line != "" && textWidth(try, size, f) > width {
				lines = append(lines, line)
				line = w
			} else {
				line = try
			}
		}
		lines = append(lines, line)
	}
	return lines
}
