package main

import (
	"fmt"
	"regexp"
	"strings"
)

// These are Word presentation helpers; the saved numbers and Excel exports
// continue to use their existing paths.
var word06914Decimal = regexp.MustCompile("[0-9]+,[0-9]+")

func word06914Trim(s string) string {
	return word06914Decimal.ReplaceAllStringFunc(s, func(v string) string { return strings.TrimRight(strings.TrimRight(v, "0"), ",") })
}
func word06914UnitPair(v float64, unit string) string {
	switch unit {
	case "кПа", "кН/м", "кН":
		return word06914Trim(tempUnitPair(v, unit))
	default:
		return word68Number(v, 3) + " " + unit
	}
}
func word06914Steps(s TempSelection) string {
	if tempSteps(s) == "" {
		return ""
	}
	a := []string{}
	for i := 1; i < len(s.Wheels); i++ {
		a = append(a, word68Number(s.Wheels[i].XMM-s.Wheels[i-1].XMM, 1))
	}
	return strings.Join(a, "; ")
}
func word06914Forces(s TempSelection) string {
	if len(s.Wheels) == 0 {
		return "Не задано"
	}
	a, b := []string{}, []string{}
	for _, w := range s.Wheels {
		a = append(a, word68Number(w.PKN, 3))
		b = append(b, word68Number(w.PKN*kgfPerKN/1000, 3))
	}
	return strings.Join(a, "; ") + " кН (" + strings.Join(b, "; ") + " тс)"
}
func word06914Transport(s TempSelection) (details, norm, gamma, calc string) {
	details, norm, gamma, calc = tempTransportFields(s)
	if transportKind(s) == "AK" {
		a := []string{}
		for _, r := range transportDetail(s).Rows {
			switch r[0] {
			case "Коэффициент надёжности тележки":
				a = append(a, "Тележка: "+word06914Trim(r[1]))
			case "Коэффициент надёжности распределённой части":
				a = append(a, "Распределённая часть: "+word06914Trim(r[1]))
			}
		}
		gamma = strings.Join(a, "; ")
	}
	return word06914Trim(details), word06914Trim(norm), word06914Trim(gamma), word06914Trim(calc)
}
func word06914Title(r TempReport, regular, transport, cranes int) string {
	a := []string{}
	add := func(ok bool, s string) {
		if ok {
			a = append(a, s)
		}
	}
	add(len(r.SiteLines) > 0, "ХАРАКТЕРИСТИКИ МЕСТНОСТИ")
	add(len(r.WeightRows)+len(r.WeightBlocks) > 0, "РАСЧЁТ СОБСТВЕННОГО ВЕСА")
	add(r.Snow != nil || len(r.Snows) > 0, "РАСЧЁТ СНЕГОВЫХ НАГРУЗОК")
	add(r.Ice != nil || len(r.Ices) > 0, "РАСЧЁТ ГОЛОЛЁДНЫХ НАГРУЗОК")
	add(len(r.Winds) > 0, "РАСЧЁТ ВЕТРОВЫХ НАГРУЗОК")
	add(regular > 0, "ВРЕМЕННЫЕ НАГРУЗКИ")
	add(transport > 0, "ТРАНСПОРТНЫЕ НАГРУЗКИ")
	add(cranes+len(r.CraneGroups) > 0, "МОСТОВЫЕ КРАНЫ. КОЛЁСНЫЕ НАГРУЗКИ")
	if len(a) == 1 {
		return a[0]
	}
	return "ОБЩАЯ ВЕДОМОСТЬ НАГРУЗОК"
}

