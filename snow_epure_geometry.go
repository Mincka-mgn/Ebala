package main

import (
	"math"
	"strings"
)

// The normative B.13 drift is a straight segment from the parapet peak to
// the ordinary snow cover, not a stepped histogram.
func snowParapetLocalCase(s SnowCalc, c SnowCase) bool {
	return s.Shape == "parapet" && strings.Contains(c.Title, "Местная нагрузка у парапета") && s.H > 0 && s.Ground > 0
}
func snowParapetPeak(ground, height float64) float64 {
	if ground <= 0 || height <= 0 {
		return 1
	}
	return math.Min(3, 2*height/ground)
}
func snowParapetMuAt(ground, height, x float64) float64 {
	if height <= 0 {
		return 1
	}
	if x <= 0 {
		return snowParapetPeak(ground, height)
	}
	if x >= 2*height {
		return 1
	}
	return snowParapetPeak(ground, height) + (1-snowParapetPeak(ground, height))*x/(2*height)
}

// Only physical discontinuities and the onset of non-zero loading are marked
// on the dimension line. The number is computed from interval X-coordinates.
func snowEpureStartCoordinates(c SnowCase) []float64 {
	if len(c.Intervals) < 2 {
		return nil
	}
	maxX := c.Intervals[len(c.Intervals)-1].X2
	minX := c.Intervals[0].X1
	out := make([]float64, 0, 4)
	for i := 1; i < len(c.Intervals); i++ {
		a, b := c.Intervals[i-1], c.Intervals[i]
		if math.Abs(a.Mu) < 1e-9 && b.Mu > 1e-9 && b.X1 > minX+1e-8 && b.X1 < maxX-1e-8 {
			if len(out) == 0 || math.Abs(out[len(out)-1]-b.X1) > maxX*0.02 {
				out = append(out, b.X1)
			}
		}
	}
	return out
}

// snowParapetProfile uses exact linear intervals for new results and
// retains the legacy display path for saved sampled cases.
type snowProfilePoint struct{ X, Mu float64 }

func snowParapetProfile(s SnowCalc, c SnowCase) ([]snowProfilePoint, bool) {
	if len(c.Intervals) == 0 {
		return nil, false
	}
	// Exact linear segments are common to B.2, B.9 and B.13.
	if points, ok := snowExactProfile(c); ok {
		return points, true
	}
	if s.Shape != "parapet" {
		return nil, false
	}
	// Legacy saved results retain their existing presentation until recalculation.
	minX := c.Intervals[0].X1
	maxX := c.Intervals[len(c.Intervals)-1].X2
	if snowParapetLocalCase(s, c) {
		cut := math.Min(maxX, minX+2*s.H)
		points := []snowProfilePoint{{minX, snowParapetMuAt(s.Ground, s.H, 0)}, {cut, snowParapetMuAt(s.Ground, s.H, cut-minX)}}
		if cut < maxX {
			points = append(points, snowProfilePoint{maxX, 1})
		}
		return points, true
	}
	if !strings.Contains(c.Title, "Дополнительная проверка снегозаноса") {
		return nil, false
	}
	// Use the physical drift end, not the last sampled ordinate as a
	// guessed background. This also covers a roof shorter than the drift.
	peak := c.Intervals[0].Mu
	cut := math.Min(maxX, minX+math.Min(2*s.H, 16))
	points := []snowProfilePoint{{minX, peak}}
	if len(c.Intervals) > 1 && cut > minX {
		step := c.Intervals[1].X1 - minX
		if step > 0 {
			slope := (c.Intervals[1].Mu - peak) / step
			muEnd := math.Max(0, peak+slope*(cut-minX))
			points = append(points, snowProfilePoint{cut, muEnd})
			if cut < maxX {
				points = append(points, snowProfilePoint{maxX, muEnd})
			}
		}
	}
	if len(points) == 1 {
		points = append(points, snowProfilePoint{maxX, peak})
	}
	return points, true
}

func snowProfileMuAt(points []snowProfilePoint, x float64) float64 {
	if len(points) == 0 {
		return 0
	}
	if x <= points[0].X {
		return points[0].Mu
	}
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		if x <= b.X {
			if b.X <= a.X {
				return b.Mu
			}
			return a.Mu + (b.Mu-a.Mu)*(x-a.X)/(b.X-a.X)
		}
	}
	return points[len(points)-1].Mu
}
