package main

import (
	"fmt"
	"math"
	"strings"
)

// nil is the historical default: all optional checks enabled.
const snowAdditionalHelp = "Дополнительные загружения учитывают неблагоприятную работу конструкций при частичном загружении покрытия и локальной неравномерности распределения снега.\n\nТакие проверки прежде всего актуальны для неразрезных балок, рам, ферм, арок и пространственных конструкций. СП 20.13330.2016 предусматривает рассмотрение дополнительных загружений, если они могут вызвать более неблагоприятную работу конструкций или их отдельных элементов.\n\nОбязательные нормативные загружения рассчитываются в любом случае.\n\nЕсли вы сомневаетесь в необходимости дополнительных проверок, оставьте опцию включённой и проверьте конструкции на все полученные варианты нагрузок."

func snowAdditionalEnabled(s SnowCalc) bool { return s.AdditionalLoads == nil || *s.AdditionalLoads }
func snowOptionalCase(c SnowCase) bool {
	if c.StepDrift {
		return false
	}
	title := strings.ToLower(c.Title + " " + c.LanternGroup)
	if strings.Contains(title, "частичн") || strings.Contains(title, "дополнительная проверка одного ската") || c.PlanMask != nil {
		return true
	}
	return strings.Contains(c.Source, "Б.1, примечание 1") && !strings.Contains(c.Source, "примечание 2")
}
func snowFilterAdditional(s SnowCalc, cases []SnowCase) []SnowCase {
	if snowAdditionalEnabled(s) {
		return cases
	}
	out := make([]SnowCase, 0, len(cases))
	for _, c := range cases {
		if !snowOptionalCase(c) {
			out = append(out, c)
		}
	}
	return out
}
func snowPairParts(s SnowCalc) (SnowRoofPart, SnowRoofPart) {
	snowResolveSlope(&s)
	l := SnowRoofPart{Shape: s.Shape, Span: s.Span, Width: s.Width, Angle: s.Angle, Rise: s.Rise, SlopeMode: s.SlopeMode, RoofHeight: s.RoofHeight, SkylightWidth: s.SkylightWidth, LanternHeight: s.H, LanternRise: s.LanternRise, WarmRoof: s.WarmRoof, RidgeEquipment: s.RidgeEquipment, Transport: s.LeftTransport, LongitudinalSteps: s.LongitudinalSteps}
	r := *s.RightRoof
	if r.Width <= 0 {
		r.Width = l.Width
	}
	l.EdgeLevel = snowEdgeAtAbutment(l, true)
	if r.RoofHeight > 0 {
		r.EdgeLevel = snowEdgeAtAbutment(r, false)
	} else if r.EdgeLevel == 0 {
		r.EdgeLevel = l.EdgeLevel
	}
	return l, r
}
func snowPairEffectiveStep(l, r SnowRoofPart) float64 {
	h := math.Abs(l.EdgeLevel - r.EdgeLevel)
	upper := l
	if r.EdgeLevel > l.EdgeLevel {
		upper = r
	}
	if upper.Transport != nil {
		h += upper.Transport.SolidParapetHeight
	}
	return h
}
func snowCommonPairGeometry(s SnowCalc) (SnowRoofPart, SnowRoofPart, bool) {
	if s.RoofAssembly != nil || s.RightRoof == nil || s.StepGap != 0 {
		return SnowRoofPart{}, SnowRoofPart{}, false
	}
	l, r := snowPairParts(s)
	if !num(l.EdgeLevel) || !num(r.EdgeLevel) || l.Width != r.Width || l.Span <= 0 || r.Span <= 0 || l.Width <= 0 || s.Ground <= 0 {
		return l, r, false
	}
	if l.Transport != nil && l.Transport.SolidParapetHeight > 0 || r.Transport != nil && r.Transport.SolidParapetHeight > 0 {
		return l, r, false
	}
	return l, r, snowPairEffectiveStep(l, r) < s.Ground/2
}

const snowPairGeneralSource = "; инженерное обобщение на фактическую геометрию"

