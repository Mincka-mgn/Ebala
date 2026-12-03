package main

import (
	"fmt"
	"math"
)

// B.2 circular arch: linear interpolation is in the horizontal coordinate
// between the specified sections (fig. B.2), not a midpoint histogram.
func snowVaultUnevenExact(l, f float64) []SnowInterval {
	r := l*l/(8*f) + f/2
	edge := snowVaultAngle(l, f, 0)
	q := 0.
	if edge < 60 {
		q = 2 * math.Sin(3*edge*math.Pi/180)
	}
	pts := []snowProfilePoint{{0, q}}
	for _, a := range []float64{60, 30} {
		x := l/2 - r*math.Sin(a*math.Pi/180)
		if x > 1e-10*l && x < l/2 {
			v := 0.
			if a == 30 {
				v = 2
			}
			pts = append(pts, snowProfilePoint{x, v})
		}
	}
	pts = append(pts, snowProfilePoint{l / 2, 0})
	left := []SnowInterval{}
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		left = append(left, snowLinearInterval(a.X, b.X, a.Mu, b.Mu))
	}
	out := append([]SnowInterval(nil), left...)
	for _, v := range snowMirrorIntervals(left, l) {
		out = append(out, snowLinearInterval(v.X1, v.X2, .5*v.Mu, .5*v.endMu()))
	}
	return out
}
func snowMirrorIntervals(parts []SnowInterval, l float64) []SnowInterval {
	out := make([]SnowInterval, 0, len(parts))
	for i := len(parts) - 1; i >= 0; i-- {
		v := parts[i]
		out = append(out, snowLinearInterval(l-v.X2, l-v.X1, v.endMu(), v.Mu))
	}
	return out
}

// B.9 variant 2: each bay is exactly two straight segments.
func snowValleyTriangles(span float64, n int) []SnowInterval {
	out := make([]SnowInterval, 0, 2*n)
	for i := 0; i < n; i++ {
		x := float64(i) * span
		out = append(out, snowLinearInterval(x, x+span/2, 2, 0), snowLinearInterval(x+span/2, x+span, 0, 2))
	}
	return out
}

// 10.4 threshold is strictly greater than 100 m in BOTH plan directions.
// No warning for covered B.1/B.5 standard arrangements. Paired mixed roofs
// are not automatically treated as standard B.1/B.5.
func snowLargeRoofWarning(s SnowCalc) string {
	if snowGeneralPairApplied(s) && s.Shape == "gable" {
		return ""
	}
	if m, ok := snowStandardPair(s); ok {
		return snowLargeRoofWarning(m)
	}
	l, b := s.Span, s.Width
	if s.RightRoof != nil && s.RightRoof.Shape != "none" {
		l += s.RightRoof.Span
		b = math.Max(b, s.RightRoof.Width)
	} else {
		switch s.Shape {
		case "flat", "mono", "gable", "multi_gable":
			return ""
		case "multi_vault", "shed":
			l *= float64(s.Count)
		case "cone", "dome", "sphere_cone":
			b = l
		}
	}
	if l > 100 && b > 100 {
		return fmt.Sprintf("ВНИМАНИЕ: габариты покрытия %s × %s м превышают 100 м в обоих направлениях. По п. 10.4 СП 20.13330.2016 требуется специальное обоснование схем и коэффициентов снеговой нагрузки. Результаты типовой схемы предварительные.", decimalInput(l, 3), decimalInput(b, 3))
	}
	return ""
}

const snowPurlinUINote = "Для локальной проверки прогонов на равномерно распределённую снеговую нагрузку: дополнительно ×1,1 (примечание 4 к п. 10.4 СП 20.13330.2016)."

// The original warning intentionally excludes B.1/B.5. Explain the
// exception on large standard roofs, rather than leaving the user guessing.
func snowLargeRoofNotice(s SnowCalc) string {
	if m, ok := snowStandardPair(s); ok {
		return snowLargeRoofNotice(m)
	}
	if warning := snowLargeRoofWarning(s); warning != "" {
		return warning
	}
	if s.RoofAssembly != nil || (s.RightRoof != nil && s.RightRoof.Shape != "none") {
		return ""
	}
	l, b, clause := s.Span, s.Width, "Б.1"
	switch s.Shape {
	case "flat", "mono", "gable":
	case "multi_gable":
		l *= float64(s.Count)
		clause = "Б.5"
	default:
		return ""
	}
	if l <= 100 || b <= 100 {
		return ""
	}
	return fmt.Sprintf("Габариты покрытия %s × %s м превышают 100 м в обоих направлениях. Для схемы %s действует исключение п. 10.4 СП 20.13330.2016; дополнительные загружения определяются по %s.", decimalInput(l, 3), decimalInput(b, 3), clause, clause)
}
