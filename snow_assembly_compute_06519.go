package main

import (
	"fmt"
	"math"
	"strings"
)

// resolved normalizes slope input without losing the stored per-span fields.
func (sp SnowAssemblySpan) resolved() SnowAssemblySpan {
	p := &sp.Roof
	if p.Shape == "flat" {
		p.Angle, p.Rise = 0, 0
		return sp
	}
	if p.Shape == "vault" || p.Shape == "skylight" && sp.LanternBase == "vault" {
		p.SlopeMode = "height"
		return sp
	}
	p.Angle = p.resolvedAngle()
	if p.SlopeMode != "height" {
		run := p.Span
		switch p.Shape {
		case "gable":
			run /= 2
		case "skylight":
			run = (run - p.SkylightWidth) / 2
		}
		p.Rise = run * math.Tan(p.Angle*math.Pi/180)
	}
	return sp
}

func snowAssemblyCompute(s SnowCalc) (SnowCalc, error) {
	a := s.RoofAssembly.clone()
	s.Cases = nil
	if err := a.validateTopology(); err != nil {
		return s, err
	}
	lanterns := 0
	total, maxHeight := 0., 0.
	allWarm := true
	for i, sp := range a.Spans {
		sp = sp.resolved()
		a.Spans[i] = sp
		p := sp.Roof
		if !num(p.Span) || p.Span <= 0 || !num(p.Width) || p.Width <= 0 ||
			!num(p.RoofHeight) || p.RoofHeight <= 0 || !num(p.Angle) || math.Abs(p.Angle) >= 90 ||
			!num(p.Rise) || p.Shape != "mono" && p.Rise < 0 {
			return s, fmt.Errorf("Кровля %d: проверьте размеры, отметку и уклон", i+1)
		}
		if (p.Shape == "vault" || sp.LanternBase == "vault") && (p.Rise <= 0 || p.Rise > p.Span/2) {
			return s, fmt.Errorf("Кровля %d: для кругового свода требуется 0 < f ≤ L/2", i+1)
		}
		if p.Shape == "skylight" {
			lanterns++
		}
		if sp.RidgeEquipment {
			return s, fmt.Errorf("Кровля %d: устройства на коньке требуют отдельной расчётной схемы", i+1)
		}
		gradient := snowRoofGradient(snowPartCalc(s, p))
		if sp.LanternBase == "vault" {
			gradient = 2 * p.Rise / p.Span
		}
		// Roofs with a lantern have two surfaces. Preserve the common-ct
		// rule and require adequate drainage slope on both surfaces.
		if p.Shape == "skylight" && p.SkylightWidth > 0 {
			gradient = math.Min(gradient, 2*p.LanternRise/p.SkylightWidth)
		}
		allWarm = allWarm && p.WarmRoof && gradient > .03
		total += p.Span
		maxHeight = math.Max(maxHeight, p.RoofHeight)
	}
	if len(a.Spans) < 3 && lanterns == 0 {
		legacy, err := snowAssemblyLegacy(s, a)
		if err != nil {
			return s, err
		}
		return SnowCompute(legacy)
	}
	first := a.Spans[0].Roof
	for i, j := range a.Joins {
		l, r := a.Spans[i].Roof, a.Spans[i+1].Roof
		if j.Gap > 0 || j.LowerCanopy || math.Abs(snowEdgeAtAbutment(l, true)-snowEdgeAtAbutment(r, false)) > 1e-6 {
			return s, fmt.Errorf("Сопряжение %d–%d: разрыв, навес или перепад требует отдельной проверки по Б.8/Б.9", i+1, i+2)
		}
		if math.Abs(r.Width-first.Width) > 1e-6 {
			return s, fmt.Errorf("Кровля %d: для общего расчёта требуются совпадающие торцы", i+2)
		}
	}
	s.RoofAssembly = &a
	s.RightRoof, s.DoubleStep = nil, nil
	s.Shape, s.Span, s.Width, s.RoofHeight, s.Count = "assembly", total, first.Width, maxHeight, len(a.Spans)
	s.CE, s.CT = 1, 1
	s.WarmRoof = allWarm
	if allWarm {
		s.CT = .8
	}
	if err := snowParamsValid(s); err != nil {
		return s, err
	}
	if !num(total) {
		return s, fmt.Errorf("Некорректная общая ширина покрытия")
	}
	if lanterns == 0 {
		if first.Shape == "vault" && total > 100 && s.Width > 100 {
			return s, fmt.Errorf("Пункт 10.4: обе габаритные длины покрытия Б.6 превышают 100 м; требуется специальное определение снеговых схем")
		}
		// Identical adjoining profiles have an existing B.5/B.6 solver.
		if first.Shape != "gable" && first.Shape != "vault" {
			return s, fmt.Errorf("Без фонарей автоматический расчёт доступен для одинаковых двускатных или сводчатых пролётов по Б.5/Б.6")
		}
		for i, sp := range a.Spans[1:] {
			p := sp.Roof
			if p.Shape != first.Shape || math.Abs(p.Span-first.Span) > 1e-6 ||
				math.Abs(p.Angle-first.Angle) > 1e-6 || math.Abs(p.Rise-first.Rise) > 1e-6 {
				return s, fmt.Errorf("Кровля %d: разные пролёты без фонарей требуют отдельного выбора схем Б.5/Б.6", i+2)
			}
		}
		x := s
		x.Shape, x.Span, x.Angle, x.Rise, x.SlopeMode = "multi_"+first.Shape, first.Span, first.Angle, first.Rise, "angle"
		x = SnowEnvironment(x)
		s.CE = x.CE
		var err error
		s.Cases, err = snowCases(x)
		return s, err
	}
	if len(a.Spans) == 1 {
		if (first.Span-first.SkylightWidth)/2 > 24 {
			return s, fmt.Errorf("Б.3: для широкого ската под фонарём требуется отдельная местная схема")
		}
		x := snowPartCalc(s, first)
		x.RoofAssembly = nil
		var err error
		x.Cases, err = snowCases(x)
		if err != nil {
			return s, err
		}
		for _, view := range snowPresentations(x) {
			for j, c := range view.Cases {
				if j < len(view.Zones) {
					c.LanternGroup = view.Title
					c.LanternZone = view.Zones[j]
				}
				s.Cases = append(s.Cases, c)
			}
		}
		return s, nil
	}
	if total > 100 && first.Width > 100 {
		return s, fmt.Errorf("Пункт 10.4: обе габаритные длины покрытия Б.7 превышают 100 м; требуется специальное определение снеговых схем")
	}
	for i, sp := range a.Spans {
		p := sp.Roof
		if p.Shape == "skylight" {
			if (p.Span-p.SkylightWidth)/2 > 24 && sp.LanternBase != "vault" && p.Angle < 15 {
				return s, fmt.Errorf("Кровля %d: широкий пологий скат у фонаря требует местного загружения по прим. 3 к Б.3 и Б.8", i+1)
			}
			continue
		}
		if p.Shape == "gable" && p.Angle >= 30 {
			return s, fmt.Errorf("Кровля %d: дополнительная схема рисунка Б.9 при α ≥ 30° требует проверки совместности с зонами фонаря", i+1)
		}
		if p.Shape == "gable" && p.Angle > 20 || p.Shape == "vault" && len(a.Spans) > 2 && snowVaultPartialRequired(p.Span, p.Rise) {
			return s, fmt.Errorf("Кровля %d: сочетание частичного загружения скатов/сводов и зон фонаря требует отдельной проверки", i+1)
		}
	}
	full, err := snowB7FullCases(s, a)
	if err != nil {
		return s, err
	}
	local, err := snowB7LocalCases(s, a)
	if err != nil {
		return s, err
	}
	s.Cases, err = snowB7PartialCases(a, full, total)
	if err != nil {
		return s, err
	}
	s.Cases = append(s.Cases, local...)
	return s, nil
}
func snowB7LocalCases(s SnowCalc, a SnowRoofAssembly) ([]SnowCase, error) {
	lantern, offset := -1, 0.
	for i, sp := range a.Spans {
		if sp.Roof.Shape == "skylight" {
			if lantern >= 0 {
				return nil, nil
			}
			lantern = i
		} else if lantern < 0 {
			offset += sp.Roof.Span
		}
	}
	if lantern < 0 {
		return nil, nil
	}
	sp := a.Spans[lantern]
	p := sp.Roof
	b := (p.Span - p.SkylightWidth) / 2
	left, right := offset+b, offset+b+p.SkylightWidth
	out := []SnowCase{}
	for _, side := range []struct {
		left             bool
		wall, length     float64
		start, end, step int
	}{
		{true, left, left, lantern - 1, -1, -1},
		{false, right, s.Span - right, lantern + 1, len(a.Spans), 1},
	} {
		// Only the low, unlanterned run leading to the wall in fig. B.10
		// is within this local geometry. h comes from the measured wall.
		if side.start == side.end || side.length <= 48 {
			continue
		}
		low, other := false, false
		for i := side.start; i != side.end; i += side.step {
			q := a.Spans[i].Roof
			isLow := q.Shape == "gable" && q.Angle < 15 || q.Shape == "vault" && q.Rise/q.Span < .1
			low, other = low || isLow, other || !isLow
		}
		if !low || p.LanternHeight < s.Ground/2 {
			continue
		}
		name := "справа"
		if side.left {
			name = "слева"
		}
		if other || p.Width < 21 || p.Transport != nil {
			return nil, fmt.Errorf("Б.7(б), фонарь кровли %d, %s: l′ = %s м; для разнородного или узкого нижнего покрытия, либо заданных препятствий требуется отдельная проверка по Б.8", lantern+1, name, decimalInput(side.length, 3))
		}
		part := func(q SnowRoofPart, length float64) SnowTransportProfile {
			return SnowTransportProfile{Length: length, Shape: q.Shape, Span: q.Span, Angle: q.Angle, Rise: q.Rise}
		}
		lowerShape := sp.LanternBase
		if lowerShape == "" {
			lowerShape = "gable"
		}
		lower := SnowRoofPart{Shape: lowerShape, Span: side.length, Width: p.Width}
		near := part(p, b)
		near.Shape = lowerShape
		g := SnowTransportGeometry{Profiles: []SnowTransportProfile{near}}
		for i := side.start; i != side.end; i += side.step {
			q := a.Spans[i].Roof
			if q.Transport != nil {
				return nil, fmt.Errorf("Б.7(б), кровля %d: заданные препятствия снегопереносу требуют отдельного расчёта", i+1)
			}
			g.Profiles = append(g.Profiles, part(q, q.Span))
		}
		lower.Transport = &g
		// The top of the closed lantern is the upper surface immediately
		// across the vertical wall. Its full transverse catchment is a.
		upper := SnowRoofPart{Shape: "gable", Span: p.SkylightWidth, Width: p.Width,
			Angle: math.Atan2(2*p.LanternRise, p.SkylightWidth) * 180 / math.Pi}
		step := s
		step.Shape, step.H, step.StepGap, step.LowerCanopy = "step", p.LanternHeight, 0, false
		step.UpperRoof, step.LowerRoof = upper, lower
		v, err := snowB8Compute(step)
		if err != nil {
			return nil, fmt.Errorf("Б.7(б), фонарь кровли %d, %s: %w", lantern+1, name, err)
		}
		profile := snowB8DriftProfile(side.length, 0, v)
		if side.left {
			profile = snowMirrorIntervals(profile, side.wall)
		} else {
			for i := range profile {
				profile[i].X1 += side.wall
				profile[i].X2 += side.wall
			}
		}
		note := fmt.Sprintf("Фонарь кровли %d, %s. l′ = %s м по рисунку Б.10. В схеме Б.11,а верхнее покрытие — верх фонаря шириной a; нижнее — непрерывный участок до кромки здания. h=%s м; l′₁=%s м; l′₂=%s м; m₁=%s; m₂=%s; μ₀=%s; μ=%s; μ₁=%s; b=%s м. Эпюра относится только к указанному нижнему участку; другие части покрытия загружаются по собственным схемам.",
			lantern+1, name, decimalInput(side.length, 3), decimalInput(v.h, 3),
			decimalInput(v.l1, 3), decimalInput(v.l2, 3), decimalInput(v.m1, 3), decimalInput(v.m2, 3),
			decimalInput(v.raw, 4), decimalInput(v.peak, 4), decimalInput(v.bg, 4), decimalInput(v.b, 3))
		c := snowCase(fmt.Sprintf("Местное загружение Б.7(б), кровля %d, %s", lantern+1, name), "Б.7(б), рис. Б.10; Б.8, рис. Б.11,а", note, profile...)
		c.StepDrift = true
		out = append(out, c)
	}
	return out, nil
}

