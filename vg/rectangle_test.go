package vg

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestRectangleDrawStrokeWithOffset(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 20, 20))
	red := color.RGBA{R: 255, A: 255}
	p := NewPainter(im)
	p.x0 = 3
	p.y0 = 4
	p.currentColor = red

	Rectangle{X: 2, Y: 1, W: 5, H: 4, LineWidth: 1}.Draw(p)

	// Expected outer bounds: x in [5, 10], y in [5, 9] (inclusive, since W+1=6, H+1=5).
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			inOuter := x >= 5 && x <= 10 && y >= 5 && y <= 9
			inInner := x >= 6 && x <= 9 && y >= 6 && y <= 8
			wantRed := inOuter && !inInner
			got := im.RGBAAt(x, y)
			if wantRed && got != red {
				t.Fatalf("pixel (%d,%d): got %v, want %v", x, y, got, red)
			}
			if !wantRed && got != (color.RGBA{}) {
				t.Fatalf("pixel (%d,%d): got %v, want transparent", x, y, got)
			}
		}
	}
}

func TestRectangleDrawFillAndThickStroke(t *testing.T) {
	blue := color.RGBA{B: 255, A: 255}

	// Filled rectangle respects offset and W+1/H+1 size.
	imFill := image.NewRGBA(image.Rect(0, 0, 12, 12))
	pf := NewPainter(imFill)
	pf.x0 = 1
	pf.y0 = 2
	pf.currentColor = blue
	Rectangle{X: 2, Y: 1, W: 3, H: 2, Fill: true}.Draw(pf)
	for y := 0; y < 12; y++ {
		for x := 0; x < 12; x++ {
			want := x >= 3 && x <= 6 && y >= 3 && y <= 5
			got := imFill.RGBAAt(x, y)
			if want && got != blue {
				t.Fatalf("fill (%d,%d): got %v, want %v", x, y, got, blue)
			}
			if !want && got != (color.RGBA{}) {
				t.Fatalf("fill (%d,%d): got %v, want transparent", x, y, got)
			}
		}
	}

	// Thick stroke where 2*LineWidth >= W+1 must not invert innerRect and punch a hole.
	imThick := image.NewRGBA(image.Rect(0, 0, 10, 10))
	pt := NewPainter(imThick)
	pt.currentColor = blue
	Rectangle{X: 1, Y: 1, W: 4, H: 4, LineWidth: 3}.Draw(pt)
	for y := 1; y <= 5; y++ {
		for x := 1; x <= 5; x++ {
			if got := imThick.RGBAAt(x, y); got != blue {
				t.Fatalf("thick stroke (%d,%d): got %v, want solid %v", x, y, got, blue)
			}
		}
	}

	// Zero LineWidth without Fill draws nothing.
	imZero := image.NewRGBA(image.Rect(0, 0, 10, 10))
	pz := NewPainter(imZero)
	pz.currentColor = blue
	Rectangle{X: 1, Y: 1, W: 4, H: 4, LineWidth: 0}.Draw(pz)
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			if got := imZero.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("zero linewidth (%d,%d): got %v, want transparent", x, y, got)
			}
		}
	}
}

func TestSvgRectangleUsesRectElement(t *testing.T) {
	s := NewSvg(100, 100)
	s.Color(color.RGBA{R: 255, A: 255})
	s.Rectangle(Rectangle{X: 10, Y: 20, W: 30, H: 40, LineWidth: 1, Fill: true})
	s.Paint()
	out := string(s.Bytes())
	if !strings.Contains(out, "<rect x='10' y='20' width='30' height='40'") {
		t.Fatalf("expected <rect> element, got:\n%s", out)
	}
	if strings.Contains(out, "<rectangle") {
		t.Fatalf("unexpected invalid <rectangle> element in:\n%s", out)
	}
}
