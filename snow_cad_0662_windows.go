//go:build windows

package main

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
)

// CAD coordinates imported from the eleven final user DXFs. Curves are
// sampled in CAD coordinates, then uniformly scaled; dimension arrows and
// text anchors come from the original anonymous DIMENSION blocks.
//
//go:embed snow_cad_templates_0662.txt
var snowCADTemplateData string

func snowCADPaths(s string) [][]image.Point {
	const digits = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	var out [][]image.Point
	for _, p := range strings.Split(s, ";") {
		var pts []image.Point
		for i := 0; i+3 < len(p); i += 4 {
			n := func(j int) int { return strings.IndexByte(digits, p[j])*62 + strings.IndexByte(digits, p[j+1]) }
			pts = append(pts, image.Pt(n(i), n(i+2)))
		}
		if len(pts) > 1 {
			out = append(out, pts)
		}
	}
	return out
}
func snowCADTemplate(shape string) []string {
	for _, r := range strings.Split(snowCADTemplateData, "\n") {
		p := strings.Split(strings.TrimSpace(r), "|")
		if len(p) == 5 && p[0] == shape {
			return p
		}
	}
	return nil
}
func snowCADSlope(v snowInputSketch) (alpha, rise string) {
	if v.shape == "vault" || v.shape == "multi_vault" || v.shape == "dome" {
		return "", v.slope
	}
	if v.angle {
		alpha = v.slope
	} else {
		rise = v.slope
	}
	span, e := parseNumber(v.span)
	s, e2 := parseNumber(v.slope)
	if e != nil || e2 != nil || span <= 0 {
		return
	}
	run := span / 2
	if v.shape == "mono" {
		run = span
	}
	if v.angle {
		if math.Abs(s) < 90 {
			rise = decimalInput(run*math.Tan(s*math.Pi/180), 3)
		}
	} else {
		alpha = decimalInput(math.Atan2(s, run)*180/math.Pi, 3)
	}
	return
}
func snowCADLabel(v snowInputSketch, k string) string {
	alpha, rise := snowCADSlope(v)
	if v.report {
		alpha, rise = v.reportAlpha, v.reportRise
	}
	value := map[string]string{"H": v.height, "L": v.span, "D": v.span, "B": v.width, "α": alpha, "f": rise, "h": rise, "a": v.a, "hф": v.hf, "h₁ф": v.ff, "n": v.count}[k]
	if v.shape == "parapet" && k == "h" {
		value = v.hf
	}
	unit := " м"
	if k == "α" {
		unit = "°"
	}
	if k == "n" {
		unit = ""
	}
	if v.shape == "skylight" {
		if k == "h" {
			k = "f"
		}
		if k == "a" {
			k = "lф"
		}
		if k == "h₁ф" {
			k = "fф"
		}
	}
	return snowInputLabel(k+v.suffix, value, unit)
}
func snowCADImage(v snowInputSketch) ([]byte, error) {
	f, err := snowCADFigure0673(v)
	if err != nil {
		return nil, err
	}
	return f.png()
}

