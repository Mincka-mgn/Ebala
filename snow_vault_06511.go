package main

import (
	"math"
	"sort"
	"strings"
)

// Circular roof only. Normalize geometry by the half-span to avoid large R
// for very shallow arches. t=sin(alpha)=|x-L/2|/R.
const snowVaultMuTolerance = .005

func snowVaultEdgeRadians(l, f float64) float64  { return 2 * math.Atan(2*(f/l)) }
func snowVaultPartialRequired(l, f float64) bool { return f > l*(.5*math.Tan(10*math.Pi/180)) }
func snowVaultSymMu(t float64) float64 {
	if t >= math.Sin(math.Pi/3) {
		return 0
	}
	return math.Max(0, math.Cos(1.5*math.Asin(math.Max(0, t))))
}

// The interpolation error of g(t)=cos(1.5 asin t) is bounded by
// max|g”| * (b-a)^2/8. On [0,sin60], |g”| <=
// 2.25/(1-b²)+1.5*b/(1-b²)^(3/2). Exact formula at every node.
// Split at 30 and 60 degrees as well as crown and edges.
func snowVaultSymmetricExactNodes(l, f float64) []SnowInterval {
	edge := math.Sin(snowVaultEdgeRadians(l, f))
	mid := l / 2
	if edge <= 0 {
		return []SnowInterval{snowMuInterval(0, mid, 1), snowMuInterval(mid, l, 1)}
	}
	limit := math.Min(edge, math.Sin(math.Pi/3))
	points := []snowProfilePoint{{mid, 1}}
	var appendSegment func(float64, float64)
	appendSegment = func(a, b float64) {
		z := 1 - b*b
		bound := (2.25/z + 1.5*b/(z*math.Sqrt(z))) * (b - a) * (b - a) / 8
		if bound > snowVaultMuTolerance {
			m := (a + b) / 2
			appendSegment(a, m)
			appendSegment(m, b)
			return
		}
		x := mid + mid*(b/edge)
		if b == edge {
			x = l
		}
		points = append(points, snowProfilePoint{x, snowVaultSymMu(b)})
	}
	if limit > .5 {
		appendSegment(0, .5)
		appendSegment(.5, limit)
	} else {
		appendSegment(0, limit)
	}
	if limit < edge {
		points = append(points, snowProfilePoint{l, 0})
	}
	right := []SnowInterval{}
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		if b.X > a.X {
			right = append(right, snowLinearInterval(a.X, b.X, a.Mu, b.Mu))
		}
	}
	return append(snowMirrorIntervals(right, l), right...)
}
func snowVaultHalf(full []SnowInterval, l float64) []SnowInterval {
	out := []SnowInterval{}
	for _, v := range full {
		if v.X2 <= l/2 {
			out = append(out, v)
		}
	}
	return append(out, snowMuInterval(l/2, l, 0))
}
func snowVaultSymmetricCase(s SnowCalc, c SnowCase) bool {
	return s.Shape == "vault" && (s.RightRoof == nil || s.RightRoof.Shape == "none") && (strings.HasPrefix(c.Title, "1. Симметричная") || strings.HasPrefix(c.Title, "Частичное загружение"))
}

// Characteristic coordinates for labels/dimensions only, NOT the numerical
// interpolation grid. For partial loading retain both one-sided ordinates.
func snowVaultLabelPoints(s SnowCalc, c SnowCase, profile []snowProfilePoint) []snowProfilePoint {
	if !snowVaultSymmetricCase(s, c) || len(profile) == 0 {
		return profile
	}
	// only use the new continuous representation
	edge := math.Sin(snowVaultEdgeRadians(s.Span, s.Rise))
	xs := []float64{0, s.Span / 2, s.Span}
	if edge > 0 {
		for _, a := range []float64{.5, math.Sin(math.Pi / 3)} {
			if a < edge {
				dx := s.Span / 2 * a / edge
				xs = append(xs, s.Span/2-dx, s.Span/2+dx)
			}
		}
	}
	sort.Float64s(xs)
	out := []snowProfilePoint{}
	for _, x := range xs {
		for _, p := range profile {
			if math.Abs(p.X-x) <= 1e-10*s.Span {
				out = append(out, p)
			}
		}
	}
	return out
}
