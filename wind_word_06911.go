package main

import (
	"math"
	"strings"
)

// All helpers below describe saved results only. They do not change calculations.
func wind06911Correlation(c WindCalculation, full bool) string {
	i := c.Input
	if len(c.Variants) == 0 {
		if full {
			return "Коэффициент пространственной корреляции ν определяем по таблице 11.6 СП 20.13330.2016 с билинейной интерполяцией по размерам ρ и χ; расчётная поверхность задана исходными данными."
		}
		return "Коэффициент ν относится к заданной расчётной поверхности (таблицы 11.6 и 11.7 СП 20.13330.2016)."
	}
	common := "Коэффициент пространственной корреляции ν определяем по таблице 11.6 СП 20.13330.2016 по размерам поверхности ρ и χ (таблица 11.7). "
	if full {
		common += "Между узлами таблицы применяется билинейная интерполяция. "
	}
	if i.Geometry == "free_wall" {
		return common + "Для отдельно стоящей стены ρ — длина одной зоны, χ — высота стены. Для отдельного конструктивного элемента размеры расчётной поверхности уточняются."
	}
	if i.Geometry == "building" {
		common += "Для боковых зон A/B/C ρ = 0,4 длины зоны, для наветренной и подветренной стен D/E ρ — ширина стены, χ для стен — полная высота. "
		if i.RoofRise >= 0 {
			common += "Для кровли ρ и χ — размеры одного участка в горизонтальной проекции. "
			if i.RoofRise > 0 {
				common += "Для наклонного покрытия необходимо подтвердить применимость этой проекции. "
			}
		}
		return common + "Для отдельного конструктивного элемента размеры расчётной поверхности уточняются."
	}
	return common
}

func wind06911Applicability(c WindCalculation, full bool) string {
	i := c.Input
	if i.PulseMode == "mean" {
		return "Рассчитана только средняя составляющая ветровой нагрузки. Для определения пульсационной составляющей и полной ветровой нагрузки рекомендуется использовать расчётные комплексы, позволяющие определять собственные частоты колебаний сооружения."
	}
	if i.PulseMode != "nonresonant" {
		return "Пульсационная составляющая определена в сохранённом динамическом расчёте."
	}
	prefix := "Пульсационная и полная ветровые нагрузки получены по упрощённой методике (формула (11.5) СП 20.13330.2016). "
	freq := true
	check := func(q WindCalculation) {
		if !(q.Input.Frequency > 0 && q.Result.FLim > 0 && q.Input.Frequency > q.Result.FLim) {
			freq = false
		}
		for _, p := range q.Profile {
			if !(p.Result.FLim > 0 && q.Input.Frequency > p.Result.FLim) {
				freq = false
			}
		}
	}
	if len(c.Variants) == 0 {
		check(c)
	} else {
		for _, v := range c.Variants {
			for _, z := range v.Zones {
				check(z.Calculation)
			}
		}
	}
	condition := "Значения пульсационной и полной нагрузок применимы при f₁ > f_lim по п. 11.1.8а; условие не подтверждено имеющимися исходными данными."
	if freq {
		condition = "Для сохранённых расчётных поверхностей условие f₁ > f_lim по п. 11.1.8а выполнено по заданной частоте и вычисленным предельным значениям."
	}
	if !full {
		if !freq && i.Geometry == "building" && i.Height <= 40 && (i.Terrain == "A" || i.Terrain == "B") {
			condition += " Допускается применение при подтверждении условий примечания 1 к п. 11.1.8."
		}
		return prefix + condition
	}
	prefix += condition + " Предельная частота определяется по п. 11.1.10. "
	if i.Geometry != "building" {
		return prefix + "Примечание 1 к п. 11.1.8 к данному сооружению не относится."
	}
	if i.Height > 40 || i.Terrain == "C" {
		return prefix + "Примечание 1 к п. 11.1.8 к рассматриваемому зданию неприменимо по высоте или типу местности."
	}
	return prefix + "По примечанию 1 к п. 11.1.8 формулу (11.5) также допускается применять для многоэтажных железобетонных зданий высотой до 40 м и одноэтажных железобетонных производственных зданий до 36 м с отношением высоты к пролёту менее 1,5, в местности А или В. Выполнение условий примечания 1 не подтверждено: конструктивная система и пролёт для этой проверки не заданы."
}
func wind06911RowsHaveArrow(rows [][]string) bool {
	for _, r := range rows {
		for _, s := range r {
			if strings.Contains(s, "→") {
				return true
			}
		}
	}
	return false
}
func wind06911PressureNotes(c WindCalculation) string {
	arrow, jump := false, false
	visit := func(q WindCalculation) {
		p := wind696Points(q)
		values := wind698Values(q.Input.PulseMode)
		for _, g := range wind697Groups(p, values, q.Input.PulseMode == "mean" && q.Input.KMode != "formula") {
			a, b := values(p[g[0]].Result), values(p[g[1]].Result)
			for k, x := range a {
				if math.Abs(x-b[k]) > 1e-10 {
					arrow = true
				}
			}
		}
		for j := 1; j < len(p); j++ {
			if math.Abs(p[j].Z-p[j-1].Z) < 1e-8 {
				a, b := values(p[j-1].Result), values(p[j].Result)
				for k, x := range a {
					if math.Abs(x-b[k]) > 1e-10 {
						jump = true
					}
				}
			}
		}
	}
	if len(c.Variants) == 0 {
		visit(c)
	} else {
		for _, v := range c.Variants {
			for _, z := range v.Zones {
				visit(z.Calculation)
			}
		}
	}
	var notes []string
	if arrow {
		notes = append(notes, "В таблицах давления стрелка обозначает линейное изменение нагрузки между границами указанного участка.")
	}
	if jump {
		notes = append(notes, "На границах скачка давления приведены значения с обеих сторон (снизу и сверху).")
	}
	return strings.Join(notes, " ")
}