func snowGeneralPair(s SnowCalc) ([]SnowCase, bool, error) {
	l, r, ok := snowCommonPairGeometry(s)
	if !ok || l.Shape != r.Shape || (l.Shape != "gable" && l.Shape != "vault") {
		return nil, false, nil
	}
	if l.Shape == "gable" && (l.Angle < 0 || r.resolvedAngle() < 0 || l.Angle >= 90 || r.resolvedAngle() >= 90) {
		return nil, false, fmt.Errorf("Недопустимый угол двускатного покрытия")
	}
	m := s
	m.RightRoof = nil
	m.Shape = "multi_" + l.Shape
	m.Count = 2
	m.Span = (l.Span + r.Span) / 2
	m.Width = l.Width
	m.Angle = math.Max(l.resolvedAngle(), r.resolvedAngle())
	m.SlopeMode = "angle"
	if l.Shape == "vault" {
		m.Rise = m.Span * math.Max(l.Rise/l.Span, r.Rise/r.Span)
		m.SlopeMode = "height"
		m.Angle = 0
	}
	cases, e := snowCases(m)
	if e != nil {
		return nil, true, e
	}
	// Map each bay separately; split any segment crossing the joint.
	mapX := func(x float64) float64 {
		if x <= m.Span {
			return x / m.Span * l.Span
		}
		return l.Span + (x-m.Span)/m.Span*r.Span
	}
	for i := range cases {
		c := &cases[i]
		var out []SnowInterval
		for _, p := range c.Intervals {
			if p.X1 < m.Span && p.X2 > m.Span {
				v := p.muAt(m.Span)
				out = append(out, snowLinearInterval(mapX(p.X1), l.Span, p.Mu, v), snowLinearInterval(l.Span, mapX(p.X2), v, p.endMu()))
			} else {
				out = append(out, snowLinearInterval(mapX(p.X1), mapX(p.X2), p.Mu, p.endMu()))
			}
		}
		c.Intervals = out
		c.Source += snowPairGeneralSource
		c.Note += " Границы эпюры по фактическим пролётам; применимость по максимальному уклону или f/l. Малый перепад h<Sg/2 не образует отдельного снегового мешка."
	}
	return cases, true, nil
}
func snowGeneralPairApplied(s SnowCalc) bool {
	return len(s.Cases) > 0 && strings.Contains(s.Cases[0].Source, snowPairGeneralSource)
}
func snowShiftIntervals(a []SnowInterval, dx float64) []SnowInterval {
	out := append([]SnowInterval(nil), a...)
	for i := range out {
		out[i].X1 += dx
		out[i].X2 += dx
	}
	return out
}
func snowB7Plain(p SnowRoofPart, right bool) []SnowCase {
	L := p.Span
	out := []SnowCase{snowCase("Вариант 1", "Б.7а; вариант 1 Б.5/Б.6", "Равномерное загружение", snowMuInterval(0, L, 1))}
	var a []SnowInterval
	if p.Shape == "gable" && p.resolvedAngle() >= 15 {
		u, v := .6, 1.4
		if right {
			u, v = v, u
		}
		a = []SnowInterval{snowMuInterval(0, L/2, u), snowMuInterval(L/2, L, v)}
	} else if p.Shape == "vault" && p.Rise > p.Span*.1 {
		a = snowValleyTriangles(L, 1)
	}
	if len(a) > 0 {
		out = append(out, snowCase("Вариант 2", "Б.7а; вариант 2 Б.5/Б.6", "Неравномерное загружение", a...))
	}
	if p.Shape == "gable" && p.resolvedAngle() >= 30 {
		out = append(out, snowCase("Вариант 2 рисунка Б.9", "Б.7а; вариант 2 Б.5, рисунок Б.9", "Линейное распределение 2–0–2", snowValleyTriangles(L, 1)...))
	}
	if p.Shape == "gable" && p.resolvedAngle() > 20 || p.Shape == "vault" && snowVaultPartialRequired(p.Span, p.Rise) {
		base := append([]SnowCase(nil), out...)
		for _, c := range base {
			for i := 0; i < 2; i++ {
				v := c
				v.Title = fmt.Sprintf("%s — частичное загружение %d", c.Title, i+1)
				v.Source += "; п. 10.4"
				v.Intervals = snowLanternStrip(c.Intervals, L, float64(i)*L/2, float64(i+1)*L/2)
				out = append(out, v)
			}
		}
	}
	return out
}
func snowB7PitchedPair(s SnowCalc, l, r SnowRoofPart, lc, rc []SnowCase) ([]SnowCase, bool, error) {
	_, _, ok := snowCommonPairGeometry(s)
	if !ok {
		return nil, false, nil
	}
	leftLan := l.Shape == "skylight"
	rightLan := r.Shape == "skylight"
	if !leftLan && !rightLan {
		return nil, false, nil
	}
	if leftLan && rightLan {
		out := snowAlignedLanternCases(l, r, lc, rc)
		if len(out) == 0 {
			return nil, false, nil
		}
		extra, e := snowB7Drifts(s, l, r)
		return append(out, extra...), true, e
	}
	plain, lan := l, r
	raw := rc
	if leftLan {
		plain, lan = r, l
		raw = lc
	}
	if plain.Shape != "gable" && plain.Shape != "vault" {
		return nil, false, nil
	}
	z := snowPartCalc(s, lan)
	z.Cases = raw
	var out []SnowCase
	for _, p := range snowB7Plain(plain, leftLan) {
		for _, v := range snowPresentations(z) {
			if len(v.Zones) != 3 {
				continue
			}
			for j, c := range v.Cases {
				a, b := p.Intervals, c.Intervals
				if leftLan {
					a, b = b, a
				}
				k := snowCase(c.Title, "Б.7а; "+p.Source+"; "+c.Source, c.Note, append(snowShiftIntervals(a, 0), snowShiftIntervals(b, l.Span)...)...)
				k.LanternGroup = "Б.7а: " + p.Title + " / " + v.Title
				k.LanternZone = v.Zones[j]
				out = append(out, k)
			}
		}
	}
	// Mandatory local checks already generated for the individual lantern.
	for _, c := range raw {
		if !strings.Contains(c.Title, "Дополнительное местное") {
			continue
		}
		if leftLan {
			c.Intervals = append(snowShiftIntervals(c.Intervals, 0), snowMuInterval(l.Span, l.Span+r.Span, 1))
		} else {
			c.Intervals = append([]SnowInterval{snowMuInterval(0, l.Span, 1)}, snowShiftIntervals(c.Intervals, l.Span)...)
		}
		c.Source = "Б.7; " + c.Source
		out = append(out, c)
	}
	extra, e := snowB7Drifts(s, l, r)
	return append(out, extra...), true, e
}
func snowB7Drifts(s SnowCalc, l, r SnowRoofPart) ([]SnowCase, error) {
	low := func(p SnowRoofPart) bool {
		if p.Shape == "vault" {
			return p.Rise < p.Span*.1
		}
		return math.Abs(p.resolvedAngle()) < 15
	}
	if !low(l) || !low(r) {
		return nil, nil
	}
	total := l.Span + r.Span
	var out []SnowCase
	for i, p := range []SnowRoofPart{l, r} {
		if p.Shape != "skylight" {
			continue
		}
		other := []SnowRoofPart{r, l}[i]
		b := (p.Span - p.SkylightWidth) / 2
		length := b + other.Span
		if other.Shape == "skylight" {
			length = b + (other.Span-other.SkylightWidth)/2
		}
		if length <= 48 {
			continue
		}
		w := s
		w.Shape = "wall"
		w.RightRoof = nil
		w.H = p.LanternHeight
		w.Span = length
		w.Upper = 0
		w.Lower = length
		w.StepGap = 0
		w.LowerCanopy = false
		w.StepWallAtRight = false
		w.UpperRoof = SnowRoofPart{Shape: "flat"}
		w.LowerRoof = SnowRoofPart{Shape: "flat", Span: length, Width: p.Width, RoofHeight: p.RoofHeight}
		if other.Shape == "skylight" {
			w.LowerRoof.Transport = &SnowTransportGeometry{HasObstacle: true, ObstacleDistance: length, ObstacleHeight: other.LanternHeight}
		}
		v, e := snowB8Compute(w)
		if e != nil {
			return nil, e
		}
		parts := snowB8DriftProfile(length, 0, v)
		if len(parts) == 0 {
			continue
		}
		wall := l.Span + b
		if i == 0 {
			wall = p.Span - b
		}
		start := wall - length
		if i == 0 {
			start = wall
		}
		if i == 1 {
			parts = snowMirrorIntervals(parts, length)
		}
		end := start + length
		var ep []SnowInterval
		if start > 0 {
			ep = append(ep, snowMuInterval(0, start, 1))
		}
		ep = append(ep, snowShiftIntervals(parts, start)...)
		if end < total {
			ep = append(ep, snowMuInterval(end, total, 1))
		}
		side := []string{"левого", "правого"}[i]
		c := snowCase("Местный занос Б.7б у "+side+" фонаря", "Б.7б; Б.8, рисунок Б.11а", "", ep...)
		c.Note = fmt.Sprintf("l′=%.6g м >48 м; h=%.6g м; l′₂=%.6g м; m₂=%.6g; μ=%.6g; μ₁=%.6g; b=%.6g м. Перенос со стороны смежного пролёта; вклад верхнего покрытия не учитывается (Н-01.3). Самостоятельная схема.", length, v.h, v.l2, v.m2, v.peak, v.bg, v.b)
		out = append(out, c)
	}
	return out, nil
}
func snowB7Applied(s SnowCalc) bool {
	if len(s.Cases) == 0 {
		return false
	}
	return strings.Contains(s.Cases[0].Source, "Б.7а") || strings.Contains(s.Cases[0].LanternGroup, "Б.7а:")
}
