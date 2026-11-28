package main

import (
	"fmt"
	"math"
	"sort"
)

type snowB9Result struct {
	overlap, leftAtOverlap, rightAtOverlap float64
	envelope                               bool
	intervals                              []SnowInterval
}

// Б.9: use the independently computed widths and peaks of B.8.
// Common background 1-2m3, including the case where only one step applies.
func snowB9Merge(length, m3 float64, left, right snowB8Result) (snowB9Result, error) {
	r := snowB9Result{}
	if !num(length) || length <= 0 || !num(m3) || m3 <= 0 || m3 > .5 {
		return r, fmt.Errorf("Некорректная геометрия или m₃ для Б.9")
	}
	bg := 1 - 2*m3
	b1, b2 := 0., 0.
	if left.applicable {
		b1 = left.b
	}
	if right.applicable {
		b2 = right.b
	}
	if b1 < 0 || b2 < 0 || !num(b1) || !num(b2) {
		return r, fmt.Errorf("Некорректная ширина мешка")
	}
	if b1 == 0 && b2 == 0 {
		return r, nil
	}
	mu1 := func(x float64) float64 {
		if b1 <= 0 || x >= b1 {
			return bg
		}
		return left.peak + (bg-left.peak)*x/b1
	}
	mu2 := func(x float64) float64 {
		if b2 <= 0 || length-x >= b2 {
			return bg
		}
		return right.peak + (bg-right.peak)*(length-x)/b2
	}
	appendLine := func(a, b, v, w float64) {
		if b > a {
			r.intervals = append(r.intervals, snowLinearInterval(a, b, v, w))
		}
	}
	r.overlap = b1 + b2 - length
	if r.overlap <= 0 {
		if b1 > 0 {
			appendLine(0, b1, left.peak, bg)
		}
		appendLine(b1, length-b2, bg, bg)
		if b2 > 0 {
			appendLine(length-b2, length, bg, right.peak)
		}
		return r, nil
	}
	if b1 > 0 {
		r.leftAtOverlap = (left.peak-bg)*r.overlap/b1 + bg
	}
	if b2 > 0 {
		r.rightAtOverlap = (right.peak-bg)*r.overlap/b2 + bg
	}
	if r.overlap <= b1 && r.overlap <= b2 {
		a, b := length-b2, b1
		appendLine(0, a, left.peak, r.leftAtOverlap)
		appendLine(a, b, r.leftAtOverlap, r.rightAtOverlap)
		appendLine(b, length, r.rightAtOverlap, right.peak)
		return r, nil
	}
	// At least one bag extends beyond the opposite wall. Envelope of the
	// original two profiles, with an exact break at their intersection.
	r.envelope = true
	knots := []float64{0, length}
	if b1 > 0 && b1 < length {
		knots = append(knots, b1)
	}
	if x := length - b2; x > 0 && x < length {
		knots = append(knots, x)
	}
	sort.Float64s(knots)
	for i := 1; i < len(knots); i++ {
		a, b := knots[i-1], knots[i]
		if b <= a {
			continue
		}
		d1, d2 := mu1(a)-mu2(a), mu1(b)-mu2(b)
		peak := func(x float64) float64 { return math.Max(mu1(x), mu2(x)) }
		if d1*d2 < 0 {
			x := a + (b-a)*d1/(d1-d2)
			appendLine(a, x, peak(a), peak(x))
			appendLine(x, b, peak(x), peak(b))
		} else {
			appendLine(a, b, peak(a), peak(b))
		}
	}
	return r, nil
}
