package main

import (
	"fmt"
	"math"
	"strings"
)

// Full report: environmental coefficients with the actual geometric and
// normative conditions of the existing calculation. No new load is created.
func snow691Common(s SnowCalc) string {
	var b strings.Builder
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	p("Расчёт выполняем по разделу 10 и приложению Б СП 20.13330.2016 на горизонтальную проекцию покрытия. ")
	p(fmt.Sprintf("Принимаем нормативный вес снегового покрова на земле Sg=%s кПа согласно исходным данным.", word68Number(s.Ground, 3)))
	if s.ClimateOrigin == "sp131" && s.ClimateReferencePlace != "" {
		p("Климатические параметры по СП 131.13330.2025: " + s.ClimateReferencePlace + ".")
	}
	if m, ok := snowStandardPair(s); ok {
		p("Два одинаковых соприкасающихся пролёта рассматриваем совместно. Для определения коэффициента сноса используем габариты всего покрытия.")
		m.CE, m.CT = s.CE, s.CT
		p("Коэффициенты сноса и теплового режима одинаковы для обоих пролётов.")
		b.WriteString(snow68B1Common(m))
	} else {
		b.WriteString(snow68B1Common(s))
	}
	if s.RightRoof != nil && s.RightRoof.Shape != "none" {
		b.WriteString(snow693PairCoefficientText(s, snowReportViews(s)))
	}
	seenBoundary := map[string]bool{}
	for _, c := range s.Cases {
		if len(c.Boundary) == 0 {
			continue
		}
		z := snowCaseCalc(s, c)
		if word68Close(z.CE, s.CE) && word68Close(z.CT, s.CT) {
			continue
		}
		key := fmt.Sprintf("%v:%g:%g", c.Boundary, z.CE, z.CT)
		if seenBoundary[key] {
			continue
		}
		seenBoundary[key] = true
		p(fmt.Sprintf("Для дополнительного загружения%s принимаем ce=%s и ct=%s по пп. 10.6–10.10 СП.", snow694Suffix(c.Boundary), word68Number(z.CE, 3), word68Number(z.CT, 3)))
	}
	seenCE := map[string]bool{}
	commonOne := false
	if (s.Shape == "cone" || s.Shape == "dome") && len(s.Cases) > 0 {
		commonOne = true
		for _, c := range s.Cases {
			if c.CaseCE == nil || *c.CaseCE != 1 {
				commonOne = false
				break
			}
		}
	}
	oneCE := word68Math("@s{c}{e}=1")
	for _, c := range s.Cases {
		t := snow691RoundCE(s, c)
		if commonOne {
			t = strings.ReplaceAll(t, oneCE, "")
		}
		if t != "" && !seenCE[t] {
			b.WriteString(t)
			seenCE[t] = true
		}
	}
	if commonOne {
		p("Для всех приведённых загружений принимаем единый коэффициент сноса.")
		b.WriteString(oneCE)
	}
	for _, c := range s.Cases {
		if strings.Contains(c.Source, "Б.8") || strings.Contains(c.Source, "Б.3") {
			p(fmt.Sprintf("В формулах приложения Б по примечанию 2 к п. 10.4 принимаем S₀=Sg=%s кПа.", word68Number(s.Ground, 3)))
			break
		}
	}
	return b.String()
}

