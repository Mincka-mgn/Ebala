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
		if !independent && p.Shape != "skylight" {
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
	if s.StepGap > 1.5 || math.Abs(le-re) > 1e-6 {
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
