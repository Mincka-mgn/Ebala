package main

import (
	"fmt"
	"math"
)

// SnowRoofAssembly is ordered left to right. Joins[i] connects Spans[i]
// and Spans[i+1]. It is a geometry model, not an assertion of normative
// applicability. Legacy one/two-roof calculations remain unchanged.
type SnowRoofAssembly struct {
	Spans []SnowAssemblySpan `json:"spans"`
	Joins []SnowRoofJoin     `json:"joins,omitempty"`
}

type SnowAssemblySpan struct {
	Roof           SnowRoofPart `json:"roof"`
	LanternBase    string       `json:"lantern_base,omitempty"` // gable (legacy), vault
	RidgeEquipment bool         `json:"ridge_equipment,omitempty"`
}

type SnowRoofJoin struct {
	Gap         float64 `json:"gap_m,omitempty"`
	LowerCanopy bool    `json:"lower_canopy,omitempty"`
}

func snowAssemblyClonePart(p SnowRoofPart) SnowRoofPart {
	if p.Transport != nil {
		g := *p.Transport
		g.Profiles = append([]SnowTransportProfile(nil), g.Profiles...)
		p.Transport = &g
	}
	return p
}

func (a SnowRoofAssembly) clone() SnowRoofAssembly {
	out := SnowRoofAssembly{Spans: append([]SnowAssemblySpan(nil), a.Spans...), Joins: append([]SnowRoofJoin(nil), a.Joins...)}
	for i := range out.Spans {
		out.Spans[i].Roof = snowAssemblyClonePart(out.Spans[i].Roof)
	}
	return out
}

func snowAssemblyRoofSupported(shape string) bool {
	switch shape {
	case "flat", "mono", "gable", "vault", "skylight":
		return true
	}
	return false
}

func snowAssemblyFromLegacy(s SnowCalc) (SnowRoofAssembly, error) {
	if s.RoofAssembly != nil {
		return s.RoofAssembly.clone(), nil
	}
	if !snowAssemblyRoofSupported(s.Shape) {
		return SnowRoofAssembly{}, fmt.Errorf("Тип покрытия не входит в конструктор отдельных пролётов")
	}
	p := SnowRoofPart{Shape: s.Shape, Span: s.Span, Width: s.Width, Angle: s.Angle, Rise: s.Rise, SlopeMode: s.SlopeMode, RoofHeight: s.RoofHeight, SkylightWidth: s.SkylightWidth, LanternHeight: s.H, LanternRise: s.LanternRise, WarmRoof: s.WarmRoof, Transport: s.LeftTransport}
	a := SnowRoofAssembly{Spans: []SnowAssemblySpan{{Roof: snowAssemblyClonePart(p), RidgeEquipment: s.RidgeEquipment}}}
	if s.RightRoof != nil && s.RightRoof.Shape != "none" {
		a.Spans = append(a.Spans, SnowAssemblySpan{Roof: snowAssemblyClonePart(*s.RightRoof)})
		a.Joins = append(a.Joins, SnowRoofJoin{Gap: s.StepGap, LowerCanopy: s.LowerCanopy})
	}
	return a, nil
}

// Add/remove operate only on the end; each span owns its parameters.
func (a *SnowRoofAssembly) appendSpan(p SnowAssemblySpan, j SnowRoofJoin) {
	if len(a.Spans) > 0 {
		a.Joins = append(a.Joins, j)
	}
	p.Roof = snowAssemblyClonePart(p.Roof)
	a.Spans = append(a.Spans, p)
}

func (a *SnowRoofAssembly) removeLast() bool {
	if len(a.Spans) <= 1 {
		return false
	}
	a.Spans = a.Spans[:len(a.Spans)-1]
	a.Joins = a.Joins[:len(a.Spans)-1]
	return true
}

func (a SnowRoofAssembly) pairStart(index int) int {
	last := len(a.Spans) - 2
	if last < 0 {
		last = 0
	}
	if index < 0 {
		return 0
	}
	if index > last {
		return last
	}
	return index
}

