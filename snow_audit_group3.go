package main

import (
	"math"
	"strings"
)

// Materialize exactly the verified A/B/C sections formerly added by presentation.
func snowLanternComplete(s SnowCalc, cases []SnowCase) []SnowCase {
	s.Cases = cases
	var out []SnowCase
	for _, v := range snowPresentations(s) {
		group := v.Title
		if strings.HasPrefix(group, "Загружение ") {
			if i := strings.Index(group, ". "); i >= 0 {
				group = group[i+2:]
			}
		}
		for j, c := range v.Cases {
			if j < len(v.Zones) {
				c.LanternGroup = group
				c.LanternZone = v.Zones[j]
			}
			out = append(out, c)
		}
	}
	return out
}

// Keep complete local groups when shared longitudinal zones are not established.
func snowPairLocalCases(s SnowCalc, left, right SnowRoofPart, lc, rc []SnowCase, independent bool) []SnowCase {
	var out []SnowCase
	for i, part := range []SnowRoofPart{left, right} {
		p := part
		group := []string{"Левое покрытие", "Правое покрытие"}[i]
		if independent {
			group += " (независимое)"
		}
		x := snowPartCalc(s, p)
		if i == 0 {
			x.Cases = lc
		} else {
			x.Cases = rc
		}
		// A newly separated non-lantern roof keeps every numerical case,
		// including the mirrored vault profiles omitted by presentation.
		if p.Shape != "skylight" {
			for _, c := range x.Cases {
				c.LocalRoof = &p
				c.RoofGroup = group
				out = append(out, c)
			}
			continue
		}
		for _, v := range snowPresentations(x) {
			for j, c := range v.Cases {
				c.LocalRoof = &p
				c.RoofGroup = group
				if j < len(v.Zones) {
					c.LanternGroup = group + " · " + v.Title
					c.LanternZone = v.Zones[j]
				}
				out = append(out, c)
			}
		}
	}
	return out
}

// SN-014: standard B.5/B.6 calculations already exist; do not present
// isolated profiles as a complete solution for arbitrary adjoining roofs.
func snowPairWarning(s SnowCalc) string {
	if snowGeneralPairApplied(s) || snowB7Applied(s) {
		return ""
	}
	if _, ok := snowStandardPair(s); ok {
		if snowStandardPairApplied(s) {
			return ""
		}
		return "ВНИМАНИЕ: сохранённый результат одинаковых смежных пролётов требует повторного расчёта по Б.5/Б.6."
	}
	if s.RoofAssembly != nil || s.RightRoof == nil || s.RightRoof.Shape == "none" {
		return ""
	}
	snowResolveSlope(&s)
	l := SnowRoofPart{Shape: s.Shape, Span: s.Span, Width: s.Width, Angle: s.Angle, Rise: s.Rise, SlopeMode: s.SlopeMode, RoofHeight: s.RoofHeight}
	r := *s.RightRoof
	le, re := snowEdgeAtAbutment(l, true), r.EdgeLevel
	if r.RoofHeight > 0 {
		re = snowEdgeAtAbutment(r, false)
	} else if r.EdgeLevel == 0 {
		re = le
	}
	if s.StepGap > 0 || math.Abs(le-re) >= s.Ground/2 {
		return ""
	}
	if s.StepGap == 0 && l.Shape == "skylight" && r.Shape == "skylight" && math.Abs(l.Width-r.Width) <= 1e-6 {
		return ""
	}
	if s.StepGap == 0 && l.Shape == r.Shape && math.Abs(l.Span-r.Span) <= 1e-6 && math.Abs(l.Width-r.Width) <= 1e-6 {
		if l.Shape == "gable" && math.Abs(l.Angle-r.resolvedAngle()) <= 1e-6 {
			return "ВНИМАНИЕ: расчёт пары не является полным нормативным расчётом. Для двух одинаковых двускатных пролётов выберите штатную форму «Двух- и многопролётное (двускатное)», число пролётов 2 (Б.5, рисунки Б.8 и Б.9). Общие нормативные схемы здесь не сформированы."
		}
		if l.Shape == "vault" && math.Abs(l.Rise-r.Rise) <= 1e-6 {
			return "ВНИМАНИЕ: расчёт пары не является полным нормативным расчётом. Для двух одинаковых сводчатых пролётов выберите штатную форму «Двух- и многопролётное (сводчатое)», число пролётов 2 (Б.6, рисунок Б.9). Общие нормативные схемы здесь не сформированы."
		}
	}
	if l.Shape == "skylight" || r.Shape == "skylight" {
		return "ВНИМАНИЕ: расчёт пары неполон. Самостоятельные полные группы покрытий приведены раздельно; совпадение продольных зон и совместность устанавливает инженер (Н-02.3). Общие схемы Б.7, в том числе дополнительный занос при l′>48 м, автоматически не формируются."
	}
	return "ВНИМАНИЕ: расчёт пары неполон. Представлены отдельные комбинации локальных профилей; полнота общих схем и неблагоприятных сочетаний по пп. 10.3–10.4 и приложению Б СП не подтверждена. Не использовать как завершённый нормативный расчёт без отдельного обоснования."
}

