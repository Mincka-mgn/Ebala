package main

import (
	"fmt"
	"math"
	"reflect"
	"strings"
)

// Additional cases at the exact tabular boundary. The original geometry and
// original cases remain in the model. Alternative roof parameters are used
// only to evaluate the normative load, not to draw a new building.
type SnowBoundaryAngle struct {
	Side   int     `json:"side"` // 0 single, 1 left, 2 right, 3 upper, 4 lower
	Actual float64 `json:"actual_degrees"`
	Limit  float64 `json:"limit_degrees"`
}

func snow694AngleOption(shape string, angle float64, side int) []SnowBoundaryAngle {
	var limits []float64
	switch shape {
	case "mono":
		limits = []float64{10, 30}
	case "gable":
		limits = []float64{10, 15, 20, 30, 40}
	case "multi_gable":
		limits = []float64{10, 15, 20, 30}
	case "skylight":
		limits = []float64{15}
	case "cone":
		limits = []float64{7, 20, 30}
	default:
		return nil
	}
	if side != 0 {
		limits = append(limits, 20, 60)
	}
	var out []SnowBoundaryAngle
	for _, b := range limits {
		if d := math.Abs(math.Abs(angle) - b); d > 1e-10 && d <= .5+1e-10 {
			a := SnowBoundaryAngle{side, angle, math.Copysign(b, angle)}
			if len(out) == 0 || out[len(out)-1] != a {
				out = append(out, a)
			}
		}
	}
	return out
}
func snow694Options(s SnowCalc) [][]SnowBoundaryAngle {
	if s.RoofAssembly != nil || snowSpecialShape(s.Shape) || s.Shape == "sphere_cone" || s.Shape == "double_step" {
		return nil
	}
	var left, right []SnowBoundaryAngle
	if s.RightRoof != nil && s.RightRoof.Shape != "none" {
		l, r := snowPairParts(s)
		left = snow694AngleOption(l.Shape, l.resolvedAngle(), 1)
		right = snow694AngleOption(r.Shape, r.resolvedAngle(), 2)
		if _, ok := snowStandardPair(s); ok && l.Shape == "gable" && l.resolvedAngle() == r.resolvedAngle() {
			var common [][]SnowBoundaryAngle
			for _, a := range left {
				b := a
				b.Side = 2
				common = append(common, []SnowBoundaryAngle{a, b})
			}
			return common
		}
	} else if s.Shape == "step" || s.Shape == "wall" {
		u, l := s.stepRoofs()
		if u.Span > 0 {
			left = snow694AngleOption(u.Shape, u.resolvedAngle(), 3)
		}
		right = snow694AngleOption(l.Shape, l.resolvedAngle(), 4)
	} else {
		left = snow694AngleOption(s.Shape, s.Angle, 0)
	}
	var out [][]SnowBoundaryAngle
	for _, a := range left {
		out = append(out, []SnowBoundaryAngle{a})
	}
	for _, b := range right {
		out = append(out, []SnowBoundaryAngle{b})
	}
	for _, a := range left {
		for _, b := range right {
			out = append(out, []SnowBoundaryAngle{a, b})
		}
	}
	return out
}
func snow694RoofAngle(p SnowRoofPart, angle float64, preserveEdge, rightEnd bool) SnowRoofPart {
	edge := snowEdgeAtAbutment(p, rightEnd)
	p.Angle = angle
	p.SlopeMode = "angle"
	run := p.Span
	if p.Shape != "mono" {
		run /= 2
	}
	p.Rise = run * math.Tan(angle*math.Pi/180)
	if preserveEdge && p.RoofHeight > 0 {
		// Retain the actual elevation at the abutment, so a change of slope
		// never creates or removes a height step.
		p.RoofHeight += edge - snowEdgeAtAbutment(p, rightEnd)
		p.EdgeLevel = edge
	}
	return p
}
func snow694WithAngles(s SnowCalc, changes []SnowBoundaryAngle) SnowCalc {
	_, standard := snowStandardPair(s)
	preserveEdge := !(standard && len(changes) == 2)
	for _, a := range changes {
		switch a.Side {
		case 0:
			s.Angle = a.Limit
			s.SlopeMode = "angle"
		case 1:
			l, _ := snowPairParts(s)
			l = snow694RoofAngle(l, a.Limit, preserveEdge, true)
			s.Angle = l.Angle
			s.Rise = l.Rise
			s.SlopeMode = "angle"
			s.RoofHeight = l.RoofHeight
		case 2:
			_, r := snowPairParts(s)
			r = snow694RoofAngle(r, a.Limit, preserveEdge, false)
			s.RightRoof = &r
		case 3, 4:
			u, l := s.stepRoofs()
			if a.Side == 3 {
				u = snow694RoofAngle(u, a.Limit, false, true)
			} else {
				l = snow694RoofAngle(l, a.Limit, false, false)
				s.Angle = l.Angle
				s.Rise = l.Rise
				s.SlopeMode = "angle"
			}
			s.UpperRoof = u
			s.LowerRoof = l
		}
	}
	snowResolveSlope(&s)
	return s
}
func snow694AngleText(changes []SnowBoundaryAngle) string {
	var p []string
	for _, a := range changes {
		names := []string{"покрытия", "левого пролёта", "правого пролёта", "верхнего покрытия", "нижнего покрытия"}
		if a.Side < 0 || a.Side >= len(names) {
			continue
		}
		p = append(p, fmt.Sprintf("уклон %s %s° близок к %s°", names[a.Side], decimalInput(a.Actual, 1), decimalInput(a.Limit, 1)))
	}
	if len(p) == 0 {
		return ""
	}
	return "В связи с близостью углов (" + strings.Join(p, "; ") + ") рекомендуется проверить фактическое и граничное снеговые загружения."
}

