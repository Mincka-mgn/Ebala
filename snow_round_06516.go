package main

import (
	"math"
	"sort"
)

// Exact B.12/B.13 coefficient and linear radial law, shared by the
// meridional diagram and its polar table. At 7 and 60 degrees there
// is no variant 2; the formula changes branch immediately above 30.
func snowConeDriftCoefficient(alpha float64) float64 {
	alpha = math.Abs(alpha)
	if alpha <= 7 || alpha >= 60 {
		return 0
	}
	if alpha <= 30 {
		return 2.15 * math.Cbrt(alpha*math.Pi/180)
	}
	return 1.7 * 30 / alpha
}
func snowLoadedSine(beta float64) float64 {
	beta = math.Mod(beta, 360)
	if beta <= 0 || beta >= 180 {
		return 0
	}
	return math.Sin(beta * math.Pi / 180)
}

// Construct a piecewise-linear horizontal projection, with exact nodes
// at the crown, the physical edge, and every integer degree <=60.
// The 30/45/60 degree nodes (and the maximum of variant 3) are exact.
// For slopes beyond 60 degrees the remaining annulus is unloaded.
func snowDomeRadialKnots(R, r float64) []float64 {
	a := []float64{0}
	for deg := 1; deg <= 60; deg++ {
		x := R * math.Sin(float64(deg)*math.Pi/180)
		if x >= r-1e-12*r {
			break
		}
		a = append(a, x)
	}
	return append(a, r)
}
func snowDomeProfile(R, r float64, symmetric bool, mu func(float64) float64) []SnowInterval {
	knots := snowDomeRadialKnots(R, r)
	out := make([]SnowInterval, 0, 2*len(knots))
	if symmetric {
		for i := len(knots) - 1; i > 0; i-- {
			a, b := knots[i], knots[i-1]
			out = append(out, snowLinearInterval(r-a, r-b, mu(a), mu(b)))
		}
	} else {
		out = append(out, snowMuInterval(0, r, 0))
	}
	for i := 1; i < len(knots); i++ {
		a, b := knots[i-1], knots[i]
		out = append(out, snowLinearInterval(r+a, r+b, mu(a), mu(b)))
	}
	return out
}
func snowDomeVariant3(f, d, alpha, beta float64) float64 {
	if alpha >= 60 || alpha <= 0 {
		return 0
	}
	return 3 * math.Sqrt(2*f/d) * math.Sin(3*alpha*math.Pi/180) * snowLoadedSine(beta)
}
func snowTerrainC(s SnowCalc) bool {
	return s.Terrain == "С" || s.Terrain == "C" || s.Terrain == "с" || s.Terrain == "c"
}

func snowRoundTableRadii(r, R float64, n int) []float64 {
	a := make([]float64, 0, n+4)
	for i := 0; i <= n; i++ {
		a = append(a, r*float64(i)/float64(n))
	}
	if R > 0 {
		for _, deg := range []float64{30, 45, 60} {
			x := R * math.Sin(deg*math.Pi/180)
			if x > 0 && x < r {
				a = append(a, x)
			}
		}
	}
	sort.Float64s(a)
	out := a[:0]
	for _, x := range a {
		if len(out) == 0 || x-out[len(out)-1] > 1e-10*math.Max(1, r) {
			out = append(out, x)
		}
	}
	return out
}

// The source cone drift already loads one half. Its central quarter is
// a separate adverse partial case; retain the original sine and radial law.
func snowConeQuarter(c SnowCase) SnowCase {
	c.Title = "Частичное загружение: сектор 45–135° (вариант 2)"
	c.Source = "СП 20.13330.2016, п. 10.4; Б.12, рисунок Б.15"
	c.Note = "Четверть исходного пространственного заноса, β=45°–135° включительно. μ₂(z,β) по Б.12/Б.13 без перенормирования; вне сектора μ=0. Сечение по диаметру через β=90°."
	c.Sector = &SnowSector{Start: 45, End: 135, Variant: 2}
	p := make([]SnowPolarPoint, 0, len(c.Polar)+26)
	for _, v := range c.Polar {
		if v.Beta < 45 || v.Beta > 135 {
			v.Mu = 0
		}
		p = append(p, v)
		if v.Beta == 45 {
			p = append(p, SnowPolarPoint{Radius: v.Radius, Beta: 44})
		}
		if v.Beta == 135 {
			p = append(p, SnowPolarPoint{Radius: v.Radius, Beta: 136})
		}
	}
	c.Polar = p
	return c
}
