package main

import (
	"fmt"
	"math"
)

// The plot layout is presentation only. All candidate positions are logical
// diagram coordinates; the measure callback accounts for the native font.
type snowPlotLabel struct {
	X, Y int
	Text string
}
type snowPlacedLabel struct {
	Label      snowPlotLabel
	X, Y, W, H int
}

func snowPlacePlotLabels(items []snowPlotLabel, left, top, right, bottom int, measure func(string) (int, int)) []snowPlacedLabel {
	var out []snowPlacedLabel
	for _, p := range items {
		w, h := measure(p.Text)
		if w <= 0 || h <= 0 || w > right-left || h > bottom-top {
			continue
		}
		clamp := func(x int) int {
			if x < left {
				return left
			}
			if x > right-w {
				return right - w
			}
			return x
		}
		// Prefer the ordinate itself, then nearby rows/columns. Never clip text
		// or put one measured text rectangle over another.
		y0 := p.Y - h - 4
		if y0 > bottom-h {
			y0 = bottom - h
		}
		placed := false
		for _, dy := range []int{0, -1, -2, -3, -4, -5, -6, 1, 2, 3, 4, 5, 6} {
			y := y0 + dy*(h+3)
			if y < top || y+h > bottom {
				continue
			}
			for _, dx := range []int{0, -1, 1, -2, 2, -3, 3} {
				x := clamp(p.X - w/2 + dx*(w/2+4))
				ok := true
				for _, q := range out {
					if x < q.X+q.W+3 && x+w+3 > q.X && y < q.Y+q.H+2 && y+h+2 > q.Y {
						ok = false
						break
					}
				}
				if ok {
					out = append(out, snowPlacedLabel{p, x, y, w, h})
					placed = true
					break
				}
			}
			if placed {
				break
			}
		}
	}
	return out
}

// Keep exact values and actual coordinates; do not merge different
// ordinates at the same x. Dense numerical interpolation is not a set of
// characteristic load labels.
func snowPlotOrdinatePoints(s SnowCalc, c SnowCase) []snowProfilePoint {
	a := c.Intervals
	if len(a) == 0 {
		return nil
	}
	if p, ok := snowParapetProfile(s, c); ok && snowVaultSymmetricCase(s, c) {
		return snowVaultLabelPoints(s, c, p)
	}
	var out []snowProfilePoint
	add := func(x, m float64) {
		for _, p := range out {
			if math.Abs(p.X-x) < 1e-8 && math.Abs(p.Mu-m) < 1e-9 {
				return
			}
		}
		out = append(out, snowProfilePoint{x, m})
	}
	add(a[0].X1, a[0].Mu)
	add(a[len(a)-1].X2, a[len(a)-1].endMu())
	if len(a) > 24 {
		maxX, maxMu := a[0].X1, a[0].Mu
		for i, q := range a {
			if q.Mu > maxMu {
				maxX, maxMu = q.X1, q.Mu
			}
			if q.endMu() > maxMu {
				maxX, maxMu = q.X2, q.endMu()
			}
			if i > 0 {
				p := a[i-1]
				if math.Abs(p.endMu()-q.Mu) > .12*math.Max(1, math.Max(p.endMu(), q.Mu)) || (p.endMu() == 0) != (q.Mu == 0) {
					add(p.X2, p.endMu())
					add(q.X1, q.Mu)
				}
			}
		}
		add(maxX, maxMu)
		return out
	}
	for i := 0; i < len(a); {
		q := a[i]
		j := i
		if math.Abs(q.Mu-q.endMu()) < 1e-9 {
			for j+1 < len(a) && math.Abs(a[j].X2-a[j+1].X1) < 1e-8 && math.Abs(a[j+1].Mu-q.Mu) < 1e-9 && math.Abs(a[j+1].endMu()-q.Mu) < 1e-9 {
				j++
			}
			// One label per plateau, including narrow interior strips.
			// The end plateaus already have exact endpoint labels above.
			if i > 0 && j < len(a)-1 {
				add((q.X1+a[j].X2)/2, q.Mu)
			}
		} else {
			add(q.X1, q.Mu)
			add(q.X2, q.endMu())
		}
		i = j + 1
	}
	return out
}

// Detailed numerical values remain accessible even when short intervals
// cannot accommodate an on-chart label. Use the same local ce/ct as API.
func snowPlotIntervalDetails(s SnowCalc, c SnowCase, load func(float64) string) string {
	if len(c.PlanRegions) > 0 {
		return snowPlanDetails(s, c, load)
	}
	if len(c.Intervals) == 0 {
		return ""
	}
	var out string
	fmtLoad := func(mu float64) string {
		v := fmt.Sprintf("μ=%s; Sн=%s; Sр=%s", decimalInput(mu, 3), load(s.Q(mu)), load(s.QDesign(mu)))
		if s.ReducedApplicable() {
			v += "; Sпониж=" + load(s.QReduced(mu))
		}
		return v
	}
	if len(c.Intervals) > 24 {
		for _, p := range snowPlotOrdinatePoints(s, c) {
			out += fmt.Sprintf("x=%s м: %s\r\n", decimalInput(p.X, 3), fmtLoad(p.Mu))
		}
		return out
	}
	for _, p := range c.Intervals {
		out += fmt.Sprintf("x=%s–%s м; длина %s м: %s", decimalInput(p.X1, 3), decimalInput(p.X2, 3), decimalInput(p.X2-p.X1, 3), fmtLoad(p.Mu))
		if math.Abs(p.endMu()-p.Mu) > 1e-9 {
			out += " → " + fmtLoad(p.endMu())
		}
		out += "\r\n"
	}
	return out
}
