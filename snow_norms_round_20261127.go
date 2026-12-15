package main

import (
	"fmt"
	"math"
)

// Н-11: explicit angular limits and original B.11 variant.
// Boundary rays belong to the selected sector (closed interval).
type SnowSector struct {
	Start   float64 `json:"start_degrees"`
	End     float64 `json:"end_degrees"`
	Variant int     `json:"source_variant"`
}

func snowRoundFullCE(s SnowCalc) float64 {
	if !s.Exposed || snowTerrainC(s) || !s.JanuarySet || s.JanuaryTemp > -5 || s.Span <= 0 {
		return 1
	}
	return .85 + .00375*math.Min(40, math.Max(0, s.Span-60))
}

// Only a full, actually uniform distribution qualifies under clause 10.8.
func snowRoundUniform(c SnowCase) bool {
	if len(c.Intervals) == 0 || len(c.Polar) != 0 || c.Sector != nil {
		return false
	}
	if _, _, partial := snowPartialSectorBounds(c); partial {
		return false
	}
	mu := c.Intervals[0].Mu
	for _, q := range c.Intervals {
		if q.Mu != mu || q.endMu() != mu {
			return false
		}
	}
	return true
}

func snowRoundCasesCE(s SnowCalc, cases []SnowCase) {
	if s.Shape != "dome" && s.Shape != "cone" {
		return
	}
	for i := range cases {
		ce := 1.
		if snowRoundUniform(cases[i]) {
			ce = snowRoundFullCE(s)
		}
		cases[i].CaseCE = &ce
	}
}

