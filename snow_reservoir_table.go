package main

import (
	"fmt"
	"math"
)

// Compact client-facing polar table. Detailed original sampled points remain
// in Excel; nonzero values here are selected from the actual calculation grid.
func snowWordReservoirRows(s SnowCalc, c SnowCase) [][]string {
	s = snowCaseCalc(s, c)
	out := [][]string{}
	if s.Shape == "sphere_cone" && len(c.Polar) > 0 {
		for _, p := range snowSphereConeWordPoints(s, c.Polar) {
			zone := "—"
			if p.Zone > 0 {
				zone = fmt.Sprint(p.Zone)
			}
			out = append(out, []string{decimalInput(p.Beta, 3), decimalInput(s.Span/2-p.Radius, 3), zone, decimalInput(p.Mu, 5), snowWordLoad(s.Q(p.Mu)), snowWordLoad(s.QDesign(p.Mu)), snowReducedCell(s, p.Mu)})
		}
		return out
	}
	appendRow := func(radius, sector string, mu float64) {
		out = append(out, []string{radius, sector, decimalInput(mu, 4), snowWordLoad(s.Q(mu)), snowWordLoad(s.QDesign(mu)), snowReducedCell(s, mu)})
	}
	if len(c.Polar) == 0 {
		// Axisymmetric loading: no angular dependence; show characteristic radii.
		if len(c.Intervals) == 1 {
			appendRow(fmt.Sprintf("0…%s", decimalInput(s.Span/2, 2)), "0…360", c.Intervals[0].Mu)
			return out
		}
		_, D, _ := snowCaseBounds(c)
		R := D / 2
		curvature := 0.
		if s.Shape == "dome" && s.Rise > 0 {
			curvature = s.Span*s.Span/(8*s.Rise) + s.Rise/2
		}
		for _, r := range snowRoundTableRadii(R, curvature, 4) {
			m := snowMuAt(c, R+r)
			appendRow(decimalInput(r, 3), "0…360", m)
		}
		return out
	}
	rmax := 0.0
	for _, p := range c.Polar {
		if p.Radius > rmax {
			rmax = p.Radius
		}
	}
	curvature := 0.
	if s.Shape == "dome" && s.Rise > 0 {
		curvature = s.Span*s.Span/(8*s.Rise) + s.Rise/2
	}
	for _, r := range snowRoundTableRadii(rmax, curvature, 4) {
		subset := []SnowPolarPoint{}
		minDist := math.MaxFloat64
		for _, p := range c.Polar {
			d := math.Abs(p.Radius - r)
			if d < minDist {
				minDist = d
			}
		}
		for _, p := range c.Polar {
			if math.Abs(math.Abs(p.Radius-r)-minDist) < 1e-8 {
				subset = append(subset, p)
			}
		}
		if len(subset) == 0 {
			continue
		}
		r = subset[0].Radius
		allZero := true
		for _, p := range subset {
			if math.Abs(p.Mu) > 1e-9 {
				allZero = false
				break
			}
		}
		if allZero {
			appendRow(decimalInput(r, 3), "0…360", 0)
			continue
		}
		betaSamples := []float64{0, 30, 60, 90, 120, 150, 180}
		if s.Shape == "cone" && c.Sector == nil {
			if _, _, ok := snowPartialSectorBounds(c); ok {
				betaSamples = []float64{0, 30, 60, 90, 120, 150, 180, 210, 240, 270, 300, 330, 360}
			}
		}
		if c.Sector != nil {
			betaSamples = []float64{0, 30, 44, 45, 60, 90, 120, 135, 136, 150, 180, 195, 360}
		}
		if s.Shape == "sphere_cone" {
			betaSamples = []float64{0, 30, 60, 90, 120, 150, 180, 210, 240, 270, 300, 330}
		}
		for _, beta := range betaSamples {
			nearest := subset[0]
			best := math.MaxFloat64
			for _, p := range subset {
				d := math.Abs(p.Beta - beta)
				if d < best {
					best = d
					nearest = p
				}
			}
			label := decimalInput(beta, 0)
			if s.Shape == "sphere_cone" && nearest.Zone > 0 {
				label += fmt.Sprintf(" (зона %d)", nearest.Zone)
			}
			appendRow(decimalInput(r, 3), label, nearest.Mu)
		}
		// On some axisymmetric variants the rear half is zero; B.15a
		// has its own nonzero zones 5/6, so this shortcut is conditional.
		lastZero := true
		for _, p := range subset {
			if p.Beta >= 195 && p.Beta <= 360 && math.Abs(p.Mu) > 1e-8 {
				lastZero = false
			}
		}
		if lastZero {
			appendRow(decimalInput(r, 3), "195…360", 0)
		}
	}
	return out
}

// Select actual computed points for the two labelled diameters and the
// extrema of each occupied zone. Keep the original computation grid intact.
func snowSphereConeWordPoints(s SnowCalc, points []SnowPolarPoint) []SnowPolarPoint {
	chosen := make([]bool, len(points))
	type rangeIndices struct{ min, max int }
	zones := map[int]rangeIndices{}
	for i, p := range points {
		zone, exists := zones[p.Zone]
		if !exists || p.Mu < points[zone.min].Mu {
			zone.min = i
		}
		if !exists || p.Mu > points[zone.max].Mu {
			zone.max = i
		}
		zones[p.Zone] = zone
	}
	for _, zone := range zones {
		chosen[zone.min], chosen[zone.max] = true, true
	}
	for _, beta := range []float64{0, 90, 180, 270} {
		angleDist := math.Inf(1)
		for _, p := range points {
			angleDist = math.Min(angleDist, math.Abs(math.Remainder(p.Beta-beta, 360)))
		}
		for _, r := range []float64{0, s.SkylightWidth, (s.SkylightWidth + s.Span/2) / 2, s.Span / 2} {
			iBest, distance := -1, math.Inf(1)
			for i, p := range points {
				if math.Abs(math.Remainder(p.Beta-beta, 360)) == angleDist && math.Abs(p.Radius-r) < distance {
					iBest, distance = i, math.Abs(p.Radius-r)
				}
			}
			if iBest >= 0 {
				chosen[iBest] = true
			}
		}
	}
	out := make([]SnowPolarPoint, 0, 16+2*len(zones))
	for i, p := range points {
		if chosen[i] {
			out = append(out, p)
		}
	}
	return out
}
