package main

import (
	"fmt"
	"strings"
)

const snowStepConcurrence = "Каждое загружение верхнего покрытия рассматривается совместно с каждым загружением нижнего покрытия. Местная эпюра снегового мешка является самостоятельным вариантом нижнего покрытия и не прибавляется к его обычным эпюрам."
const snowStepIndependent = "При разрыве между покрытиями более 1,5 м нагрузки определены независимо; для общих несущих конструкций рассматриваются неблагоприятные сочетания."

func snowPartCalc(s SnowCalc, p SnowRoofPart) SnowCalc {
	s.Shape = p.Shape
	s.LongitudinalSteps = p.LongitudinalSteps
	s.Span = p.Span
	s.RightRoof = nil
	s.Angle = p.resolvedAngle()
	s.Rise = p.Rise
	s.SlopeMode = "angle"
	if p.Width > 0 {
		s.Width = p.Width
	}
	if p.RoofHeight > 0 {
		s.RoofHeight = p.RoofHeight
	}
	s.H = p.LanternHeight
	s.SkylightWidth = p.SkylightWidth
	s.LanternRise = p.LanternRise
	s.RidgeEquipment = p.Shape == "gable" && p.RidgeEquipment
	s.WarmRoof = p.WarmRoof
	s.StepGap = 0
	s.StepWallAtRight = false
	s.LowerCanopy = false
	if p.Shape == "multi_gable" || p.Shape == "multi_vault" || p.Shape == "shed" {
		s.Count = p.Count
		if s.Count >= 2 {
			s.Span = p.Span / float64(s.Count)
		}
	}
	return s
}
func snowCaseCalc(s SnowCalc, c SnowCase) SnowCalc {
	if c.LocalRoof != nil {
		s = snowPartCalc(s, *c.LocalRoof)
	}
	if c.CaseCE != nil {
		s.CE = *c.CaseCE
	}
	if c.CaseCT != nil {
		s.CT = *c.CaseCT
	}
	return s
}
func snowStepGroups(s SnowCalc) ([]SnowCase, error) {
	upper, lower := s.stepRoofs()
	out := []SnowCase{}
	appendRoof := func(p SnowRoofPart, group string) error {
		x := snowPartCalc(s, p)
		cases, e := snowCases(x)
		if e != nil {
			return e
		}
		if p.Shape == "skylight" {
			x.Cases = cases
			for _, v := range snowPresentations(x) {
				for j, c := range v.Cases {
					if len(v.Zones) > 0 {
						c.LanternGroup = group + " · " + v.Title
						c.LanternZone = v.Zones[j]
					}
					c.LocalRoof = &p
					c.RoofGroup = group
					out = append(out, c)
				}
			}
		} else {
			for _, c := range cases {
				c.LocalRoof = &p
				c.RoofGroup = group
				out = append(out, c)
			}
		}
		return nil
	}
	upperGroup, lowerGroup := "Верхнее покрытие", "Нижнее покрытие"
	if s.StepGap > 1.5 {
		upperGroup = "Верхнее покрытие (независимое)"
		lowerGroup = "Нижнее покрытие (независимое)"
	}
	if s.Shape == "step" && upper.Span > 0 {
		if e := appendRoof(upper, upperGroup); e != nil {
			return nil, fmt.Errorf("верхнее покрытие: %w", e)
		}
	}
	if s.Shape == "wall" && lower.Shape == "flat" {
		out = append(out, snowCase("1. Основное загружение нижнего покрытия", "Б.8, перечисление а; Б.1", "Без местного заноса", snowMuInterval(0, lower.Span, 1)))
	} else if e := appendRoof(lower, lowerGroup); e != nil {
		return nil, fmt.Errorf("нижнее покрытие: %w", e)
	}
	variants, e := snowB8Variants(s)
	if e != nil {
		return nil, e
	}
	for _, item := range variants {
		v := item.result
		parts := snowB8DriftProfile(lower.Span, s.StepGap, v)
		if len(parts) == 0 {
			continue
		}
		side := "слева"
		if s.StepWallAtRight {
			parts = snowMirrorIntervals(parts, lower.Span)
			side = "справа"
		}
		note := fmt.Sprintf("h=%.3f м; h₅=min(h;8)=%.3f м; l′₁=%.3f м; l′₂=%.3f м; m₁=%.4f; m₂=%.4f; μ₀=1+(%.4f+%.4f)/%.3f=%.4f; b=%.4f м (по исходному μ₀); μ=%.4f после ограничения; μ₁=%.4f; δ=%.3f м. Перепад от стены %s, локальная эпюра нижнего покрытия.", v.h, v.h5, v.l1, v.l2, v.m1, v.m2, v.contrib1, v.contrib2, v.h5, v.raw, v.b, v.peak, v.bg, s.StepGap, side)
		title := "У высокой стены / перепада"
		if item.zone != "" {
			title += " · " + item.zone
			note += " " + item.zone
		}
		if trace := snowTransportTrace(snowTransportDefault(upper), v.l1); trace != "" {
			note += " Вклад участков верхнего покрытия (до учёта сплошного парапета): " + trace + "."
		}
		if lower.Width >= 21 {
			if trace := snowTransportTrace(snowTransportDefault(lower), v.l2); trace != "" {
				note += " Вклад участков нижнего покрытия: " + trace + "."
			}
		}
		c := snowCase(title, "СП 20.13330.2016, Б.8, рисунок Б.11; формулы (Б.5)–(Б.6)", note, parts...)
		c.LocalRoof = &lower
		c.RoofGroup = lowerGroup
		c.StepDrift = true
		out = append(out, c)
	}
	if s.Shape == "wall" {
		// The B.3 auxiliary wall solver is lower-only; no paired semantics.
		for i := range out {
			out[i].RoofGroup = ""
			out[i].LocalRoof = nil
		}
	}
	return out, nil
}
func snowHasStepGroups(s SnowCalc) bool {
	for _, c := range s.Cases {
		if c.RoofGroup != "" {
			return true
		}
	}
	return false
}
func snowStepRule(s SnowCalc) string {
	if s.Shape == "double_step" {
		return snowDoubleStepRule
	}
	if s.StepGap > 1.5 {
		return snowStepIndependent
	}
	if snowPairWarning(s) != "" {
		return "Самостоятельные загружения покрытий не образуют автоматически нормативные сочетания. Совместность устанавливает инженер."
	}
	if snowRidgeNotice(s) != "" {
		return "Обычные эпюры нижнего покрытия и местный снеговой мешок являются альтернативами. Совместность эпюр верхнего и нижнего покрытий определяется отдельно с учётом направления снегопереноса; СП не устанавливает универсального правила сочетания варианта 3 Б.1 с Б.8."
	}
	return snowStepConcurrence
}
func snowLocalGroupTitle(c SnowCase) string {
	if c.RoofGroup == "" {
		return c.Title
	}
	if strings.HasPrefix(c.Title, c.RoofGroup) {
		return c.Title
	}
	return c.RoofGroup + " · " + c.Title
}