func snowCADFigure0673(v snowInputSketch) (*snowFigure, error) {
	p := snowCADTemplate(v.shape)
	if p == nil {
		return nil, fmt.Errorf("missing CAD template %s", v.shape)
	}
	f := newSnowFigure()
	width := 1400
	if v.shape == "skylight" {
		width = 1480
	}
	f.img = image.NewRGBA(image.Rect(0, 0, width, 780))
	draw.Draw(f.img, f.img.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	// Original mono CAD rises to the left. Reflect the entire diagram, but not the text.
	slope, _ := parseNumber(v.slope)
	mirror := v.shape == "mono" && slope >= 0
	point := func(a image.Point) image.Point {
		if mirror {
			a.X = 1400 - a.X
		}
		return a
	}
	paths := snowCADPaths(p[1])
	for _, path := range snowCADPaths(p[2]) {
		for j := 1; j < len(path); j++ {
			a, b := point(path[j-1]), point(path[j])
			f.line(a.X, a.Y, b.X, b.Y, snowDim)
		}
	}
	for i, path := range paths {
		kind := snowCADStrokeKind(v.shape, i)
		if kind == 1 {
			continue
		}
		for j := range path {
			path[j] = point(path[j])
		}
		if kind == 2 {
			snowCADDash(f, path)
			continue
		}
		for j := 1; j < len(path); j++ {
			a, b := path[j-1], path[j]
			f.line(a.X, a.Y, b.X, b.Y, snowDim)
		}
	}
	for _, tri := range snowCADPaths(p[3]) {
		if len(tri) != 3 {
			continue
		}
		a, b, c := point(tri[0]), point(tri[1]), point(tri[2])
		for j := 0; j <= 30; j++ {
			f.line(a.X+(b.X-a.X)*j/30, a.Y+(b.Y-a.Y)*j/30, c.X, c.Y, snowDim)
		}
	}
	// Draw visible outlines last so coincident extension lines cannot
	// overwrite the contour, particularly at the left wall and base.
	for i, path := range paths {
		if snowCADStrokeKind(v.shape, i) != 1 {
			continue
		}
		for j := 1; j < len(path); j++ {
			snowCADOutlineStroke(f, point(path[j-1]), point(path[j]))
		}
	}
	layout := snowCADNewLabelLayout0673(f)
	for _, l := range strings.Split(p[4], ";") {
		kv := strings.SplitN(l, ":", 2)
		if len(kv) != 2 {
			continue
		}
		var x, y int
		if _, e := fmt.Sscanf(kv[1], "%d,%d", &x, &y); e != nil {
			return nil, e
		}
		a := point(image.Pt(x, y))
		t := snowCADLabel(v, kv[0])
		x0 := a.X - snowCaptionWidth(t, 4)/2
		if v.shape == "skylight" && (kv[0] == "hф" || kv[0] == "h₁ф") {
			x0 = 1188
		}
		if !layout.place(x0, a.Y-19, 4, t) {
			return nil, fmt.Errorf("нет свободного места для подписи %s", t)
		}
	}
	return f, nil
}

// Small top overview, no dimensions: relative widths, levels and the gap.
func snowCADPairOverview(l, r snowInputSketch, gap string) ([]byte, error) {
	f := newSnowFigure()
	f.img = image.NewRGBA(image.Rect(0, 0, 1400, 235))
	draw.Draw(f.img, f.img.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	type roof struct {
		v                        snowInputSketch
		span, H, rise, a, hf, ff float64
	}
	load := func(v snowInputSketch) roof {
		n := func(s string, d float64) float64 {
			a, e := parseNumber(s)
			if e != nil {
				return d
			}
			return a
		}
		_, rise := snowCADSlope(v)
		return roof{v, math.Max(0.1, n(v.span, 18)), math.Max(.1, n(v.height, 8)), n(rise, 0), n(v.a, 0), math.Max(0, n(v.hf, 0)), math.Max(0, n(v.ff, 0))}
	}
	a, b := load(l), load(r)
	g, e := parseNumber(gap)
	if e != nil || g < 0 {
		g = 0
	}
	total := a.span + b.span + g
	high := math.Max(a.H+a.hf+a.ff, b.H+b.hf+b.ff)
	if high <= 0 {
		high = 1
	}
	px := func(x float64) int { return 65 + int(1270*x/total) }
	py := func(z float64) int { return 217 - int(145*z/high) }
	one := func(p roof, offset float64, label string) {
		type pt struct{ x, z float64 }
		edge := p.H - math.Abs(p.rise)
		q := []pt{{0, edge}, {p.span, edge}}
		switch p.v.shape {
		case "flat":
			q = []pt{{0, p.H}, {p.span, p.H}}
		case "mono":
			if p.rise >= 0 {
				q = []pt{{0, edge}, {p.span, p.H}}
			} else {
				q = []pt{{0, p.H}, {p.span, edge}}
			}
		case "gable":
			q = []pt{{0, edge}, {p.span / 2, p.H}, {p.span, edge}}
		case "vault":
			q = nil
			for j := 0; j <= 32; j++ {
				u := float64(j) / 32
				z := edge
				if p.rise > 0 {
					R := (p.span*p.span/4 + p.rise*p.rise) / (2 * p.rise)
					x := (u - .5) * p.span
					z = p.H - R + math.Sqrt(math.Max(0, R*R-x*x))
				}
				q = append(q, pt{p.span * u, z})
			}
		case "skylight":
			aw := math.Max(0, math.Min(p.a, p.span))
			u := (p.span - aw) / 2
			w := (p.span + aw) / 2
			z := p.H - math.Abs(p.rise)*aw/p.span
			q = []pt{{0, edge}, {u, z}, {u, z + p.hf}, {p.span / 2, z + p.hf + p.ff}, {w, z + p.hf}, {w, z}, {p.span, edge}}
		}
		for i := 1; i < len(q); i++ {
			f.line(px(offset+q[i-1].x), py(q[i-1].z), px(offset+q[i].x), py(q[i].z), snowInk)
		}
		f.line(px(offset), py(0), px(offset), py(q[0].z), snowInk)
		f.line(px(offset+p.span), py(0), px(offset+p.span), py(q[len(q)-1].z), snowInk)
		snowParapetCentered(f, px(offset+p.span/2), 9, 4, label)
	}
	one(a, 0, "Левый пролёт")
	one(b, a.span+g, "Правый пролёт")
	f.line(px(0), py(0), px(total), py(0), snowDim)
	return f.png()
}

// The model-space entity order in the imported DXFs is stable. These are
// the thin auxiliary entities and the two hidden ellipses, as verified
// against their original DXF lineweights and linetypes.
func snowCADStrokeKind(shape string, i int) int {
	switch shape {
	case "mono":
		if i == 8 {
			return 0
		}
	case "gable":
		if i == 12 {
			return 0
		}
	case "vault":
		if i == 6 || i == 7 {
			return 0
		}
	case "skylight":
		if i == 26 {
			return 0
		}
	case "multi_gable":
		if i == 22 {
			return 0
		}
	case "cone":
		if i == 5 {
			return 2
		}
		if i == 7 {
			return 0
		}
	case "dome":
		if i == 4 {
			return 2
		}
	}
	return 1
}

func snowCADDash(f *snowFigure, path []image.Point) {
	// Keep dash phase continuous along the sampled ellipse.
	const dash, gap = 20.0, 12.0
	phase := 0.0
	for j := 1; j < len(path); j++ {
		a, b := path[j-1], path[j]
		dx, dy := float64(b.X-a.X), float64(b.Y-a.Y)
		length := math.Hypot(dx, dy)
		if length == 0 {
			continue
		}
		at := func(s float64) image.Point {
			return image.Pt(a.X+int(math.Round(dx*s/length)), a.Y+int(math.Round(dy*s/length)))
		}
		for pos := 0.; pos < length-1e-8; {
			on := phase < dash
			left := dash + gap - phase
			if on {
				left = dash - phase
			}
			n := math.Min(left, length-pos)
			if on {
				p, q := at(pos), at(pos+n)
				f.line(p.X, p.Y, q.X, q.Y, snowInk)
			}
			pos += n
			phase += n
			if phase >= dash+gap-1e-8 {
				phase = 0
			}
		}
	}
}

func snowCADOutlineStroke(f *snowFigure, a, b image.Point) {
	// At the typical 0.34–0.4 screen scale, five source pixels preserve
	// a clearly heavier contour rather than a single-pixel dimension line.
	for dx := -2; dx <= 2; dx++ {
		for dy := -2; dy <= 2; dy++ {
			if dx*dx+dy*dy <= 5 {
				f.line(a.X+dx, a.Y+dy, b.X+dx, b.Y+dy, snowInk)
			}
		}
	}
}

// Reuse the same CAD illustration as the input tab, with the values of
// the calculation being displayed, not the potentially edited controls.
func snowResultCADImage0665(s SnowCalc) ([]byte, error) {
	v := snowInputSketch{shape: s.Shape, height: decimalInput(s.RoofHeight, 3), span: decimalInput(s.Span, 3), width: decimalInput(s.Width, 3), a: decimalInput(s.SkylightWidth, 3), hf: decimalInput(s.H, 3), ff: decimalInput(s.LanternRise, 3), count: fmt.Sprint(s.Count)}
	v.angle = s.SlopeMode != "height" && s.Shape != "vault" && s.Shape != "multi_vault" && s.Shape != "dome"
	if v.angle {
		v.slope = decimalInput(s.Angle, 3)
	} else {
		v.slope = decimalInput(s.Rise, 3)
	}
	return snowPreviewCAD(v)
}