func snowB7PartialCases(a SnowRoofAssembly, full []SnowCase, length float64) ([]SnowCase, error) {
	var strips [][2]float64
	start, offset := 0., 0.
	lanterns := 0
	for _, sp := range a.Spans {
		if sp.Roof.Shape == "skylight" {
			lanterns++
		}
	}
	for _, sp := range a.Spans {
		p := sp.Roof
		if p.Shape == "skylight" {
			b := (p.Span - p.SkylightWidth) / 2
			if lanterns == 1 {
				// N-02.1 uses the two strips each of width b, even if
				// the loaded full variant also includes an unlanterned span.
				strips = append(strips, [2]float64{offset, offset + b}, [2]float64{offset + b + p.SkylightWidth, offset + p.Span})
			} else {
				strips = append(strips, [2]float64{start, offset + b})
				start = offset + b + p.SkylightWidth
			}
		}
		offset += p.Span
	}
	if lanterns != 1 {
		strips = append(strips, [2]float64{start, length})
	}
	masks := snowLanternMasks(length, strips)
	if len(masks) == 0 {
		return nil, fmt.Errorf("Б.7: для %d участков число частичных загружений выходит за пределы расчётного набора", len(strips))
	}
	out := make([]SnowCase, 0, len(full)*(len(masks)+1))
	for k := 0; k < len(full); k += 3 {
		base := full[k : k+3]
		out = append(out, base...)
		for i, mask := range masks {
			var labels []string
			for j := range strips {
				if (i+1)&(1<<j) != 0 {
					labels = append(labels, fmt.Sprint(j+1))
				}
			}
			for _, c := range base {
				c.LanternGroup += " — частичное загружение участков " + strings.Join(labels, ", ")
				c.Intervals = snowNormMaskedProfile(c.Intervals, mask)
				c.Note = "Выбранные участки сохраняют исходные μ; прочие участки не загружены."
				out = append(out, c)
			}
		}
	}
	return out, nil
}
