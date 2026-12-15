package main

import (
	"fmt"
	"math"
	"reflect"
	"strings"
)

func snow68B1(s SnowCalc, c SnowCase) bool {
	return !c.StepDrift && s.RoofAssembly == nil && (s.RightRoof == nil || s.RightRoof.Shape == "none") && (s.Shape == "flat" || s.Shape == "mono" || s.Shape == "gable") && strings.Contains(c.Source, "Б.1") && !strings.Contains(c.Source, "Б.11") && !strings.Contains(c.Source, "Б.13")
}

func snow68B1Method(s SnowCalc, c SnowCase, brief bool) string {
	var b strings.Builder
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(word68Math(t)) }
	n := func(v float64) string { return word68Number(v, 3) }
	source := c.Source
	note1 := strings.Contains(source, "примечание 1")
	note2 := strings.Contains(source, "примечание 2")
	partial := strings.Contains(source, "10.4")
	v2 := strings.Contains(source, "вариант 2")
	v3 := strings.Contains(source, "вариант 3")
	// Preserve old saved ordinates, never attribute a new derivation to them.
	candidates, e := snowCases(s)
	same := false
	if e == nil {
		for _, q := range candidates {
			if q.Source == c.Source && snowNormSameProfile(q.Intervals, c.Intervals) && reflect.DeepEqual(q.PlanRegions, c.PlanRegions) {
				same = true
				break
			}
		}
	}
	if !same {
		p("Приведены сохранённые значения. Для обоснования по действующей методике требуется повторный расчёт.")
		if !brief {
			p("Расчёт по: " + snowNormReference(c.Source) + ".")
		}
		if c.Note != "" {
			p(c.Note)
		}
		return b.String()
	}
	alpha, mu := math.Abs(s.Angle), snowRoofMu(s.Angle)
	if !brief {
		p("Расчёт по: " + snowNormReference(source) + ".")
	}
	if note1 || note2 {
		if note2 {
			p("Оба габаритных размера покрытия превышают 100 м. По примечанию 2 к Б.1 дополнительно к равномерной схеме проверяем неравномерное загружение независимо от уклона.")
		} else {
			p("По примечанию 1 к Б.1 дополнительную неравномерную схему учитываем для конструкций, чувствительных к местной неравномерности распределения снега, например при проверке неразрезных несущих элементов.")
		}
		if !brief {
			p("Принимаем коэффициенты формы 0,9 и 1,1 непосредственно по примечанию 1 к Б.1, без умножения на табличный коэффициент.")
		}
		if s.Shape != "gable" {
			p("По СП для односкатных и плоских покрытий коэффициенты относятся к смежным пролётам по длине здания. Расположение участков задано фактическими продольными шагами; x — поперёк, y — вдоль здания.")
		}
	} else if v2 {
		if !brief {
			if s.Span > 100 && s.Width > 100 {
				p("Оба габаритных размера покрытия превышают 100 м. По примечанию 2 к Б.1 рассматриваем неравномерное загружение независимо от уклона.")
			} else {
				angleKind := "Фактический угол"
				if len(c.Boundary) > 0 {
					angleKind = "Граничный угол, использованный для данного загружения"
				}
				p(angleKind + " α=" + snow695Angle(alpha) + "° находится в диапазоне от 15° до 40°, поэтому учитываем неравномерную схему по Б.1, перечисление б).")
			}
			p("Принимаем множители 0,75 и 1,25 для базового коэффициента формы на противоположных скатах.")
		}
	} else if v3 {
		p("Схему накопления у конька по Б.1 учитываем при уклоне от 10° до 30° и наличии ходовых мостиков или светоаэрационных устройств по коньку.")
		if !brief {
			p("По рисунку Б.1 принимаем коэффициенты формы 0,6 и 1,4 на соответствующих участках; границы участков показаны на эпюре.")
		}
	} else if partial {
		if !brief {
			p("Угол наклона скатов превышает 20°. По п. 10.4 рассматриваем загружение одного ската при отсутствии снега на другом. На загруженном скате сохраняем коэффициент формы по таблице Б.1.")
		}
	} else if !brief {
		p("По рисунку Б.1, вариант 1, принимаем постоянный коэффициент формы на всей площади покрытия.")
	}
	if brief {
		return b.String()
	}
	useBase := !v3 && !(note1 || note2)
	if useBase {
		p("Определяем базовый коэффициент формы μ₀ по таблице Б.1 для абсолютного значения уклона покрытия α.")
		switch {
		case alpha <= 30:
			f("α=" + snow695Angle(alpha) + "°≤30°; @s{μ}{0}=1")
		case alpha >= 60:
			f("α=" + snow695Angle(alpha) + "°≥60°; @s{μ}{0}=0")
		default:
			p("Интерполируем между значениями 1 при 30° и 0 при 60°.")
			b.WriteString(snow68MainMath("@s{μ}{0}=@f{60°−α}{30°}"))
			f(fmt.Sprintf("@s{μ}{0}=@f{60−%s}{30}=%s", snow695Angle(alpha), n(mu)))
		}
	}
	if v2 {
		mult := []float64{.75, 1.25}
		b.WriteString(snow68MainMath(fmt.Sprintf("@s{μ}{1}=%s·@s{μ}{0}; @s{μ}{2}=%s·@s{μ}{0}", n(mult[0]), n(mult[1]))))
		f(fmt.Sprintf("@s{μ}{1}=%s·%s=%s; @s{μ}{2}=%s·%s=%s", n(mult[0]), n(mu), n(mult[0]*mu), n(mult[1]), n(mu), n(mult[1]*mu)))
	}
	return b.String()
}

