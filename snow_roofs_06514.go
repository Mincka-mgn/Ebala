package main

import "math"

// Closed centred longitudinal lantern, B.3 / (B.2).
// h1 is the wall height; f is rise of the lantern roof, NOT of the main roof.
type snowLanternValues struct{ a, b, b1, mu1, mu2, mu3 float64 }

func snowLanternFactors(s SnowCalc) snowLanternValues {
	a := s.SkylightWidth
	b := (s.Span - a) / 2
	b1 := s.H
	if s.H < s.LanternRise {
		b1 += s.LanternRise / 2
	}
	b1 = math.Min(b, b1)
	return snowLanternValues{a, b, b1, .8, 1 + .1*a/b, math.Min(4, math.Min(3*s.H/s.Ground, 1+.5*a/b1))}
}

// No empty intervals at b1=b. Keep the original jumps exactly.
func snowLanternClean(parts []SnowInterval) []SnowInterval {
	out := make([]SnowInterval, 0, len(parts))
	for _, p := range parts {
		if p.X2 > p.X1 {
			out = append(out, p)
		}
	}
	return out
}
func snowLanternStrip(parts []SnowInterval, L, x1, x2 float64) []SnowInterval {
	out := []SnowInterval{}
	if x1 > 0 {
		out = append(out, snowMuInterval(0, x1, 0))
	}
	for _, p := range parts {
		a, b := math.Max(x1, p.X1), math.Min(x2, p.X2)
		if b > a {
			out = append(out, snowLinearInterval(a, b, p.muAt(a), p.muAt(b)))
		}
	}
	if x2 < L {
		out = append(out, snowMuInterval(x2, L, 0))
	}
	return out
}

// Alternate loaded halves in adjacent bays, with both possible offsets.
func snowAdjacentHalfPairs(span float64, n, offset int) []SnowInterval {
	arr := make([]SnowInterval, 0, 2*n)
	for j := 0; j < n; j++ {
		for k := 0; k < 2; k++ {
			x := (float64(j) + float64(k)/2) * span
			v := 0.
			for seam := offset; seam < n-1; seam += 2 {
				if j == seam && k == 1 || j == seam+1 && k == 0 {
					v = 1
					break
				}
			}
			arr = append(arr, snowMuInterval(x, x+span/2, v))
		}
	}
	return arr
}