func snow694Suffix(changes []SnowBoundaryAngle) string {
	var p []string
	for _, a := range changes {
		label := ""
		switch a.Side {
		case 1:
			label = "L "
		case 2:
			label = "R "
		case 3:
			label = "верхнее "
		case 4:
			label = "нижнее "
		}
		p = append(p, label+decimalInput(a.Limit, 1)+"°")
	}
	return " (граничный уклон " + strings.Join(p, "; ") + ")"
}
func snow694Positive(c SnowCase) bool {
	for _, a := range append(append([]SnowInterval(nil), c.Intervals...), c.Cross...) {
		if a.Mu > 0 || a.endMu() > 0 {
			return true
		}
	}
	for _, a := range c.Polar {
		if a.Mu > 0 {
			return true
		}
	}
	for _, a := range c.PlanRegions {
		if a.Mu > 0 || a.MuEnd > 0 {
			return true
		}
	}
	return c.PeakMu > 0
}
func snow694ZeroRoof(s SnowCalc) bool {
	if s.RightRoof != nil && s.RightRoof.Shape != "none" || s.RoofAssembly != nil || math.Abs(s.Angle) < 60 || len(s.Cases) == 0 {
		return false
	}
	if s.Shape != "mono" && s.Shape != "gable" && s.Shape != "cone" {
		return false
	}
	for _, c := range s.Cases {
		if snow694Positive(c) {
			return false
		}
	}
	return true
}

