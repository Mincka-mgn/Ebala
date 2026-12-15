package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Use the actual first nonzero endpoint in the displayed result order.
// All values are read from the saved model, without rounding.
func snow06912FirstMu(s SnowCalc, c SnowCase) (float64, bool) {
	for _, p := range c.PlanRegions {
		if p.Mu > 0 {
			return p.Mu, true
		}
		if p.MuEnd > 0 {
			return p.MuEnd, true
		}
	}
	if len(c.Polar) > 0 {
		if _, ok := snow692PolarMeridian(s, c); ok {
			a := append([]SnowPolarPoint(nil), c.Polar...)
			sort.SliceStable(a, func(i, j int) bool { return a[i].Radius < a[j].Radius })
			for _, p := range a {
				if p.Beta == 90 && p.Mu > 0 {
					return p.Mu, true
				}
			}
		}
		angles := []float64{}
		seen := map[float64]bool{}
		for _, p := range c.Polar {
			if !seen[p.Beta] {
				seen[p.Beta] = true
				angles = append(angles, p.Beta)
			}
		}
		sort.Float64s(angles)
		index := map[float64]int{}
		for i, a := range angles {
			index[a] = i
		}
		a := append([]SnowPolarPoint(nil), c.Polar...)
		sort.SliceStable(a, func(i, j int) bool {
			x, y := index[a[i].Beta]/7, index[a[j].Beta]/7
			if x != y {
				return x < y
			}
			if a[i].Radius != a[j].Radius {
				return a[i].Radius < a[j].Radius
			}
			return a[i].Beta < a[j].Beta
		})
		for _, p := range a {
			if p.Mu > 0 {
				return p.Mu, true
			}
		}
		return 0, false
	}
	if s.Shape == "dome" && len(c.Intervals) > 1 {
		_, diameter, _ := snowCaseBounds(c)
		for _, p := range c.Intervals {
			if p.X2 <= diameter/2 {
				continue
			}
			if mu := p.muAt(math.Max(p.X1, diameter/2)); mu > 0 {
				return mu, true
			}
			if p.endMu() > 0 {
				return p.endMu(), true
			}
		}
	}
	for _, p := range c.Intervals {
		if p.Mu > 0 {
			return p.Mu, true
		}
		if p.endMu() > 0 {
			return p.endMu(), true
		}
	}
	return 0, false
}
func snow06912SingleOrdinate(views []SnowLoadView) bool {
	seen := map[float64]bool{}
	for _, v := range views {
		for _, c := range v.Cases {
			for _, mu := range snow692LoadValues(c) {
				seen[mu] = true
				if len(seen) > 1 {
					return false
				}
			}
		}
	}
	return len(seen) == 1
}
func snow06912LoadSubstitution(s SnowCalc, mu float64, single bool) string {
	var b strings.Builder
	n := func(v float64) string { return word68Number(v, 3) }
	if single {
		b.WriteString(snowWordParagraph("Определяем снеговые нагрузки по полученному коэффициенту формы."))
	} else {
		b.WriteString(snowWordParagraph("Пример определения нагрузок: первая ненулевая ордината приведённой ниже таблицы."))
	}
	b.WriteString(word68Math(fmt.Sprintf("@s{S}{н}=%s·%s·%s·%s=%s кПа", n(mu), n(s.CE), n(s.CT), n(s.Ground), n(s.Q(mu)))))
	b.WriteString(word68Math(fmt.Sprintf("@s{S}{р}=%s·%s=%s кПа", n(s.Gamma), n(s.Q(mu)), n(s.QDesign(mu)))))
	if s.ReducedApplicable() {
		b.WriteString(word68Math(fmt.Sprintf("@s{S}{пониж}=0,5·%s·%s=%s кПа", n(mu), n(s.Ground), n(s.QReduced(mu)))))
	}
	return b.String()
}
func snow06912GapNote(s SnowCalc) string {
	if s.StepGap <= 1.5 || !snowHasStepGroups(s) {
		return ""
	}
	return "Разрыв δ=" + word68Number(s.StepGap, 3) + " м превышает 1,5 м. По принятому инженерному правилу взаимный снегоперенос между покрытиями не учитывается; снеговой мешок у перепада вследствие такого переноса не образуется. Независимость снеговых схем не исключает неблагоприятных сочетаний нагрузок на общие несущие конструкции."
}