func (a SnowRoofAssembly) validateTopology() error {
	if len(a.Spans) < 1 || len(a.Joins) != len(a.Spans)-1 {
		return fmt.Errorf("Неверное число пролётов или сопряжений")
	}
	for i, p := range a.Spans {
		if !snowAssemblyRoofSupported(p.Roof.Shape) {
			return fmt.Errorf("Кровля %d: неподдерживаемый тип", i+1)
		}
		if p.LanternBase != "" && (p.Roof.Shape != "skylight" || (p.LanternBase != "gable" && p.LanternBase != "vault")) {
			return fmt.Errorf("Кровля %d: неверный профиль под фонарём", i+1)
		}
	}
	for i, j := range a.Joins {
		if !num(j.Gap) || j.Gap < 0 {
			return fmt.Errorf("Сопряжение %d–%d: разрыв должен быть неотрицательным", i+1, i+2)
		}
	}
	return nil
}

// Legacy projection is deliberately limited to geometries already represented
// by the old input model; no truncation of 3+ span data is permitted.
func snowAssemblyLegacy(s SnowCalc, a SnowRoofAssembly) (SnowCalc, error) {
	if err := a.validateTopology(); err != nil {
		return s, err
	}
	if len(a.Spans) > 2 {
		return s, fmt.Errorf("Нельзя преобразовать более двух пролётов в старую модель")
	}
	for _, p := range a.Spans {
		if p.LanternBase == "vault" {
			return s, fmt.Errorf("Свод с фонарём не представим в старой модели")
		}
	}
	p := snowAssemblyClonePart(a.Spans[0].Roof)
	s.Shape, s.Span, s.Width, s.Angle, s.Rise, s.SlopeMode, s.RoofHeight = p.Shape, p.Span, p.Width, p.Angle, p.Rise, p.SlopeMode, p.RoofHeight
	s.SkylightWidth, s.H, s.LanternRise, s.WarmRoof, s.LeftTransport = p.SkylightWidth, p.LanternHeight, p.LanternRise, p.WarmRoof, p.Transport
	s.RidgeEquipment = a.Spans[0].RidgeEquipment
	s.RoofAssembly = nil
	s.RightRoof = nil
	s.StepGap = 0
	s.LowerCanopy = false
	if len(a.Spans) == 2 {
		r := snowAssemblyClonePart(a.Spans[1].Roof)
		s.RightRoof = &r
		s.StepGap = a.Joins[0].Gap
		s.LowerCanopy = a.Joins[0].LowerCanopy
	}
	return s, nil
}

