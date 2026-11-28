package main

import (
	"math"
	"strings"
)

// An independent partial loading is a mask of an existing full loading,
// never a renormalised snow distribution. Retain the original linear pieces.
func snowNormMaskedProfile(base, mask []SnowInterval) []SnowInterval {
	out := make([]SnowInterval, 0, len(base)+len(mask))
	for _, m := range mask {
		if m.Mu == 0 {
			out = append(out, snowMuInterval(m.X1, m.X2, 0))
			continue
		}
		for _, p := range base {
			a, b := math.Max(m.X1, p.X1), math.Min(m.X2, p.X2)
			if b > a {
				out = append(out, snowLinearInterval(a, b, p.muAt(a), p.muAt(b)))
			}
		}
	}
	return out
}

// Use the already supported masks. A mask never creates new geometric
// assumptions about the structure. At B.5 >=30° the B.9 variant is also
// an applicable full loading, so mask it without changing its ordinates.
func snowNormMaskedCases(full, masks []SnowCase) []SnowCase {
	out := make([]SnowCase, 0, len(masks)*len(full))
	for i, c := range full {
		for _, m := range masks {
			v := m
			if i > 0 {
				v.Title += " — исходный вариант " + string(rune('1'+i))
				v.Note = "Коэффициенты и границы участков сохранены из загружения «" + c.Title + "»; вне маски μ=0."
				v.Source = m.Source + "; " + c.Source
			}
			v.Intervals = snowNormMaskedProfile(c.Intervals, m.Intervals)
			duplicate := false
			for _, prev := range out {
				if strings.Contains(m.Source, "Б.6") && snowNormSameProfile(prev.Intervals, v.Intervals) {
					duplicate = true
					break
				}
			}
			if !duplicate {
				out = append(out, v)
			}
		}
	}
	return out
}
func snowNormSameProfile(a, b []SnowInterval) bool {
	if len(a) == 0 || len(b) == 0 {
		return len(a) == len(b)
	}
	if math.Abs(a[0].X1-b[0].X1) > 1e-9 || math.Abs(a[len(a)-1].X2-b[len(b)-1].X2) > 1e-9 {
		return false
	}
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		p, q := a[i], b[j]
		lo, hi := math.Max(p.X1, q.X1), math.Min(p.X2, q.X2)
		if hi > lo && (math.Abs(p.muAt(lo)-q.muAt(lo)) > 1e-9 || math.Abs(p.muAt(hi)-q.muAt(hi)) > 1e-9) {
			return false
		}
		if p.X2 <= q.X2 {
			i++
		}
		if q.X2 <= p.X2 {
			j++
		}
	}
	return i == len(a) && j == len(b)
}
