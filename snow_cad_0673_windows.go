//go:build windows

package main

import "image"

// Reserve a padded text rectangle only in white space. The original CAD
// contours, extensions, arrows and arcs stay untouched. A summed-area mask
// makes the collision test independent of the number of lines.
type snowCADLabelLayout0673 struct {
	f    *snowFigure
	w, h int
	ink  []int
	used []image.Rectangle
}

func snowCADNewLabelLayout0673(f *snowFigure) *snowCADLabelLayout0673 {
	w, h := f.img.Bounds().Dx(), f.img.Bounds().Dy()
	a := &snowCADLabelLayout0673{f: f, w: w, h: h, ink: make([]int, (w+1)*(h+1))}
	stride := w + 1
	for y := 0; y < h; y++ {
		row := 0
		for x := 0; x < w; x++ {
			p := f.img.RGBAAt(x, y)
			if p.R != 255 || p.G != 255 || p.B != 255 {
				row++
			}
			a.ink[(y+1)*stride+x+1] = a.ink[y*stride+x+1] + row
		}
	}
	return a
}

func (a *snowCADLabelLayout0673) free(r image.Rectangle) bool {
	if r.Min.X < 0 || r.Min.Y < 0 || r.Max.X > a.w || r.Max.Y > a.h {
		return false
	}
	s := a.w + 1
	if a.ink[r.Max.Y*s+r.Max.X]-a.ink[r.Min.Y*s+r.Max.X]-a.ink[r.Max.Y*s+r.Min.X]+a.ink[r.Min.Y*s+r.Min.X] != 0 {
		return false
	}
	for _, other := range a.used {
		if r.Overlaps(other) {
			return false
		}
	}
	return true
}

func (a *snowCADLabelLayout0673) place(x0, y0, size int, t string) bool {
	const pad = 6
	w := snowCaptionWidth(t, size) + 8
	h := snowPointSize(size) + 12
	if w+2*pad > a.w || h+2*pad > a.h {
		return false
	}
	box := func(x, y int) image.Rectangle { return image.Rect(x-pad, y-pad, x+w+pad, y+h+pad) }
	clamp := func(x, lo, hi int) int {
		if x < lo {
			return lo
		}
		if x > hi {
			return hi
		}
		return x
	}
	x0 = clamp(x0, pad, a.w-w-pad)
	y0 = clamp(y0, pad, a.h-h-pad)
	bx, by, best := 0, 0, int(^uint(0)>>1)
	try := func(x, y int) {
		dx, dy := x-x0, y-y0
		cost := dx*dx + dy*dy
		if cost >= best || !a.free(box(x, y)) {
			return
		}
		bx, by, best = x, y, cost
	}
	try(x0, y0)
	// First prefer the nearest free placement to the original CAD anchor.
	for dy := -160; dy <= 160; dy += 4 {
		for dx := -160; dx <= 160; dx += 4 {
			try(x0+dx, y0+dy)
		}
	}
	if best == int(^uint(0)>>1) {
		for y := pad; y <= a.h-h-pad; y += 4 {
			for x := pad; x <= a.w-w-pad; x += 4 {
				try(x, y)
			}
		}
	}
	if best == int(^uint(0)>>1) {
		return false
	}
	a.used = append(a.used, box(bx, by))
	a.f.text(bx, by, size, t, snowInk)
	return true
}