func snowDomeSectorCases(s SnowCalc, cases []SnowCase) []SnowCase {
	if len(cases) == 0 || !snowVaultPartialRequired(s.Span, s.Rise) {
		return cases
	}
	full := append([]SnowCase(nil), cases...)
	_, D, _ := snowCaseBounds(full[0])
	r := D / 2
	if r <= 0 {
		return cases
	}
	add := func(base SnowCase, variant int, lo, hi float64) {
		c := base
		c.Title = fmt.Sprintf("Частичное загружение: сектор %.0f–%.0f° (вариант %d)", lo, hi, variant)
		c.Source = "СП 20.13330.2016, п. 10.4; Б.11, рисунок Б.14"
		c.Note = fmt.Sprintf("Вариант %d: сектор %.0f°–%.0f° включительно; за сектором μ=0. Исходное распределение сохранено; sin β не перенормирован. Направление максимума β=90°. Сечение по диаметру через β=90°.", variant, lo, hi)
		c.Sector = &SnowSector{Start: lo, End: hi, Variant: variant}
		c.Polar = nil
		if variant == 1 {
			c.Intervals = snowNormMaskedProfile(base.Intervals, []SnowInterval{snowMuInterval(0, r, 0), snowMuInterval(r, D, 1)})
			R := s.Span*s.Span/(8*s.Rise) + s.Rise/2
			for _, radius := range snowRoundTableRadii(r, R, 20) {
				mu := snowMuAt(base, r+radius)
				for _, beta := range snowDomeSectorAngles() {
					v := 0.
					if beta >= lo && beta <= hi || beta == 360 && lo == 0 {
						v = mu
					}
					c.Polar = append(c.Polar, SnowPolarPoint{Radius: radius, Beta: beta, Mu: v})
				}
			}
		} else {
			// The original half already contains its meridian at beta=90.
			// Its central quarter has exactly the same diametral section.
			c.Intervals = append([]SnowInterval(nil), base.Intervals...)
			for _, p := range base.Polar {
				if p.Beta < lo || p.Beta > hi {
					p.Mu = 0
				}
				c.Polar = append(c.Polar, p)
				if p.Beta == 45 {
					c.Polar = append(c.Polar, SnowPolarPoint{Radius: p.Radius, Beta: 44, Mu: 0})
				}
				if p.Beta == 135 {
					c.Polar = append(c.Polar, SnowPolarPoint{Radius: p.Radius, Beta: 136, Mu: 0})
				}
			}
		}
		cases = append(cases, c)
	}
	add(full[0], 1, 0, 180)
	add(full[0], 1, 45, 135)
	for i := 1; i < len(full); i++ {
		add(full[i], i+1, 45, 135)
	}
	return cases
}
func snowDomeSectorAngles() []float64 {
	a := []float64{}
	for j := 0; j <= 24; j++ {
		b := float64(j) * 15
		if b == 45 {
			a = append(a, 44)
		}
		a = append(a, b)
		if b == 135 {
			a = append(a, 136)
		}
	}
	return a
}
func snowDomeSectorImage(s SnowCalc, c SnowCase) ([]byte, error) {
	return snowDomeSectorImageUnits(s, c, 1, "кПа")
}
func snowDomeSectorImageUnits(s SnowCalc, c SnowCase, factor float64, unit string) ([]byte, error) {
	s.Ground *= factor
	f := newSnowFigure()
	_, D, peak := snowCaseBounds(c)
	if D <= 0 {
		return nil, fmt.Errorf("Пустая эпюра круглого покрытия")
	}
	lo, hi, hasSector := snowPartialSectorBounds(c)
	section := 90.
	switch {
	case hasSector:
		section = (lo + hi) / 2
	case len(c.Polar) > 0:
		lo, hi, hasSector = 0, 180, true
	default:
		lo, hi = 0, 360
	}
	if peak <= 0 {
		peak = 1
	}
	const x0, x1, base = 70, 850, 325
	x := func(v float64) int { return x0 + int(v/D*(x1-x0)) }
	y := func(v float64) int { return base - int(175*v/peak) }
	f.text(70, 18, 5, fmt.Sprintf("Разрез A–A по диаметру β=%g°", section), snowInk)
	f.axis(x0, x1, x0, base)
	for _, p := range c.Intervals {
		f.line(x(p.X1), y(p.Mu), x(p.X2), y(p.endMu()), snowLoad)
	}
	for j := 0; j <= 24; j++ {
		v := D * float64(j) / 24
		mu := snowMuAt(c, v)
		if mu > 0 {
			f.arrow(x(v), y(mu), base)
		}
	}
	f.dim(x0, x(D/2), 388, decimalInput(D/2, 2))
	f.dim(x(D/2), x1, 388, decimalInput(D/2, 2))
	f.text(70, 410, 4, "Sн (Sр/Sпониж), "+unit+"; размеры, м", snowInk)
	f.text(70, 76, 5, "μmax="+decimalInput(s.MaxMu(c), 3)+"; "+snowLoadValue(s, s.MaxMu(c)), snowInk)
	f.text(70, 118, 4, "ce="+decimalInput(s.CE, 3), snowInk)
	// Axial plan at the right, with the sector hatched by radial rays.
	const cx, cy, r = 1110, 244, 155
	xy := func(beta float64, rr int) (int, int) {
		a := beta * math.Pi / 180
		return cx + int(float64(rr)*math.Cos(a)), cy - int(float64(rr)*math.Sin(a))
	}
	for k := 0; k < 360; k++ {
		a, b := xy(float64(k), r)
		x, y := xy(float64(k+1), r)
		f.line(a, b, x, y, snowInk)
	}
	if hasSector {
		for beta := lo; beta <= hi; beta += 5 {
			a, b := xy(beta, r)
			f.line(cx, cy, a, b, snowDim)
		}
		for _, beta := range []float64{lo, hi} {
			a, b := xy(beta, r)
			f.line(cx, cy, a, b, snowInk)
		}
	}
	a, b := xy(section+180, r)
	endX, endY := xy(section, r)
	f.line(a, b, endX, endY, snowInk)
	for _, beta := range []float64{section, section + 180} {
		// Section letters remain outside the hatched circle. The angular
		// caption has its own area to the left of the upper end.
		a, b := xy(beta, r+12)
		dx, dy := 8, -12
		if a < cx-20 {
			dx = -24
		}
		if b > cy {
			dy = -14
		}
		// Near the vertical diameter the labels need lateral space.
		if math.Abs(float64(a-cx)) < 30 {
			if b > cy {
				dx, dy = 62, -23
			} else {
				dx, dy = 34, -16
			}
		}
		f.text(a+dx, b+dy, 3, "A", snowInk)
	}
	f.text(946, 18, 5, "План загружения", snowInk)
	f.text(900, 60, 3, fmt.Sprintf("β=%g°–%g°", lo, hi), snowInk)
	f.text(cx+r+8, cy-16, 4, "0°", snowInk)
	f.text(938, 420, 3, "z от центра, радиус плана="+decimalInput(D/2, 2)+" м", snowInk)
	return f.png()
}