// B.7(a), full arrangements only. This helper is NOT the complete B.7
// calculation. Local B.7(b)/B.8 and partial-loading arrangements are separate.
// Restrict the mixed gable case to the two-span arrangement of fig. B.10;
// the application of B.5 variant 2 to interior unlanterned gables is not
// inferred here. All-lantern assemblies and the two-span mixed vault case
// use the full variants specified by B.7(a).
func snowB7FullCases(s SnowCalc, a SnowRoofAssembly) ([]SnowCase, error) {
	if err := a.validateTopology(); err != nil {
		return nil, err
	}
	if len(a.Spans) < 2 || !num(s.Ground) || s.Ground <= 0 {
		return nil, fmt.Errorf("Б.7: нужны не менее двух пролётов и Sg>0")
	}
	lanterns := 0
	profile := ""
	mixedProfile := false
	width := a.Spans[0].Roof.Width
	alt := false
	for i, sp := range a.Spans {
		p := sp.Roof
		if !num(p.Span) || p.Span <= 0 || !num(p.Width) || p.Width <= 0 || math.Abs(p.Width-width) > 1e-6 {
			return nil, fmt.Errorf("Б.7: кровля %d — нужны положительные размеры и совпадающие торцы", i+1)
		}
		base := p.Shape
		if base == "skylight" {
			lanterns++
			base = sp.LanternBase
			if base == "" {
				base = "gable"
			}
			if !num(p.SkylightWidth) || p.SkylightWidth <= 0 || p.SkylightWidth >= p.Span || !num(p.LanternHeight) || p.LanternHeight <= 0 || !num(p.LanternRise) || p.LanternRise < 0 {
				return nil, fmt.Errorf("Б.7: кровля %d — неверная геометрия фонаря", i+1)
			}
			x := s
			x.Span = p.Span
			x.SkylightWidth = p.SkylightWidth
			x.H = p.LanternHeight
			x.LanternRise = p.LanternRise
			if snowLanternFactors(x).mu3 < 1 {
				alt = true
			}
		}
		if base != "gable" && base != "vault" {
			return nil, fmt.Errorf("Б.7: кровля %d — допустимы двускатный или сводчатый профиль", i+1)
		}
		mixedProfile = mixedProfile || profile != "" && base != profile
		profile = base
		if base == "vault" && (!num(p.Rise) || p.Rise <= 0 || p.Rise > p.Span/2) {
			return nil, fmt.Errorf("Б.7: кровля %d — неверный подъём свода", i+1)
		}
		if base == "gable" && (!num(p.resolvedAngle()) || p.resolvedAngle() < 0 || p.resolvedAngle() >= 90) {
			return nil, fmt.Errorf("Б.7: кровля %d — неверный уклон", i+1)
		}
		if i > 0 && (a.Joins[i-1].Gap != 0 || a.Joins[i-1].LowerCanopy) {
			return nil, fmt.Errorf("Б.7: разрывы и навесы требуют отдельной схемы")
		}
	}
	if lanterns == 0 {
		return nil, fmt.Errorf("Б.7: необходим продольный фонарь")
	}
	if mixedProfile && lanterns != len(a.Spans) {
		return nil, fmt.Errorf("Б.7: смешение двускатных и сводчатых профилей с участками без фонаря требует отдельного выбора схем")
	}
	if len(a.Spans) > 2 && lanterns != len(a.Spans) {
		if lanterns != 1 {
			return nil, fmt.Errorf("Б.7: для смешанного набора с несколькими фонарями требуется проверить границы совместных зон")
		}
		for i, sp := range a.Spans {
			p := sp.Roof
			if p.Shape == "gable" && p.resolvedAngle() >= 15 || p.Shape == "vault" && p.Rise/p.Span > .1 {
				return nil, fmt.Errorf("Б.7, кровля %d: для трёх и более разнородных пролётов выбор неравномерных вариантов Б.5/Б.6 требует проверки", i+1)
			}
		}
	}
	out := []SnowCase{}
	for v := 1; v <= 3; v++ {
		if v == 3 && !alt {
			continue
		}
		title := fmt.Sprintf("Б.7. Вариант %d", v)
		if v == 2 && alt {
			title = "Б.7. Вариант 2. Реализация А"
		}
		if v == 3 {
			title = "Б.7. Вариант 2. Реализация Б"
		}
		for _, z := range []string{"A", "B", "C"} {
			parts := []SnowInterval{}
			offset := 0.
			for i, sp := range a.Spans {
				p := sp.Roof
				L := p.Span
				local := []SnowInterval{snowMuInterval(0, L, 1)}
				if p.Shape == "skylight" {
					x := s
					x.Span = L
					x.SkylightWidth = p.SkylightWidth
					x.H = p.LanternHeight
					x.LanternRise = p.LanternRise
					f := snowLanternFactors(x)
					mu := f.mu3
					if v == 3 {
						mu = math.Max(1, mu)
					}
					if v == 1 && z == "C" {
						local = []SnowInterval{snowMuInterval(0, f.b, f.mu2), snowMuInterval(f.b, f.b+f.a, f.mu1), snowMuInterval(f.b+f.a, L, f.mu2)}
					} else if v > 1 && z == "A" {
						local = []SnowInterval{snowMuInterval(0, f.b-f.b1, 1), snowMuInterval(f.b-f.b1, f.b+f.a+f.b1, mu), snowMuInterval(f.b+f.a+f.b1, L, 1)}
					} else if v > 1 && z == "C" {
						local = []SnowInterval{snowMuInterval(0, f.b-f.b1, 1), snowMuInterval(f.b-f.b1, f.b, mu), snowMuInterval(f.b, f.b+f.a, 0), snowMuInterval(f.b+f.a, f.b+f.a+f.b1, mu), snowMuInterval(f.b+f.a+f.b1, L, 1)}
					}
				} else if v > 1 {
					if p.Shape == "gable" && p.resolvedAngle() >= 15 {
						m1, m2 := .6, 1.4
						if i == 1 {
							m1, m2 = m2, m1
						}
						local = []SnowInterval{snowMuInterval(0, L/2, m1), snowMuInterval(L/2, L, m2)}
					} else if p.Shape == "vault" && p.Rise/L > .1 {
						local = []SnowInterval{snowLinearInterval(0, L/2, 2, 0), snowLinearInterval(L/2, L, 0, 2)}
					}
				}
				for _, in := range snowLanternClean(local) {
					in.X1 += offset
					in.X2 += offset
					parts = append(parts, in)
				}
				offset += L
			}
			c := snowCase("Зона "+z, "Б.7(а), рис. Б.10; Б.3, Б.5, Б.6", "Полное загружение: зоны A, B, C рассматриваются совместно.", parts...)
			c.LanternGroup = title
			c.LanternZone = z
			out = append(out, c)
		}
	}
	return out, nil
}