// SN-014: exact standard pairs use the same generator and environment as
// the two-bay template. Keep the original geometry in the saved calculation.
func snowStandardPair(s SnowCalc) (SnowCalc, bool) {
	if s.RoofAssembly != nil || s.RightRoof == nil || s.StepGap != 0 {
		return s, false
	}
	if s.Shape != "gable" && s.Shape != "vault" {
		return s, false
	}
	snowResolveSlope(&s)
	r := *s.RightRoof
	if r.Shape != s.Shape || !num(r.Span) || r.Span <= 0 || s.Span <= 0 || s.Width <= 0 {
		return s, false
	}
	if r.Width == 0 {
		r.Width = s.Width
	}
	if (s.LeftTransport != nil && s.LeftTransport.SolidParapetHeight > 0) || (r.Transport != nil && r.Transport.SolidParapetHeight > 0) {
		return s, false
	}
	if s.Span != r.Span || s.Width != r.Width {
		return s, false
	}
	l := SnowRoofPart{Shape: s.Shape, Span: s.Span, Angle: s.Angle, Rise: s.Rise, SlopeMode: s.SlopeMode, RoofHeight: s.RoofHeight}
	le, re := snowEdgeAtAbutment(l, true), r.EdgeLevel
	if r.RoofHeight > 0 {
		re = snowEdgeAtAbutment(r, false)
	} else if r.EdgeLevel == 0 {
		re = le
	}
	if !num(le) || !num(re) || math.Abs(le-re) > 1e-6 {
		return s, false
	}
	if s.Shape == "gable" {
		if !num(s.Angle) || s.Angle < 0 || s.Angle >= 90 || s.Angle != r.resolvedAngle() {
			return s, false
		}
		s.Shape = "multi_gable"
	} else {
		if !num(s.Rise) || s.Rise <= 0 || s.Rise > s.Span/2 || s.Rise != r.Rise {
			return s, false
		}
		s.Shape = "multi_vault"
	}
	s.WarmRoof = s.WarmRoof && r.WarmRoof
	s.RidgeEquipment = false
	s.RightRoof = nil
	s.Count = 2
	return s, true
}
func snowStandardPairApplied(s SnowCalc) bool {
	m, ok := snowStandardPair(s)
	if !ok || len(s.Cases) == 0 {
		return false
	}
	source := "рисунок Б.8, вариант 1"
	if m.Shape == "multi_vault" {
		source = "рисунок Б.9, вариант 1"
	}
	return strings.Contains(s.Cases[0].Source, source)
}
func snowStandardPairNote(s SnowCalc) string {
	if snowGeneralPairApplied(s) {
		return "Применено инженерное обобщение Б.5/Б.6: фактические границы пролётов, применимость по максимальному уклону или f/l. Малый перепад h<Sg/2 рассматривается как общая кровля; ce=1 для неидентичных геометрий."
	}
	if snowB7Applied(s) {
		return "Общие загружения по Б.7; зоны A, B, C действуют совместно. Местный занос Б.7б — самостоятельная схема."
	}
	if !snowStandardPairApplied(s) {
		return ""
	}
	m, _ := snowStandardPair(s)
	clause := "Б.5"
	if m.Shape == "multi_vault" {
		clause = "Б.6"
	}
	return "Два одинаковых смежных пролёта: применена единая нормативная схема " + clause + " (тот же алгоритм, что у штатного двухпролётного покрытия)."
}