// Compare all endpoints of the union of two piecewise linear meshes, with
// both one-sided ordinates at discontinuities. Do not equate different
// supports of partial load arrangements. Check reduced loads independently.
func snow694Covers(base, alt SnowCalc, a, b SnowCase, exact bool) bool {
	if a.RoofGroup != b.RoofGroup || a.LanternZone != b.LanternZone || a.StepDrift != b.StepDrift || a.IntervalsRole != b.IntervalsRole || !reflect.DeepEqual(a.Sector, b.Sector) || !reflect.DeepEqual(a.PlanMask, b.PlanMask) {
		return false
	}
	if (a.LocalRoof == nil) != (b.LocalRoof == nil) {
		return false
	}
	if a.LocalRoof != nil && (a.LocalRoof.Shape != b.LocalRoof.Shape || a.LocalRoof.Span != b.LocalRoof.Span) {
		return false
	}
	x, y := snowCaseCalc(base, a), snowCaseCalc(alt, b)
	const eps = 1e-9
	ord := func(u, v float64) bool {
		if (u <= eps) != (v <= eps) {
			return false
		}
		p, q := x.Q(u), y.Q(v)
		if exact {
			if math.Abs(p-q) > eps {
				return false
			}
		} else if p+eps < q {
			return false
		}
		if x.ReducedApplicable() != y.ReducedApplicable() {
			return false
		}
		if x.ReducedApplicable() {
			if exact {
				return math.Abs(x.QReduced(u)-y.QReduced(v)) <= eps
			}
			return x.QReduced(u)+eps >= y.QReduced(v)
		}
		return true
	}
	profile := func(p, q []SnowInterval) bool {
		if len(p) == 0 || len(q) == 0 {
			return len(p) == len(q)
		}
		if math.Abs(p[0].X1-q[0].X1) > eps || math.Abs(p[len(p)-1].X2-q[len(q)-1].X2) > eps {
			return false
		}
		i, j := 0, 0
		for i < len(p) && j < len(q) {
			v, w := p[i], q[j]
			lo, hi := math.Max(v.X1, w.X1), math.Min(v.X2, w.X2)
			if hi > lo && (!ord(v.muAt(lo), w.muAt(lo)) || !ord(v.muAt(hi), w.muAt(hi))) {
				return false
			}
			if v.X2 <= w.X2 {
				i++
			}
			if w.X2 <= v.X2 {
				j++
			}
		}
		return i == len(p) && j == len(q)
	}
	if !profile(a.Intervals, b.Intervals) || !profile(a.Cross, b.Cross) || len(a.Polar) != len(b.Polar) || len(a.PlanRegions) != len(b.PlanRegions) {
		return false
	}
	for i, p := range a.Polar {
		q := b.Polar[i]
		if math.Abs(p.Radius-q.Radius) > eps || p.Beta != q.Beta || p.Zone != q.Zone || !ord(p.Mu, q.Mu) {
			return false
		}
	}
	for i, p := range a.PlanRegions {
		q := b.PlanRegions[i]
		if p.X1 != q.X1 || p.X2 != q.X2 || p.Y1 != q.Y1 || p.Y2 != q.Y2 || p.RoofSide != q.RoofSide || !ord(p.Mu, q.Mu) || !ord(p.MuEnd, q.MuEnd) {
			return false
		}
	}
	return true
}
func snow694Covered(base, alt SnowCalc, a, b SnowCase) bool {
	if snow694Covers(base, alt, a, b, true) {
		return true
	}
	// Different arrangements cannot be judged by a greater maximum or total.
	return a.Title == b.Title && snow694Covers(base, alt, a, b, false)
}
func snow694SameGroup(c SnowCase, d SnowCase) bool {
	if c.LanternGroup != "" {
		return c.LanternGroup == d.LanternGroup
	}
	return false
}
func snow694ActualLocal(s SnowCalc, c SnowCase) *SnowRoofPart {
	if c.LocalRoof == nil {
		return nil
	}
	for _, a := range s.Cases {
		if a.LocalRoof != nil && a.RoofGroup == c.RoofGroup && a.LocalRoof.Shape == c.LocalRoof.Shape && a.LocalRoof.Span == c.LocalRoof.Span {
			p := *a.LocalRoof
			return &p
		}
	}
	return nil
}
func snow694BoundaryCases(s SnowCalc) ([]SnowCase, []string) {
	var warnings []string
	out := append([]SnowCase(nil), s.Cases...)
	if snow694ZeroRoof(s) {
		return out, nil
	}
	for _, changes := range snow694Options(s) {
		alt, err := snowComputeBase(snow694WithAngles(s, changes))
		if err != nil {
			// At an infeasible reference geometry retain the factual result and
			// report an explicit limitation, rather than invent a load.
			warnings = append(warnings, fmt.Sprintf("Не выполнена проверка граничного уклона%s: %v", snow694Suffix(changes), err))
			continue
		}
		used := make([]bool, len(alt.Cases))
		for i, c := range alt.Cases {
			if used[i] {
				continue
			}
			group := []SnowCase{c}
			used[i] = true
			if c.LanternGroup != "" {
				for j := i + 1; j < len(alt.Cases); j++ {
					if snow694SameGroup(c, alt.Cases[j]) {
						group = append(group, alt.Cases[j])
						used[j] = true
					}
				}
			}
			positive := false
			for _, q := range group {
				positive = positive || snow694Positive(q)
			}
			if !positive {
				continue
			}
			covered := false
			for _, a := range out {
				if len(group) == 1 && a.LanternGroup == "" && snow694Covered(s, alt, a, c) {
					covered = true
					break
				}
				if len(group) > 1 && a.LanternGroup != "" {
					ok := true
					for _, q := range group {
						found := false
						for _, p := range out {
							if p.LanternGroup == a.LanternGroup && snow694Covered(s, alt, p, q) {
								found = true
								break
							}
						}
						if !found {
							ok = false
							break
						}
					}
					if ok {
						covered = true
						break
					}
				}
			}
			if covered {
				continue
			}
			var extra []SnowCase
			valid := true
			for _, q := range group {
				// Saved geometry must describe the real roof even for an alternative
				// case. Keep the candidate's local roof separately for derivations.
				local := snowCaseCalc(alt, q)
				q.Boundary = append([]SnowBoundaryAngle(nil), changes...)
				q.BoundaryRoof = q.LocalRoof
				if q.LocalRoof != nil {
					q.LocalRoof = snow694ActualLocal(s, q)
					if q.LocalRoof == nil {
						warnings = append(warnings, "Не удалось сопоставить граничную эпюру с фактическим покрытием"+snow694Suffix(changes)+".")
						valid = false
						break
					}
				}
				ce, ct := local.CE, local.CT
				q.CaseCE = &ce
				q.CaseCT = &ct
				suffix := snow694Suffix(changes)
				q.Title += suffix
				if q.LanternGroup != "" {
					q.LanternGroup += suffix
				}
				q.Note = snow694AngleText(changes) + " " + q.Note
				extra = append(extra, q)
			}
			if valid {
				out = append(out, extra...)
			}
		}
	}
	return out, warnings
}

// A report derives the additional ordinates using the alternative angle, but
// continues to draw the actual building. No geometry is changed in storage.
func snow694BoundaryMethod(s SnowCalc, c SnowCase, zone string, brief bool) string {
	var b strings.Builder
	b.WriteString(snowWordParagraph(snow06911BoundaryText(c.Boundary)))
	if brief {
		return b.String()
	}
	alt, e := snowComputeBase(snow694WithAngles(s, c.Boundary))
	if e != nil {
		b.WriteString(snowWordParagraph("Для обоснования сохранённой граничной эпюры требуется повторный расчёт."))
		return b.String()
	}
	q := c
	q.LocalRoof = c.BoundaryRoof
	local := snowCaseCalc(alt, q)
	if t, ok := snow691FormMethod(alt, q, zone); ok {
		b.WriteString(t)
	} else if snow68B1(local, q) {
		b.WriteString(snow68B1Method(local, q, false))
	} else if alt.Shape == "cone" {
		b.WriteString(snow68ConeMethod(alt, q, ""))
	} else {
		b.WriteString(snowWordParagraph("При граничном уклоне применяем " + snowNormReference(c.Source) + ". Коэффициенты формы приведены в таблице и на эпюре."))
	}
	return b.String()
}