// Show the actual branch used for B.1 environmental coefficients.
// Calculations here are report-only; never overwrite saved coefficients.
func snow68B1Common(s SnowCalc) string {
	var b strings.Builder
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(word68Math(t)) }
	eq := func(a, v string) { b.WriteString(snow68MainMath(a)); f(v) }
	n := func(v float64) string { return word68Number(v, 3) }
	paired := s.RightRoof != nil && s.RightRoof.Shape != "none"
	p("Определяем коэффициенты сноса снега и теплового режима по пп. 10.5–10.10 СП 20.13330.2016.")
	current := SnowEnvironment(s)
	if !word68Close(current.CE, s.CE) || !word68Close(current.CT, s.CT) {
		p("Коэффициенты сохранённого расчёта отличаются от значений действующей методики; для обоснования требуется повторный расчёт.")
		f("@s{c}{e}=" + n(s.CE) + "; @s{c}{t}=" + n(s.CT))
	} else {
		reason := ""
		switch {
		case paired:
			reason = "Для обоих пролётов снижение снеговой нагрузки от сноса не учитываем."
		case !s.Exposed:
			reason = "Покрытие защищено от прямого воздействия ветра (п. 10.6)."
		case snowTerrainC(s):
			reason = "Для местности типа С снижение не применяется (п. 10.6)."
		case !s.JanuarySet:
			reason = "Температура января не задана; условия снижения не подтверждены."
		case s.JanuaryTemp > -5:
			reason = "Температура января выше −5 °C; снижение не применяется по п. 10.9."
		case s.Shape == "cone" || s.Shape == "dome" || s.Shape == "sphere_cone":
			reason = "Для кругового покрытия коэффициент сноса по п. 10.8 определяем отдельно для каждого загружения."
		case s.Shape == "wall" || s.Shape == "step" || s.Shape == "skylight":
			reason = "Для местных схем у перепада и покрытия с фонарём снижение по п. 10.7 в данном расчёте не применяется."
		case s.Shape == "shed" || s.Shape == "hanging":
			reason = "Для принятой формы покрытия условия уменьшения по п. 10.7 не применяются."
		case !s.WinterWindSet:
			reason = "Средняя скорость ветра холодного периода не задана; условия снижения не подтверждены."
		case s.WinterWind <= 3:
			reason = "Средняя скорость ветра не превышает 3 м/с; таблица 10.2 не предусматривает снижение для этих условий."
		case s.RoofHeight <= 0:
			reason = "Для определения коэффициента по высоте отсутствует положительное значение H."
		case s.RoofHeight > 300:
			reason = snowHighRoofWarning(s)
		case (s.Shape == "mono" || s.Shape == "gable" || s.Shape == "multi_gable") && math.Abs(s.Angle) > 10:
			reason = "Уклон покрытия превышает 10°, поэтому условие применения п. 10.7 для пологого покрытия не выполнено."
		case (s.Shape == "vault" || s.Shape == "multi_vault") && snowAbove(s.Rise/s.Span, .05):
			reason = "Отношение подъёма к пролёту превышает 0,05; условие уменьшения для пологого сводчатого покрытия по п. 10.7 не выполнено."
		case s.Span <= 0 || s.Width <= 0:
			reason = "Не заданы необходимые габариты покрытия для п. 10.7."
		}
		if reason != "" {
			p(reason)
			if s.Shape != "cone" && s.Shape != "dome" {
				p("Принимаем ce=" + n(s.CE) + ".")
			}
		} else {
			length := s.Span
			if s.Shape == "multi_gable" || s.Shape == "multi_vault" {
				length *= float64(s.Count)
			}
			small, large := math.Min(length, s.Width), math.Max(length, s.Width)
			lc := math.Min(100, 2*small-small*small/large)
			p(fmt.Sprintf("Покрытие открыто для ветра, тип местности %s; температура января %s °C, средняя скорость ветра %s м/с. Определяем характерный размер покрытия по п. 10.7, где b и lmax — меньший и больший габариты в плане.", s.Terrain, word68Number(s.JanuaryTemp, 1), n(s.WinterWind)))
			eq("@s{l}{c}=min@d{100;2b−@f{@p{b}{2}}{@s{l}{max}}}", fmt.Sprintf("@s{l}{c}=min@d{100;2·%s−@f{@p{%s}{2}}{%s}}=%s м", n(small), n(small), n(large), n(lc)))
			heights := []float64{5, 10, 20, 40, 60, 80, 100, 150, 200, 250, 300}
			vals := []float64{.5, .65, .85, 1.1, 1.3, 1.45, 1.6, 1.9, 2.1, 2.3, 2.5}
			if s.Terrain == "А" {
				vals = []float64{.75, 1, 1.25, 1.5, 1.7, 1.85, 2, 2.25, 2.45, 2.65, 2.75}
			}
			h := s.RoofHeight
			k := vals[0]
			p("Определяем коэффициент k по таблице 11.2 для заданного типа местности и высоты покрытия H.")
			if h <= 5 {
				f("H=" + n(h) + " м; k=" + n(k))
			} else if h == 300 {
				k = vals[len(vals)-1]
				f("H=" + n(h) + " м; k=" + n(k))
			} else {
				for i := 1; i < len(heights); i++ {
					if h <= heights[i] {
						h1, h2, k1, k2 := heights[i-1], heights[i], vals[i-1], vals[i]
						k = k1 + (h-h1)/(h2-h1)*(k2-k1)
						p(fmt.Sprintf("Для высот %s и %s м табличные значения k равны %s и %s. Определяем k линейной интерполяцией.", n(h1), n(h2), n(k1), n(k2)))
						eq("k=@s{k}{1}+@f{H−@s{H}{1}}{@s{H}{2}−@s{H}{1}}·@d{@s{k}{2}−@s{k}{1}}", fmt.Sprintf("k=%s+@f{%s−%s}{%s−%s}·@d{%s−%s}=%s", n(k1), n(h), n(h1), n(h2), n(h1), n(k2), n(k1), n(k)))
						break
					}
				}
			}
			col, row := 0, 0
			if s.WinterWind > 6 {
				col = 2
			} else if s.WinterWind > 4 {
				col = 1
			}
			if s.JanuaryTemp < -25 {
				row = 2
			} else if s.JanuaryTemp < -15 {
				row = 1
			}
			kvs := [][]float64{{1.4, 1.4, 1.3}, {1.4, 1.4, 1.3}, {1.4, 1.3, 1.2}}
			if s.Terrain == "А" {
				kvs = [][]float64{{1.4, 1.3, 1.3}, {1.4, 1.3, 1.2}, {1.3, 1.2, 1.2}}
			}
			kv := kvs[row][col]
			p(fmt.Sprintf("По таблице 10.2 для температурного интервала %s, скорости ветра %s м/с и местности %s принимаем коэффициент kv.", []string{"от −15 до −5 °C", "от −25 до −15 °C", "ниже −25 °C"}[row], []string{"свыше 3 до 4", "свыше 4 до 6", "свыше 6"}[col], s.Terrain))
			f("@s{k}{v}=" + n(kv))
			p("По формуле (10.2) определяем коэффициент сноса; не менее 0,5 и не более 1. Характерный размер покрытия не более 100 м.")
			raw := (kv - .4*math.Sqrt(k)) * (.8 + .002*lc)
			eq("@s{c}{e}=max@d{0,5;min@d{1;@d{@s{k}{v}−0,4@r{k}}·@d{0,8+0,002@s{l}{c}}}}", fmt.Sprintf("@s{c}{e}=max@d{0,5;min@d{1;@d{%s−0,4@r{%s}}·@d{0,8+0,002·%s}}}=max@d{0,5;min@d{1;%s}}=%s", n(kv), n(k), n(lc), n(raw), n(s.CE)))
		}
		p("Определяем термический коэффициент ct по п. 10.10.")
		if s.CT < 1 {
			p("Подтверждены условия неутеплённого покрытия с повышенным тепловыделением, уклоном более 3% и отводом талой воды.")
		} else if paired {
			p("Условия снижения одновременно для обоих пролётов не подтверждены; принимаем единый коэффициент без уменьшения.")
		} else if !s.WarmRoof || s.Shape == "hanging" {
			p("Условия снижения вследствие тепловыделения и отвода талой воды не подтверждены.")
		} else {
			p("Условие уклона более 3% не выполнено; снижение вследствие тепловыделения не применяется.")
		}
		p("Принимаем ct=" + n(s.CT) + ".")
	}

	p("Нормативную нагрузку на покрытие (в таблицах Sн) определяем по формуле (10.1), где μ — коэффициент формы, Sg — нормативный вес снега на земле.")
	b.WriteString(snow68MainMath("@s{S}{н}=@s{c}{e}@s{c}{t}μ@s{S}{g}"))
	p("По п. 10.12 принимаем коэффициент надёжности по нагрузке γf=" + n(s.Gamma) + ". Определяем расчётное значение Sр.")
	b.WriteString(snow68MainMath("@s{S}{р}=@s{γ}{f}·@s{S}{н}"))
	if s.ReducedApplicable() {
		p("Температура января не выше −5 °C. По п. 10.11 для пониженного нормативного значения принимаем долю 0,5 при ce=1 и ct=1.")
		b.WriteString(snow68MainMath("@s{S}{пониж}=0,5·μ·@s{S}{g}"))
	} else {
		p(snowJanuaryReductionReason(s))
	}
	return b.String()
}