// Full derivation reflects only the formulas actually used by IceCompute.
// Numerical substitutions are made for the first actual row of the table.
func ice06914Method(s IceLoadCalc) string {
	var b strings.Builder
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(snow68MainMath(t)) }
	e := func(t string) { b.WriteString(word68Math(t)) }
	n := func(x float64) string { return word68Number(x, 6) }
	out := func(x float64) string { return word68Number(x, 3) }
	pt := s.Points[0]
	b.WriteString(snowWordHeading("Методика расчёта"))
	p("h — высота над землёй, м; b — нормативная толщина стенки гололёда, мм; k — коэффициент изменения толщины по высоте; bэф — эффективная толщина, мм. ρ — плотность льда в г/см³ (значение в кг/м³ делится на 1000); g = 9,81 м/с².")
	if s.HeightStart <= 100 && s.HeightEnd >= 5 {
		p("Коэффициент k на высотах 5–100 м определяем по таблице 12.3 СП 20.13330.2016; между табличными отметками — линейная интерполяция.")
		f("@s{k}{h}=@s{k}{1}+@f{@s{k}{2}−@s{k}{1}}{@s{h}{2}−@s{h}{1}}·@d{h−@s{h}{1}}")
		p("h₁, h₂ — смежные табличные отметки; k₁, k₂ — соответствующие коэффициенты. Табличные пары h, м / k: 5 / 0,8; 10 / 1; 20 / 1,2; 30 / 1,4; 50 / 1,6; 70 / 1,8; 100 / 2.")
	}
	if s.HeightStart < 200 && s.HeightEnd > 100 {
		p("Для 100<h<200 м по п. 12.2 СП 20.13330.2016 b — исходная толщина, b₂ — значение на отметке 200 м.")
		f("k=min@d{@p{e}{0,007h};@f{@s{b}{2}}{b}}")
	}
	if s.HeightEnd >= 200 {
		p("Для высот 200–400 м b=b₁ — толщина на нижней табличной отметке h₁; b₂ — на следующей отметке. На 400 м принимаем непосредственно табличную толщину и k=1.")
		f("k=1+0,01·@d{@f{@s{b}{2}}{@s{b}{1}}−1}·@d{h−@s{h}{1}}")
		if s.IsRound() && (s.Horizontal || s.Shape == "round_wire") {
			p("Для горизонтального подвешенного круглого элемента при h≥200 м исходную толщину b уменьшаем на 10% по указанию после таблицы 12.4.")
			f("b=0,9·@s{b}{1}")
		}
	}
	if s.IsRound() {
		p("Для круглого элемента по формуле (12.1) СП 20.13330.2016: d — диаметр до обледенения, мм; μ₁ — коэффициент по таблице 12.4 (линейная интерполяция). Табличные пары d, мм / μ₁: 5 / 1,1; 10 / 1; 20 / 0,9; 30 / 0,8; 50 / 0,7; 70 / 0,6.")
		f("@s{b}{эф}=b·k·@s{μ}{1}")
		f("@s{i}{н}=π·@s{b}{эф}·@d{d+@s{b}{эф}}·ρ·g·@p{10}{−3}")
	} else {
		p("Для поверхностной нагрузки по формуле (12.2) СП 20.13330.2016: μ₂ — коэффициент отношения покрытой льдом площади к полной площади поверхности.")
		f("@s{b}{эф}=b·k")
		f("@s{i}{н}=@s{b}{эф}·@s{μ}{2}·ρ·g")
	}
	p("iн — нормативная вертикальная интенсивность, " + s.NormUnit() + "; iр — расчётная. Коэффициент надёжности γf=1,8 по п. 12.5.")
	f("@s{i}{р}=@s{γ}{f}·@s{i}{н}")
	p("Пример численной подстановки для первой строки таблицы при h=" + out(pt.HeightM) + " м. Промежуточные коэффициенты в подстановке показываем с дополнительной точностью, итоговые нагрузки — до трёх знаков.")
	p("Основание выбора коэффициентов: " + pt.Basis + ".")
	// Display the actual interpolation endpoints rather than introducing
	// a second numerical method into the report.
	interpolation := func(symbol string, x float64, knots []float64, value func(float64) float64) {
		if x < knots[0] {
			e(symbol + "=" + n(value(knots[0])))
			return
		}
		for j, h := range knots {
			if x == h {
				e(symbol + "=" + n(value(h)))
				return
			}
			if x < h && j > 0 {
				lo := knots[j-1]
				u, v := value(lo), value(h)
				e(fmt.Sprintf("%s=%s+@f{%s−%s}{%s−%s}·@d{%s−%s}=%s", symbol, n(u), n(v), n(u), n(h), n(lo), n(x), n(lo), n(value(x))))
				return
			}
		}
	}
	h := pt.HeightM
	if h <= 100 {
		interpolation("k", h, []float64{5, 10, 20, 30, 50, 70, 100}, iceHeightK)
	} else {
		high, _ := s.highTable()
		if h < 200 {
			e(fmt.Sprintf("k=min@d{@p{e}{0,007·%s};@f{%s}{%s}}=%s", n(h), n(high[0]), n(s.BaseMM), n(pt.K)))
		} else if h < 400 {
			j := 0
			if h >= 300 {
				j = 1
			}
			e(fmt.Sprintf("k=1+0,01·@d{@f{%s}{%s}−1}·@d{%s−%d}=%s", n(high[j+1]), n(high[j]), n(h), 200+100*j, n(pt.K)))
		} else {
			e("k=1")
		}
	}
	e("b=" + n(pt.BaseMM) + " мм; k=" + n(pt.K) + "; ρ=" + n(s.density()) + " г/см³")
	if s.IsRound() {
		interpolation("@s{μ}{1}", s.DiameterMM, []float64{5, 10, 20, 30, 50, 70}, iceMu1)
		e(fmt.Sprintf("@s{b}{эф}=%s·%s·%s=%s мм", n(pt.BaseMM), n(pt.K), n(pt.Mu1), n(pt.EffectiveMM)))
		e(fmt.Sprintf("@s{i}{н}=π·%s·@d{%s+%s}·%s·9,81·@p{10}{−3}=%s Н/м", n(pt.EffectiveMM), n(s.DiameterMM), n(pt.EffectiveMM), n(s.density()), out(pt.Norm)))
	} else {
		e(fmt.Sprintf("@s{b}{эф}=%s·%s=%s мм", n(pt.BaseMM), n(pt.K), n(pt.EffectiveMM)))
		e(fmt.Sprintf("@s{i}{н}=%s·%s·%s·9,81=%s Па", n(pt.EffectiveMM), n(pt.Mu2), n(s.density()), out(pt.Norm)))
	}
	e("@s{i}{р}=1,8·" + n(pt.Norm) + "=" + out(pt.Design) + " " + s.NormUnit())
	if s.Wind.Enabled {
		b.WriteString(snowWordHeading("Ветровая нагрузка"))
		p("w₀ — районное давление, кПа; kвет — коэффициент по таблице 11.2 (линейная интерполяция для выбранного типа местности; ниже 5 м используется значение на 5 м); c и cл — аэродинамические коэффициенты элемента без льда и с гололёдом.")
		f("@s{w}{м}=1000·@s{w}{0}·@s{k}{вет}·c")
		f("@s{w}{м,л}=1000·@s{w}{0}·@s{k}{вет}·@s{c}{л}")
		p("Средние давления в Па. Введём qм,А и qм,Б — средние интенсивности ветра без льда и с гололёдом, соответственно, в " + s.NormUnit() + ".")
		if s.IsRound() {
			f("@s{d}{л}=d+2·@s{b}{эф}")
			f("@s{q}{м,А}=@f{@s{w}{м}·d}{1000}")
			f("@s{q}{м,Б}=@f{@s{w}{м,л}·@s{d}{л}}{1000}")
		} else {
			f("@s{q}{м,А}=@s{w}{м}; @s{q}{м,Б}=@s{w}{м,л}")
		}
		factor := 1.0
		if s.Wind.PulseVerified {
			factor += s.Wind.PulseRatio
			p("Подтверждённое отношение пульсационной к средней составляющей r=wp/wm учитываем множителем a=1+r (п. 11.1.8).")
			f("a=1+r")
		} else {
			p("В расчёте только средней составляющей множитель a=1; это не утверждение об отсутствии пульсаций.")
		}
		psi := .6
		if s.IsFlexible() {
			psi = .25
		}
		p("При ведущем ветре (случай А) гололёд не учитываем; при ведущем гололёде (случай Б) ψ=" + out(psi) + ". Коэффициент надёжности ветра 1,4. Пункт 12.3 и 11.4 СП 20.13330.2016.")
		f("@s{w}{н}=a·@s{q}{м,Б}")
		f("@s{w}{р,Б}=1,4·ψ·@s{w}{н}")
		f("@s{w}{р,А}=1,4·a·@s{q}{м,А}")
		w0, _ := windForZone(s.Wind.Zone)
		ci := s.Wind.DragIced
		if ci <= 0 {
			ci = s.Wind.Drag
		}
		pa := 1000 * w0 * pt.WindK * s.Wind.Drag
		pb := 1000 * w0 * pt.WindK * ci
		p("Подстановка для той же отметки h=" + out(pt.HeightM) + " м.")
		interpolation("@s{k}{вет}", h, []float64{5, 10, 20, 40, 60, 80, 100, 150, 200, 250, 300}, func(x float64) float64 { v, _ := iceWindK(x, s.Wind.Terrain); return v })

		e(fmt.Sprintf("@s{w}{м}=1000·%s·%s·%s=%s Па", n(w0), n(pt.WindK), n(s.Wind.Drag), n(pa)))
		e(fmt.Sprintf("@s{w}{м,л}=1000·%s·%s·%s=%s Па", n(w0), n(pt.WindK), n(ci), n(pb)))
		qa := pa
		if s.IsRound() {
			qa = pa * s.DiameterMM / 1000
			e(fmt.Sprintf("@s{d}{л}=%s+2·%s=%s мм", n(s.DiameterMM), n(pt.EffectiveMM), n(pt.IcedDMM)))
			e(fmt.Sprintf("@s{q}{м,А}=@f{%s·%s}{1000}=%s Н/м", n(pa), n(s.DiameterMM), n(qa)))
			e(fmt.Sprintf("@s{q}{м,Б}=@f{%s·%s}{1000}=%s Н/м", n(pb), n(pt.IcedDMM), n(pt.WindMean)))
		}
		e(fmt.Sprintf("@s{w}{н}=%s·%s=%s %s", n(factor), n(pt.WindMean), out(pt.WindNorm), s.NormUnit()))
		e(fmt.Sprintf("@s{w}{р,Б}=1,4·%s·%s=%s %s", n(psi), n(pt.WindNorm), out(pt.WindDesign), s.NormUnit()))
		e(fmt.Sprintf("@s{w}{р,А}=1,4·%s·%s=%s %s", n(factor), n(qa), out(pt.WindLeading), s.NormUnit()))
	}
	return b.String()
}