func wind06911HasBoundary(v WindVariant) bool {
	for _, z := range v.Zones {
		if z.Surface == "roof" && z.Calculation.Input.RoofBoundaryDeg != nil {
			return true
		}
	}
	return false
}
func wind06911VariantText(v WindVariant, alt string, previous []string) string {
	var zones []WindZoneCalculation
	for _, z := range v.Zones {
		if z.Surface == "roof" && z.Alternative == alt {
			zones = append(zones, z)
		}
	}
	if len(zones) == 0 {
		return ""
	}
	i := zones[0].Calculation.Input
	branch := i.RoofBranch
	if branch == "" {
		branch = alt
	}
	actual := windWordFmt(i.RoofPitchDeg, 1)
	var note string
	if i.RoofBoundaryDeg != nil {
		a, b := windWordFmt(i.RoofPitchDeg, 1), windWordFmt(*i.RoofBoundaryDeg, 1)
		note = "Дополнительное загружение, рекомендуемое к проверке. Фактический угол " + a + "° отличается не более чем на ±0,5° от нормативного граничного угла " + b + "°. Коэффициенты cₑ определяем для граничного угла по варианту " + branch + " таблицы " + i.AeroTable + ", сохраняя фактические размеры сооружения. Проверка этого загружения не является обязательной по СП."
	} else {
		note = "Основное загружение: коэффициенты cₑ определены для фактического угла " + actual + "°, вариант " + branch + " таблицы " + i.AeroTable + "."
	}
	// Explain near-equal printed values only if all coefficients round alike.
	for _, p := range previous {
		prior := map[string]float64{}
		for _, z := range v.Zones {
			if z.Surface == "roof" && z.Alternative == p {
				prior[z.Code] = z.Calculation.Result.C
			}
		}
		if len(prior) != len(zones) {
			continue
		}
		samePrinted, exact := true, true
		var diff []string
		for _, z := range zones {
			x, ok := prior[z.Code]
			y := z.Calculation.Result.C
			if !ok || wind696Number(x) != wind696Number(y) {
				samePrinted = false
				break
			}
			if x != y {
				exact = false
				a, b := word68Boundary(x, y, 3)
				diff = append(diff, "зона "+z.Code+": "+a+" и "+b)
			}
		}
		if samePrinted {
			if exact {
				note += " Коэффициенты совпадают с вариантом " + p + " точно; это самостоятельное загружение."
			}
			if !exact {
				note += " После округления коэффициенты совпадают с вариантом " + p + ", но исходные значения различаются (" + strings.Join(diff, "; ") + ")."
			}
		}
	}
	return note
}
