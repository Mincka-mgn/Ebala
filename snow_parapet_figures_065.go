package main

import (
	"fmt"
	"image/color"
	"math"
)

func snowParapetDimension(name string, value float64) string {
	if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return name
	}
	return name + " = " + decimalInput(value, 2) + " м"
}
func snowParapetCentered(f *snowFigure, x, y, size int, t string) {
	w := snowCaptionWidth(t, size)
	x -= w / 2
	if x < 8 {
		x = 8
	}
	if x+w > 1392 {
		x = 1392 - w
	}
	if x < 8 {
		x = 8
	}
	f.text(x, y, size, t, snowInk)
}
func snowParapetTick(f *snowFigure, x, y int) { f.line(x-8, y+8, x+8, y-8, snowInk) }
func snowParapetDim(f *snowFigure, x1, x2, y int, t string) {
	f.line(x1, y, x2, y, snowDim)
	snowParapetTick(f, x1, y)
	snowParapetTick(f, x2, y)
	snowParapetCentered(f, (x1+x2)/2, y-48, 5, t)
}

// Shared engineering drawing: the parapet is at x=0, along the B edge.
// The roof is intentionally schematic; all labels are actual input values.
func snowParapetGeometryImage(s SnowCalc) ([]byte, error) {
	f := newSnowFigure()
	// Horizontal rectangular roof in oblique projection.
	aX, aY, bX, bY, cX, cY, dX, dY := 230, 300, 1030, 300, 1190, 150, 390, 150
	for _, e := range [][4]int{{aX, aY, bX, bY}, {bX, bY, cX, cY}, {cX, cY, dX, dY}, {dX, dY, aX, aY}, {aX, aY, aX, aY + 22}, {bX, bY, bX, bY + 22}, {cX, cY, cX, cY + 22}, {aX, aY + 22, bX, bY + 22}, {bX, bY + 22, cX, cY + 22}, {aX, aY, aX, aY - 100}, {dX, dY, dX, dY - 100}, {aX, aY - 100, dX, dY - 100}} {
		f.line(e[0], e[1], e[2], e[3], snowInk)
		f.line(e[0]+1, e[1], e[2]+1, e[3], snowInk)
	}
	// L along transport direction.
	f.line(aX, aY+25, aX, 401, snowDim)
	f.line(bX, bY+25, bX, 401, snowDim)
	snowParapetDim(f, aX, bX, 391, snowParapetDimension("L", s.Span))
	// B along the transverse edge.
	f.line(bX+4, bY+4, bX+69, bY+44, snowDim)
	f.line(cX+4, cY+4, cX+69, cY+44, snowDim)
	f.line(bX+57, bY+37, cX+57, cY+37, snowDim)
	snowParapetTick(f, bX+57, bY+37)
	snowParapetTick(f, cX+57, cY+37)
	snowParapetCentered(f, 1200, 225, 5, snowParapetDimension("B", s.Width))
	// h above the roof, not above ground.
	f.line(aX-7, aY-100, 130, aY-100, snowDim)
	f.line(aX-7, aY, 130, aY, snowDim)
	f.line(145, aY-100, 145, aY, snowDim)
	snowParapetTick(f, 145, aY-100)
	snowParapetTick(f, 145, aY)
	f.text(12, 148, 5, snowParapetDimension("h", s.H), snowInk)
	f.line(145, 190, 145, 200, snowDim)
	f.text(450, 70, 5, "Парапет", snowInk)
	f.line(445, 110, 350, 122, snowDim)
	// Direction of x, along L, makes the loaded edge unambiguous.
	f.line(380, 240, 910, 240, snowDim)
	f.line(396, 230, 380, 240, snowDim)
	f.line(396, 250, 380, 240, snowDim)
	snowParapetCentered(f, 650, 190, 5, "Снегоперенос")

	return f.png()
}

type snowParapetPlot struct {
	points    []snowProfilePoint
	x         []int
	span      float64
	distorted bool
}