func snow691RoundCE(s SnowCalc, c SnowCase) string {
	if c.CaseCE == nil {
		return ""
	}
	if s.Shape != "cone" && s.Shape != "dome" {
		return ""
	}
	var b strings.Builder
	n := func(v float64) string { return word68Number(v, 3) }
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(word68Math(t)) }
	full := len(c.Polar) == 0 && c.Sector == nil
	if _, _, ok := snowPartialSectorBounds(c); ok {
		full = false
	}
	if full && s.Shape == "dome" {
		p("Пункт 10.8 СП предусматривает снижение при равномерно распределённой нагрузке. Для полного симметричного варианта 1 купола в принятой инженерной трактовке применяем этот коэффициент и при радиальном изменении μ по таблице Б.2. Признак шероховатости или надстроек определяет дополнительный вариант 3 по Б.11, но сам по себе не означает защиту здания от прямого ветра по п. 10.6.")
	}
	want := 1.
	if full {
		want = snowRoundFullCE(s)
	}
	if !word68Close(want, *c.CaseCE) {
		p("Коэффициент сноса сохранённого загружения отличается от действующей методики; для обоснования требуется повторный расчёт.")
		f("@s{c}{e}=" + n(*c.CaseCE))
		return b.String()
	}
	switch {
	case !full:
		p("Для неосесимметричного или частичного загружения снижение по п. 10.8 не применяем.")
	case !s.Exposed:
		p("Покрытие защищено от ветра; снижение по п. 10.6 не применяем.")
	case snowTerrainC(s):
		p("Местность типа С; снижение от сноса не применяем.")
	case !s.JanuarySet:
		p("Температура января не задана; условия снижения не подтверждены.")
	case s.JanuaryTemp > -5:
		p("Температура января выше −5 °C; снижение по п. 10.9 не применяем.")
	case s.Span <= 60:
		p("Для полного симметричного загружения при диаметре до 60 м принимаем коэффициент сноса 0,85 по п. 10.8.")
	case s.Span >= 100:
		p("По п. 10.8 при диаметре не менее 100 м снижение от сноса не применяем.")
	default:
		p("Для полного симметричного загружения определяем коэффициент сноса по п. 10.8 линейной интерполяцией между 0,85 при d=60 м и 1 при d=100 м.")
		b.WriteString(snow68MainMath("@s{c}{e}=0,85+0,00375·@d{d−60}"))
		f(fmt.Sprintf("@s{c}{e}=0,85+0,00375·@d{%s−60}=%s", n(s.Span), n(*c.CaseCE)))
		return b.String()
	}
	f("@s{c}{e}=" + n(*c.CaseCE))
	return b.String()
}

// Explain the geometry of the actual roof, including common arrangements of
// two roofs. Do not describe a pair as a single gable of fictitious span.
func snow691ShapeCommon(s SnowCalc) string {
	if m, ok := snowStandardPair(s); ok {
		return snow68ShapeMethod(m)
	}
	if s.RightRoof != nil && s.RightRoof.Shape != "none" && (snowGeneralPairApplied(s) || snowB7Applied(s)) {
		l, r := snowPairParts(s)
		var b strings.Builder
		n := func(v float64) string { return word68Number(v, 3) }
		p := func(t string) { b.WriteString(snowWordParagraph(t)) }
		f := func(t string) { b.WriteString(word68Math(t)) }
		p("Определяем общую ширину покрытия по фактическим пролётам.")
		f(fmt.Sprintf("L=@s{L}{1}+@s{L}{2}=%s+%s=%s м", n(l.Span), n(r.Span), n(l.Span+r.Span)))
		if snowGeneralPairApplied(s) {
			if l.Shape == "vault" {
				p("При выборе загружений по Б.6 для неодинаковых сводов определяющим является большее отношение подъёма к пролёту. Границы эпюр принимаем по фактической геометрии каждого свода.")
				f(fmt.Sprintf("max@d{@f{@s{f}{1}}{@s{L}{1}};@f{@s{f}{2}}{@s{L}{2}}}=max@d{@f{%s}{%s};@f{%s}{%s}}=%s", n(l.Rise), n(l.Span), n(r.Rise), n(r.Span), n(math.Max(l.Rise/l.Span, r.Rise/r.Span))))
			} else {
				p("При выборе загружений по Б.5 для неодинаковых двускатных пролётов определяющим является больший уклон. Границы эпюр принимаем по фактической геометрии каждого пролёта.")
				f(fmt.Sprintf("@s{α}{max}=max@d{%s°;%s°}=%s°", snow695Angle(l.resolvedAngle()), snow695Angle(r.resolvedAngle()), word68Number(math.Max(l.resolvedAngle(), r.resolvedAngle()), 1)))
			}
		} else {
			p("По Б.7 рассматриваем совместные загружения смежных пролётов: по Б.3 для покрытия с фонарём и по Б.5 или Б.6 для покрытия без фонаря.")
			for i, x := range []SnowRoofPart{l, r} {
				if x.Shape == "skylight" {
					b.WriteString(snowWordHeading([]string{"Левый пролёт — коэффициенты фонаря", "Правый пролёт — коэффициенты фонаря"}[i]))
					b.WriteString(snow68ShapeMethod(snowPartCalc(s, x)))
				} else if x.Shape == "vault" {
					f(fmt.Sprintf("@f{f}{L}=@f{%s}{%s}=%s", n(x.Rise), n(x.Span), n(x.Rise/x.Span)))
				} else {
					f("α=" + snow695Angle(x.resolvedAngle()) + "°")
				}
			}
		}
		return b.String()
	}
	return ""
}

