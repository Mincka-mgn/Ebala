package main

import (
	"fmt"
	"math"
)

// Schematic only: the actual span of the central zone is supplied,
// never calculated from this illustrative curve.
func snowHangingGeometryImage(s SnowCalc) ([]byte, error) {
	f := newSnowFigure()
	l, b := s.Span, s.HangingWidth
	if !num(l) || !num(b) || l <= 0 || b <= 0 || b > l {
		l, b = 24, 16
	}
	const x0, x1, y0, base = 95, 1310, 118, 330
	x := func(z float64) int { return x0 + int(z/l*(x1-x0)) }
	y := func(z float64) int { u := 2*z/l - 1; return y0 + 88 - int(88*u*u) }
	for j := 0; j < 120; j++ {
		a, c := l*float64(j)/120, l*float64(j+1)/120
		f.line(x(a), y(a), x(c), y(c), snowInk)
	}
	f.line(x0, y(0), x0, base, snowInk)
	f.line(x1, y(l), x1, base, snowInk)
	a, c := (l-b)/2, (l+b)/2
	f.line(x(a), y(a), x(a), base, snowDim)
	f.line(x(c), y(c), x(c), base, snowDim)
	f.dim(x(a), x(c), 281, "b="+decimalInput(b, 3))
	f.dim(x0, x1, 365, "l="+decimalInput(l, 3))
	f.text(95, 19, 5, "Б.10. Висячее цилиндрическое покрытие", snowInk)
	f.text(95, 58, 4, "b — участок с местным уклоном до 20°", snowInk)
	f.text(95, 412, 4, "Условная схема; форма кривой не задаётся. Размеры, м.", snowInk)
	return f.png()
}

func snowHangingCaseImage(s SnowCalc, c SnowCase, factor float64, unit string) ([]byte, error) {
	f := newSnowFigure()
	if s.Span <= 0 || len(c.Intervals) == 0 {
		return nil, fmt.Errorf("Нет эпюры Б.10")
	}
	peak := s.MaxMu(c)
	if peak <= 0 {
		peak = 1
	}
	const x0, base = 85, 320
	x1 := 1310
	if c.PlanMask != nil {
		x1 = 820
	}
	x := func(z float64) int { return x0 + int(z/s.Span*float64(x1-x0)) }
	y := func(mu float64) int { return base - int(165*mu/peak) }
	f.text(85, 19, 5, c.Title, snowInk)
	f.text(85, 66, 4, fmt.Sprintf("μ₂=l/b=%s; ce=ct=1", decimalInput(s.Span/s.HangingWidth, 4)), snowInk)
	f.line(x0, base, x1, base, snowInk)
	for _, p := range c.Intervals {
		f.line(x(p.X1), y(p.Mu), x(p.X2), y(p.endMu()), snowLoad)
		f.line(x(p.X1), y(p.Mu), x(p.X1), base, snowLoad)
		f.line(x(p.X2), y(p.endMu()), x(p.X2), base, snowLoad)
		if p.Mu > 0 {
			n := int(math.Max(1, (p.X2-p.X1)/s.Span*30))
			for j := 0; j < n; j++ {
				z := p.X1 + (p.X2-p.X1)*(float64(j)+.5)/float64(n)
				f.arrow(x(z), y(p.muAt(z)), base)
			}
			f.text(x((p.X1+p.X2)/2)-40, y(p.Mu)-30, 4, decimalInput(p.Mu, 3), snowInk)
		}
	}
	f.dim(x0, x1, 382, "l="+decimalInput(s.Span, 3))
	if p := c.PlanMask; p != nil {
		const a, b, y0, y1 = 900, 1320, 145, 345
		px := func(z float64) int { return a + int(z/s.Span*(b-a)) }
		py := func(z float64) int { return y1 - int(z/s.Width*(y1-y0)) }
		for j := 0; j < 60; j++ {
			z := p.X1 + (p.X2-p.X1)*(float64(j)+.5)/60
			if snowHangingPlanMu(c, z, (p.Y1+p.Y2)/2) > 0 {
				f.line(px(z), py(p.Y1), px(z), py(p.Y2), snowDim)
			}
		}
		f.line(a, y0, b, y0, snowInk)
		f.line(b, y0, b, y1, snowInk)
		f.line(b, y1, a, y1, snowInk)
		f.line(a, y1, a, y0, snowInk)
		f.line(px(p.X1), py(p.Y1), px(p.X2), py(p.Y1), snowLoad)
		f.line(px(p.X2), py(p.Y1), px(p.X2), py(p.Y2), snowLoad)
		f.line(px(p.X2), py(p.Y2), px(p.X1), py(p.Y2), snowLoad)
		f.line(px(p.X1), py(p.Y2), px(p.X1), py(p.Y1), snowLoad)
		f.text(a, 112, 4, "План. Вне участка μ=0", snowInk)
		f.dim(a, b, 382, "l="+decimalInput(s.Span, 3))
	}
	f.text(85, 410, 4, "Sн,max="+decimalInput(s.Q(s.MaxMu(c))*factor, 3)+" "+unit+"; Sр,max="+decimalInput(s.QDesign(s.MaxMu(c))*factor, 3)+" "+unit, snowInk)
	return f.png()
}