// Exact coordinates and ordinates remain unchanged. For legibility only,
// stretch a very short zone horizontally; both lengths are dimensioned.
func snowParapetPlotLayout(s SnowCalc, c SnowCase) (snowParapetPlot, error) {
	if len(c.Intervals) == 0 {
		return snowParapetPlot{}, fmt.Errorf("нет участков эпюры")
	}
	pts, ok := snowParapetProfile(s, c)
	if !ok {
		for _, v := range c.Intervals {
			if len(pts) == 0 || pts[len(pts)-1].X != v.X1 || pts[len(pts)-1].Mu != v.Mu {
				pts = append(pts, snowProfilePoint{v.X1, v.Mu})
			}
			pts = append(pts, snowProfilePoint{v.X2, v.endMu()})
		}
	}
	// Coalesce round-off-only duplicates at the joint of the ramp and tail.
	clean := make([]snowProfilePoint, 0, len(pts))
	for _, v := range pts {
		if len(clean) > 0 && math.Abs(v.X-clean[len(clean)-1].X) < 1e-10 && math.Abs(v.Mu-clean[len(clean)-1].Mu) < 1e-10 {
			clean[len(clean)-1] = v
		} else {
			clean = append(clean, v)
		}
	}
	pts = clean
	if len(pts) < 2 || pts[len(pts)-1].X <= pts[0].X {
		return snowParapetPlot{}, fmt.Errorf("пустая эпюра")
	}
	l := pts[len(pts)-1].X - pts[0].X
	p := snowParapetPlot{points: pts, span: l}
	for _, v := range pts {
		p.x = append(p.x, 100+int(1200*(v.X-pts[0].X)/l))
	}
	if len(pts) == 3 {
		old := p.x[1]
		p.x[1] = int(math.Max(500, math.Min(900, float64(old))))
		p.distorted = p.x[1] != old
	}
	return p, nil
}
func snowParapetEpureImage(s SnowCalc, c SnowCase, factor float64, unit string, report ...bool) ([]byte, error) {
	p, err := snowParapetPlotLayout(s, c)
	if err != nil {
		return nil, err
	}
	f := newSnowFigure()
	base := 285
	peak := 0.0
	for _, v := range p.points {
		peak = math.Max(peak, v.Mu)
	}
	if peak <= 0 {
		peak = 1
	}
	yy := func(mu float64) int { return base - int(150*mu/peak) }
	f.axis(100, 1300, 100, base)
	// Parapet position in section, distinct from the load ordinates.
	f.line(89, base, 89, base-35, snowInk)
	f.line(89, base-35, 100, base-35, snowInk)
	for i := 1; i < len(p.points); i++ {
		a, b := p.points[i-1], p.points[i]
		x1, x2 := p.x[i-1], p.x[i]
		f.line(x1, yy(a.Mu), x2, yy(b.Mu), snowInk)
		f.line(x1, yy(a.Mu)+1, x2, yy(b.Mu)+1, snowInk)
		if x2 > x1 {
			n := int(math.Max(2, float64(x2-x1)/75))
			for j := 0; j <= n; j++ {
				t := float64(j) / float64(n)
				f.arrow(x1+int(t*float64(x2-x1)), yy(a.Mu+(b.Mu-a.Mu)*t), base)
			}
		}
	}
	num := func(v float64) string {
		if len(report) > 0 && report[0] {
			return word68Number(v*factor, 3)
		}
		return decimalInput(v*factor, 2)
	}
	load := func(mu float64) string {
		t := num(s.Q(mu)) + " (" + num(s.QDesign(mu))
		if s.ReducedApplicable() {
			t += "/" + num(s.QReduced(mu))
		}
		return t + ")"
	}
	colored := func(x, y int, mu float64) {
		write := func(t string, col color.RGBA) { f.text(x, y, 6, t, col); x += snowCaptionWidth(t, 6) }
		write(num(s.Q(mu)), snowInk)
		write(" (", snowInk)
		write(num(s.QDesign(mu)), color.RGBA{204, 43, 45, 255})
		if s.ReducedApplicable() {
			write("/", snowInk)
			write(num(s.QReduced(mu)), color.RGBA{10, 140, 58, 255})
		}
		write(")", snowInk)
	}
	coloredCentered := func(center, y int, mu float64) {
		w := snowCaptionWidth(load(mu), 6) + 16
		x := int(math.Max(8, math.Min(float64(1392-w), float64(center-w/2))))
		colored(x, y, mu)
	}
	dimension := snowParapetDimension
	if len(report) > 0 && report[0] {
		dimension = func(name string, value float64) string {
			if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
				return name
			}
			return name + " = " + word68Number(value, 3) + " м"
		}
	}
	first, last := p.points[0], p.points[len(p.points)-1]
	if len(p.points) == 2 && first.Mu == last.Mu {
		coloredCentered(700, 30, first.Mu)
		f.line(700, 82, 700, yy(first.Mu)-4, snowDim)
	} else {
		colored(70, 20, first.Mu)
		f.line(100, 72, 100, yy(first.Mu)-5, snowDim)
		j := len(p.points) - 1
		if len(p.points) == 3 && math.Abs(p.points[1].Mu-last.Mu) < 1e-10 {
			j = 1
		}
		center := p.x[j]
		if j == 1 && len(p.points) == 3 {
			center = (p.x[j] + 1300) / 2
		}
		if center > 1100 {
			center = 1100
		}
		coloredCentered(center, 20, p.points[j].Mu)
		f.line(center, 72, center, 95, snowDim)
		f.line(center, 95, p.x[j], 95, snowDim)
		f.line(p.x[j], 95, p.x[j], yy(p.points[j].Mu)-5, snowDim)
	}
	for _, x := range p.x {
		bottom := 400
		if x == 100 || x == 1300 {
			bottom = 409
		}
		f.line(x, base, x, bottom, snowDim)
	}
	if len(p.points) == 3 {
		b := p.points[1].X - first.X
		snowParapetDim(f, p.x[0], p.x[1], 342, dimension("b", b))
		snowParapetDim(f, p.x[1], p.x[2], 342, dimension("L−b", p.span-b))
	} else if first.Mu != last.Mu {
		snowParapetDim(f, 100, 1300, 342, dimension("b (на кровле)", p.span))
	}
	snowParapetDim(f, 100, 1300, 409, dimension("L", p.span))
	legend := "Sн (Sр), " + unit
	if s.ReducedApplicable() {
		legend = "Sн (Sр/Sпониж), " + unit
	}
	f.text(100, 425, 4, legend, snowInk)
	if p.distorted {
		snowParapetCentered(f, 1170, 425, 4, "Не в масштабе")
	}
	return f.png()
}