func snow691FormMethod(s SnowCalc, c SnowCase, zone string) (string, bool) {
	if q, ok := snow691StepDerivation(s, c); ok {
		return q, true
	}
	if q, ok := snow691LanternDrift(s, c); ok {
		return q, true
	}
	local := snowCaseCalc(s, c)
	if m, ok := snowStandardPair(s); ok && c.LocalRoof == nil {
		local = m
	}
	if snowGeneralPairApplied(s) && c.LocalRoof == nil {
		local.Shape = "multi_" + s.Shape
	}
	src := c.Source
	var b strings.Builder
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(word68Math(t)) }
	n := func(x float64) string { return word68Number(x, 3) }
	title := strings.ToLower(c.Title + " " + c.LanternGroup)
	partial := strings.Contains(title, "частичн") || strings.Contains(src, "10.4") || strings.Contains(src, "дополнительная проверка")
	if snowB7Applied(s) && c.LocalRoof == nil {
		p("Расчёт двухпролётного покрытия выполняем по схеме Б.7 СП 20.13330.2016.")
		l, r := snowPairParts(s)
		if strings.Contains(title, "частичн") {
			p("На выбранных участках сохраняем ординаты исходной схемы, за их пределами μ=0.")
		}
		for i, x := range []SnowRoofPart{l, r} {
			side := []string{"Левый пролёт", "Правый пролёт"}[i]
			if x.Shape == "skylight" {
				factors := snowLanternFactors(snowPartCalc(s, x))
				z := c.LanternZone
				if strings.Contains(zone, "A и B") {
					z = "B"
				}
				_, lanternTitle, hasLanternTitle := strings.Cut(c.LanternGroup, " / ")
				second := (hasLanternTitle && strings.Contains(strings.ToLower(lanternTitle), "вариант 2")) || strings.HasPrefix(c.Title, "2") || strings.HasPrefix(c.Title, "5") || strings.HasPrefix(c.Title, "6") || strings.HasPrefix(c.Title, "7") || strings.HasPrefix(c.Title, "8") || strings.HasPrefix(c.Title, "9")
				if strings.Contains(c.Source, "Н-01.2") || strings.Contains(strings.ToLower(c.LanternGroup), "реализация б") {
					factors.mu3 = 1
				}
				switch {
				case z == "B":
					p(side + " с фонарём: в зоне B снеговая нагрузка равномерная, μ=1 по схеме Б.3.")
				case !second && z == "A":
					p(side + " с фонарём, зона A: μ=1 по рисунку Б.5, вариант 1.")
				case !second && z == "C":
					p(side + " с фонарём, зона C: на фонаре μ₁=" + word68Number(factors.mu1, 3) + ", по бокам μ₂=" + word68Number(factors.mu2, 3) + " (рисунок Б.5, вариант 1).")
				case second && z == "A":
					p("Для " + []string{"левого пролёта", "правого пролёта"}[i] + " в зоне A принимаем повышенную снеговую нагрузку на участке расположения фонаря и прилегающих участках покрытия общей шириной a+2b₁. Согласно варианту 2 схемы Б.3 (рисунок Б.5), на этом участке μ₃=" + word68Number(factors.mu3, 3) + ", на остальной части μ=1.")
				case second && z == "C":
					p(side + " с фонарём, зона C: у боковых стенок μ₃=" + word68Number(factors.mu3, 3) + ", на фонаре μ=0, на остальной части μ=1 (рисунок Б.5, вариант 2).")
				default:
					p(side + ": коэффициенты по Б.3, согласно эпюре соответствующей зоны.")
				}
			} else if x.Shape == "gable" && strings.Contains(c.Source, "вариант 2 Б.5, рисунок Б.9") {
				p(side + " без фонаря: при уклоне не менее 30° применяем вариант 2 рисунка Б.9 по схемам Б.5 и Б.7. Коэффициент формы изменяется линейно от 2 у края пролёта до 0 у конька и снова до 2 у второго края.")
				f("μ=2; μ=0; μ=2")
			} else if strings.Contains(c.Source, "вариант 2 Б.5/Б.6") {
				if x.Shape == "vault" {
					p(side + " без фонаря: по Б.6, рисунок Б.9, линейное распределение 2–0–2.")
				} else {
					p(side + " без фонаря: по Б.5 на двух скатах μ=0,6 и μ=1,4 с ориентацией по общей эпюре.")
				}
			} else {
				scheme, fig := "Б.5", "Б.8"
				if x.Shape == "vault" {
					scheme, fig = "Б.6", "Б.9"
				}
				p(side + " без фонаря: принимаем вариант 1 схемы " + scheme + " (рисунок " + fig + "), μ=1.")
			}
		}
		return b.String(), true
	}
	switch local.Shape {
	case "vault", "dome", "multi_gable", "multi_vault", "shed", "skylight":
	default:
		return "", false
	}
	// A mixed pair not supported by a common schema must retain the existing
	// explicit incompleteness warning, not invent normative coefficient origins.
	if s.RightRoof != nil && s.RightRoof.Shape != "none" && c.LocalRoof == nil && !snowStandardPairApplied(s) && !snowGeneralPairApplied(s) && !snowB7Applied(s) {
		return "", false
	}
	p("Расчёт по: " + snowNormReference(src) + ".")
	switch local.Shape {
	case "shed":
		if strings.Contains(src, "вариант 2") {
			p("По рисунку Б.7, вариант 2, на последовательных половинах каждого шедового пролёта принимаем одновременно коэффициенты 1,4 и 0,6.")
			f("μ=1,4; μ=0,6")
		} else {
			p("По рисунку Б.7, вариант 1, принимаем равномерную нагрузку.")
			f("μ=1")
		}
	case "multi_gable", "multi_vault":
		if strings.Contains(src, "Б.9") {
			clause := "Б.5"
			if local.Shape == "multi_vault" {
				clause = "Б.6"
			}
			p("Коэффициенты принимаем по " + clause + ", рисунок Б.9 СП 20.13330.2016.")
		} else if local.Shape == "multi_vault" {
			p("Коэффициенты принимаем по Б.6, рисунок Б.9 СП 20.13330.2016.")
		} else {
			p("Коэффициенты принимаем по Б.5, рисунок Б.8 СП 20.13330.2016.")
		}
		if strings.Contains(src, "Б.9") && strings.Contains(src, "вариант 2") {
			p("В исходном варианте 2 рисунка Б.9 коэффициент формы изменяется линейно от 2 у ендов до 0 в середине пролёта и снова до 2 у следующей ендовы.")
			f("μ=2; μ=0; μ=2")
		} else if strings.Contains(title, "0,9/1,1") || strings.Contains(title, "1,1/0,9") {
			p("При обоих габаритах покрытия более 100 м и уклоне менее 15° по Б.5 принимаем чередование коэффициентов 0,9 и 1,1 по смежным пролётам.")
			f("μ=0,9; μ=1,1")
		} else if strings.Contains(title, "неравномерн") || strings.Contains(c.Note, "0,6/1,4") || strings.Contains(c.Note, "Неравномерная (вариант") {
			p("По рисунку Б.8 принимаем участки с коэффициентами 0,6 и 1,4; границы определяются соответствующими половинами и четвертями фактических пролётов.")
			f("μ=0,6; μ=1,4")
		} else {
			p("Для исходного равномерного варианта принимаем единичный коэффициент формы.")
			f("μ=1")
		}
		if partial {
			p("При частичном загружении сохраняем исходное распределение на нагруженных скатах; остальные скаты свободны от снега.")
			f("μ=0")
		}
	case "skylight":
		v := snowLanternFactors(local)
		z := strings.TrimSuffix(strings.TrimPrefix(zone, "Зона "), ". ")
		if z == "" {
			z = c.LanternZone
		}
		if z == "" {
			if strings.Contains(c.Title, "A.") {
				z = "A"
			} else if strings.Contains(c.Title, "C.") {
				z = "C"
			}
		}
		second := strings.Contains(title, "вариант 2") || strings.HasPrefix(c.Title, "2") || strings.HasPrefix(c.Title, "5") || strings.HasPrefix(c.Title, "6") || strings.HasPrefix(c.Title, "7") || strings.HasPrefix(c.Title, "8") || strings.HasPrefix(c.Title, "9")
		alt := strings.Contains(src, "Н-01.2") || strings.Contains(title, "реализация б") || strings.Contains(title, "вариант б")
		if strings.HasPrefix(z, "B") || strings.Contains(z, "A и B") {
			p("В зоне B по рисунку Б.5 исходный коэффициент формы равен единице.")
			f("μ=1")
		} else if second {
			if alt {
				p("При коэффициенте μ₃ по формуле (Б.2) меньше единицы дополнительно рассматриваем отсутствие повышенного накопления, сохраняя незагруженное покрытие фонаря в зоне C.")
				f("@s{μ}{3}=1")
			} else {
				p("Для варианта 2 используем ранее определённый коэффициент накопления в полосах около фонаря.")
				f("@s{μ}{3}=" + n(v.mu3))
			}
			if strings.HasPrefix(z, "C") {
				p("В центральной части зоны C покрытие фонаря не загружено.")
				f("μ=0")
			}
			p("На остальных участках исходной эпюры коэффициент равен единице.")
		} else if strings.HasPrefix(z, "C") {
			p("В зоне C варианта 1 применяем коэффициент μ₁ на фонаре и μ₂ по обе стороны от него.")
			f("@s{μ}{1}=" + n(v.mu1) + "; @s{μ}{2}=" + n(v.mu2))
		} else {
			p("В зоне A варианта 1 принимаем равномерное загружение.")
			f("μ=1")
		}
		if partial {
			p("Нагружаем указанный участок шириной b; коэффициенты исходной эпюры сохраняем, на остальных участках принимаем нулевую нагрузку.")
		}
	case "vault":
		if strings.Contains(src, "вариант 2") {
			p("По Б.2 для несимметричной схемы на наиболее загруженной половине используем контрольные сечения при местных углах 0°, 30° и 60°, а также фактический край свода. На противоположной половине коэффициенты вдвое меньше. Между контрольными сечениями интерполируем линейно по горизонтальной координате.")
			f("@s{μ}{2}@d{α}=2sin@d{3α}")
			f("@s{μ}{2}@d{0°}=0; @s{μ}{2}@d{30°}=2; @s{μ}{2}@d{60°}=0")
		} else {
			p("Для симметричного загружения коэффициент формы определяется местным уклоном. Применяем формулу (Б.1) при угле менее 60°, иначе принимаем ноль.")
			f("@s{μ}{1}@d{α}=cos@d{1,5α}")
		}
		if partial {
			p("На загруженной половине сохраняем коэффициенты симметричной схемы, на другой половине принимаем нулевую нагрузку.")
		}
	case "dome":
		variant := 1
		if c.Sector != nil {
			variant = c.Sector.Variant
		} else if strings.Contains(src, "вариант 2") {
			variant = 2
		} else if strings.Contains(src, "вариант 3") {
			variant = 3
		}
		switch variant {
		case 1:
			p("Коэффициент μ₁ определён в разделе симметричного распределения. В центре купола μ₁=1.")
			if local.Rise > 0 && local.Span > 0 {
				R := local.Span*local.Span/(8*local.Rise) + local.Rise/2
				z := math.Min(local.Span/2, R)
				alpha := math.Asin(z/R) * 180 / math.Pi
				if local.Rise > local.Span/2 {
					z = R
					alpha = 90
				}
				f(fmt.Sprintf("α=arcsin@d{@f{%s}{%s}}=%s°", n(z), n(R), snow695Angle(alpha)))
				if alpha > 30 && alpha < 60 {
					f(fmt.Sprintf("@s{μ}{1}=@f{60−%s}{30}=%s", snow695Angle(alpha), n(snowRoofMu(alpha))))
				} else {
					f("@s{μ}{1}=" + n(snowRoofMu(alpha)))
				}
				p("Распределение коэффициента формы симметрично относительно центра покрытия.")
			}
		case 2:
			p("Применяем пространственный закон (Б.10), ранее определённые Cr1 и r1, затем линейную интерполяцию по местному углу. Эпюра представляет меридиональный разрез при β=90°.")
		case 3:
			p("Применяем ранее определённый закон по формуле (Б.11). Эпюра представляет меридиональный разрез при β=90°.")
		}
		if len(c.Polar) > 0 && (variant == 2 || variant == 3) && local.Rise > 0 && local.Span > 0 {
			var q SnowPolarPoint
			for _, a := range c.Polar {
				if a.Mu > q.Mu {
					q = a
				}
			}
			if q.Mu > 0 {
				R := local.Span*local.Span/(8*local.Rise) + local.Rise/2
				alpha := math.Asin(math.Min(1, q.Radius/R)) * 180 / math.Pi
				p("В точке итоговой полярной таблицы с максимальным коэффициентом формы подставляем координату z от центра плана, радиус сферы Rсф и полярный угол β.")
				f(fmt.Sprintf("α=arcsin@d{@f{%s}{%s}}=%s°; β=%s°", n(q.Radius), n(R), snow695Angle(alpha), snow695Angle(q.Beta)))
				if variant == 3 {
					f(fmt.Sprintf("@s{μ}{2}=3·@r{@f{2·%s}{%s}}·sin@d{3·%s°}·sin%s°=%s", n(local.Rise), n(local.Span), snow695Angle(alpha), snow695Angle(q.Beta), n(q.Mu)))
				} else {
					cr := 2.55 - math.Exp(.8-14*local.Rise/local.Span)
					r1 := R * .5
					switch {
					case q.Radius <= r1+1e-10:
						f(fmt.Sprintf("@s{μ}{2}=%s·@p{@d{@f{%s}{%s}}}{2}·sin%s°=%s", n(cr), n(q.Radius), n(r1), n(q.Beta), n(q.Mu)))
					case alpha <= 45:
						f(fmt.Sprintf("@s{μ}{2}=@d{%s+@f{1,5−%s}{15}·@d{%s−30}}·sin%s°=%s", n(cr), n(cr), snow695Angle(alpha), snow695Angle(q.Beta), n(q.Mu)))
					default:
						f(fmt.Sprintf("@s{μ}{2}=1,5·@f{60−%s}{15}·sin%s°=%s", snow695Angle(alpha), snow695Angle(q.Beta), n(q.Mu)))
					}
				}
			}
		}
		if c.Sector != nil {
			p(fmt.Sprintf("Сохраняем исходное распределение в секторе %s°–%s° включительно; за его пределами нагрузка равна нулю.", snow695Angle(c.Sector.Start), snow695Angle(c.Sector.End)))
		}
	}
	return b.String(), true
}