func snow68B1Load(s SnowCalc, c SnowCase) string {
	var b strings.Builder
	n := func(v float64) string { return word68Number(v, 3) }
	// All B.1 epures are piecewise constant. Repeated equal ordinates
	// share the calculation, but every distinct value is explicitly evaluated.
	values := []float64{}
	intervals := c.Intervals
	if len(c.PlanRegions) > 0 {
		intervals = nil
		for _, v := range c.PlanRegions {
			intervals = append(intervals, snowLinearInterval(v.X1, v.X2, v.Mu, v.MuEnd))
		}
	}
	for _, q := range intervals {
		if q.Mu != q.endMu() {
			return snow68CaseExample(s, c)
		}
		seen := false
		for _, mu := range values {
			if mu == q.Mu {
				seen = true
				break
			}
		}
		if !seen {
			values = append(values, q.Mu)
		}
	}
	if len(values) == 1 {
		b.WriteString(snowWordParagraph("Определяем нормативное и расчётное значения нагрузки по всей площади покрытия."))
	}
	for _, mu := range values {
		if len(values) > 1 {
			b.WriteString(snowWordParagraph("Определяем нагрузки на участках с коэффициентом формы μ=" + n(mu) + "."))
		}
		for _, f := range []string{
			fmt.Sprintf("@s{S}{н}=%s·%s·%s·%s=%s кПа", n(mu), n(s.CE), n(s.CT), n(s.Ground), n(s.Q(mu))),
			fmt.Sprintf("@s{S}{р}=%s·%s=%s кПа", n(s.Gamma), n(s.Q(mu)), n(s.QDesign(mu))),
		} {
			b.WriteString(word68Math(f))
		}
		if s.ReducedApplicable() {
			b.WriteString(word68Math(fmt.Sprintf("@s{S}{пониж}=0,5·%s·%s=%s кПа", n(mu), n(s.Ground), n(s.QReduced(mu)))))
		}
	}
	if len(values) > 1 {
		b.WriteString(snowWordParagraph("Границы участков и соответствующие значения нагрузок приводим в таблице."))
	}
	return b.String()
}