// Reconstruct the local wall analogy for wide lanterns from the same
// geometric inputs as the B.3/B.7 solver. Require matching epures.
func snow691LanternDrift(s SnowCalc, c SnowCase) (string, bool) {
	if !strings.Contains(c.Source, "Б.8") || !(strings.Contains(c.Source, "Б.3") || strings.Contains(c.Source, "Б.7")) {
		return "", false
	}
	if strings.Contains(c.Source, "Б.7б") && s.RightRoof != nil {
		l, r := snowPairParts(s)
		total := l.Span + r.Span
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
			w.StepWallAtRight = i == 1
			w.UpperRoof = SnowRoofPart{Shape: "flat"}
			w.LowerRoof = SnowRoofPart{Shape: "flat", Span: length, Width: p.Width, RoofHeight: p.RoofHeight}
			if other.Shape == "skylight" {
				w.LowerRoof.Transport = &SnowTransportGeometry{HasObstacle: true, ObstacleDistance: length, ObstacleHeight: other.LanternHeight}
			}
			v, e := snowB8Compute(w)
			if e != nil {
				continue
			}
			a := snowB8DriftProfile(length, 0, v)
			if len(a) == 0 {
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
				a = snowMirrorIntervals(a, length)
			}
			ep := []SnowInterval{}
			if start > 0 {
				ep = append(ep, snowMuInterval(0, start, 1))
			}
			ep = append(ep, snowShiftIntervals(a, start)...)
			if start+length < total {
				ep = append(ep, snowMuInterval(start+length, total, 1))
			}
			if snowNormSameProfile(ep, c.Intervals) {
				return snowWordParagraph("По Б.7б длина снегопереноса со стороны смежного пролёта превышает 48 м. Верхний фонарь рассматриваем как стенку: перенос с фонаря в этом варианте не учитываем.") + word68Math("l′="+word68Number(length, 3)+" м") + snow693B8TextAt(w, v, "Местные снегоотложения у стенки фонаря.", start) + snowWordParagraph("Вне участка местного переноса μ=1."), true
			}
		}
	} else {
		local := snowCaseCalc(s, c)
		type roof struct {
			calc      SnowCalc
			dx, other float64
			left      bool
		}
		rr := []roof{{local, 0, 0, false}}
		if c.LocalRoof == nil && s.RightRoof != nil && s.RightRoof.Shape != "none" {
			l, r := snowPairParts(s)
			rr = []roof{{snowPartCalc(s, l), 0, r.Span, true}, {snowPartCalc(s, r), l.Span, l.Span, false}}
		}
		for _, x := range rr {
			z := x.calc
			if z.Shape != "skylight" {
				continue
			}
			p := snowLanternFactors(z)
			if p.b <= 24 || math.Abs(z.Angle) >= 15 {
				continue
			}
			w := z
			w.Shape = "wall"
			w.RightRoof = nil
			w.Span = p.b
			w.Upper = 0
			w.Lower = p.b
			w.LowerShape = "flat"
			w.StepGap = 0
			w.StepWallAtRight = false
			w.UpperRoof = SnowRoofPart{Shape: "flat"}
			w.LowerRoof = SnowRoofPart{Shape: "flat", Span: p.b, Width: z.Width, RoofHeight: z.RoofHeight}
			v, e := snowB8Compute(w)
			if e != nil {
				continue
			}
			a := snowB8DriftProfile(p.b, 0, v)
			if len(a) == 0 {
				continue
			}
			left := append(snowMirrorIntervals(a, p.b), snowMuInterval(p.b, z.Span, 1))
			right := append([]SnowInterval{snowMuInterval(0, p.b+p.a, 1)}, snowShiftIntervals(a, p.b+p.a)...)
			for i, ep := range [][]SnowInterval{left, right} {
				if x.other > 0 {
					if x.left {
						ep = append(ep, snowMuInterval(z.Span, z.Span+x.other, 1))
					} else {
						ep = append([]SnowInterval{snowMuInterval(0, x.dx, 1)}, snowShiftIntervals(ep, x.dx)...)
					}
				}
				if snowNormSameProfile(ep, c.Intervals) {
					w.StepWallAtRight = i == 0
					offset := x.dx
					if i == 1 {
						offset += p.b + p.a
					}
					return snowWordParagraph("По примечанию 3 к Б.3 при ширине ската более 24 м и уклоне менее 15° рассматриваем дополнительный местный занос у стенки фонаря. Снег с фонаря в этом варианте не переносим.") + word68Math("b="+word68Number(p.b, 3)+" м") + snow693B8TextAt(w, v, "Местные снегоотложения у стенки фонаря.", offset) + snowWordParagraph("Вне участка местного переноса μ=1."), true
				}
			}
		}
	}
	return snowWordParagraph("Расчёт по: "+snowNormReference(c.Source)+".") + snowWordParagraph("Для воспроизводимого обоснования сохранённой местной эпюры требуется повторный расчёт: сопоставление с действующей геометрией не подтверждено."), true
}
