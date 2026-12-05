package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// All values are read from the saved model. This helper never changes a case.
func snow68ConeTables(s SnowCalc, c SnowCase) (string, bool) {
	if (s.Shape != "cone" && s.Shape != "dome") || len(c.Polar) == 0 {
		return "", false
	}
	s = snowCaseCalc(s, c)
	n := func(v float64) string { return word68Number(v, 3) }
	lo, hi, partial := snowPartialSectorBounds(c)
	if partial && c.Sector == nil {
		if len(c.Polar) == 0 {
			return "", false
		}
		mu := 0.
		for _, p := range c.Polar {
			mu = math.Max(mu, p.Mu)
		}
		// Only compress a uniform mask when every actual ordinate matches it.
		for _, p := range c.Polar {
			a := math.Mod(p.Beta+360, 360)
			want := 0.
			if a >= lo && a < hi {
				want = mu
			}
			if math.Abs(p.Mu-want) > 1e-10 {
				return "", false
			}
		}
		rows := [][]string{{fmt.Sprintf("%s ≤ β < %s", n(lo), n(hi)), n(mu), n(s.Q(mu)), n(s.QDesign(mu))}, {"Остальная часть", "0", "0", "0"}}
		heads := []string{"Сектор β, °", "μ", "Sн, кПа", "Sр, кПа"}
		widths := []int{3700, 1800, 2000, 2000}
		if s.ReducedApplicable() {
			heads = append(heads, "Sпониж, кПа")
			widths = []int{3300, 1100, 1700, 1700, 1700}
			rows[0] = append(rows[0], n(s.QReduced(mu)))
			rows[1] = append(rows[1], "0")
		}
		return snowWordParagraph("Нагрузка постоянна по радиусу от центра до края; 360° соответствует 0°.") + snow68Table("Распределение нагрузки по секторам", heads, rows, widths), true
	}
	// Matrix columns use actual angles (including discontinuity rays).
	// Retain all radii and angles in the model, with no interpolation or rounding before multiplication.
	type point struct{ r, a float64 }
	grid := map[point]float64{}
	rr, aa := map[float64]bool{}, map[float64]bool{}
	for _, p := range c.Polar {
		grid[point{p.Radius, p.Beta}] = p.Mu
		rr[p.Radius] = true
		aa[p.Beta] = true
	}
	radii, angles := []float64{}, []float64{}
	for v := range rr {
		radii = append(radii, v)
	}
	for v := range aa {
		angles = append(angles, v)
	}
	sort.Float64s(radii)
	sort.Float64s(angles)
	// Compress only a provably symmetric half of the stored data.
	symmetric := true
	for _, rad := range radii {
		for _, a := range angles {
			v, ok := grid[point{rad, a}]
			if !ok {
				return "", false
			}
			if a > 180 && math.Abs(v) > 1e-10 {
				symmetric = false
			}
			if a >= 90 && a <= 180 {
				w, ok := grid[point{rad, 180 - a}]
				if !ok || math.Abs(w-v) > 1e-10 {
					symmetric = false
				}
			}
		}
	}
	if symmetric {
		reduced := []float64{}
		for _, a := range angles {
			if a <= 90 {
				reduced = append(reduced, a)
			}
		}
		angles = reduced
	}
	var b strings.Builder
	if symmetric {
		b.WriteString(snowWordParagraph("z — радиальная координата, β — полярный угол. При 90° < β ≤ 180° принимаем значения при угле 180° − β; на остальной половине нагрузка равна нулю."))
	}
	if partial {
		b.WriteString(snowWordParagraph(fmt.Sprintf("Загруженный сектор %s°–%s° включительно; за его пределами μ=0. Исходное распределение не перенормируем.", n(lo), n(hi))))
	}
	fs := []struct {
		name string
		fn   func(float64) float64
	}{{"Коэффициент формы μ", func(v float64) float64 { return v }}, {"Нормативная снеговая нагрузка, кПа", s.Q}, {"Расчётная снеговая нагрузка, кПа", s.QDesign}}
	if s.ReducedApplicable() {
		fs = append(fs, struct {
			name string
			fn   func(float64) float64
		}{"Пониженная нормативная снеговая нагрузка, кПа", s.QReduced})
	}
	for _, f := range fs {
		for start := 0; start < len(angles); start += 7 {
			end := start + 7
			if end > len(angles) {
				end = len(angles)
			}
			heads := []string{"z, м / β"}
			widths := []int{1450}
			for _, a := range angles[start:end] {
				heads = append(heads, word68Number(a, 2)+"°")
				widths = append(widths, 8050/(end-start))
			}
			rows := [][]string{}
			for _, rad := range radii {
				row := []string{n(rad)}
				for _, a := range angles[start:end] {
					row = append(row, n(f.fn(grid[point{rad, a}])))
				}
				rows = append(rows, row)
			}
			title := f.name
			if len(angles) > 7 {
				title += fmt.Sprintf(" (β=%s°–%s°)", n(angles[start]), n(angles[end-1]))
			}
			b.WriteString(snow68Table(title, heads, rows, widths))
		}
	}
	return b.String(), true
}

func snow68Common(s SnowCalc) string {
	var b strings.Builder
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(word68Math(t)) }
	n := func(v float64) string { return word68Number(v, 3) }
	p("Расчёт выполняем по разделу 10 и приложению Б СП 20.13330.2016 на горизонтальную проекцию покрытия. Промежуточные значения приведены округлённо; вычисления выполняем без промежуточного округления.")
	p(fmt.Sprintf("Принимаем нормативный вес снегового покрова на земле Sg=%s кПа (%s).", n(s.Ground), s.SiteLabel()))
	p("Определяем нормативное значение снеговой нагрузки Sн по формуле (10.1), где μ — коэффициент формы, ce — коэффициент сноса снега, ct — термический коэффициент.")
	b.WriteString(snow68MainMath("@s{S}{н}=μ·@s{c}{e}·@s{c}{t}·@s{S}{g}"))
	p("Определяем расчётную нагрузку Sр по п. 10.12 с учётом коэффициента надёжности γf.")
	b.WriteString(snow68MainMath("@s{S}{р}=@s{γ}{f}·@s{S}{н}"))
	if s.Shape != "cone" && s.Shape != "dome" {
		f(fmt.Sprintf("@s{S}{н}=μ·%s·%s·%s=%sμ кПа", n(s.CE), n(s.CT), n(s.Ground), n(s.Q(1))))
		f(fmt.Sprintf("@s{S}{р}=%s·%sμ=%sμ кПа", n(s.Gamma), n(s.Q(1)), n(s.QDesign(1))))
	} else {
		p("Коэффициент сноса определяем для каждого загружения отдельно.")
	}
	if s.ReducedApplicable() {
		p("По п. 10.11 определяем пониженное нормативное значение нагрузки без коэффициентов ce и ct.")
		b.WriteString(snow68MainMath("@s{S}{пониж}=0,5·μ·@s{S}{g}"))
		f(fmt.Sprintf("@s{S}{пониж}=0,5·μ·%s=%sμ кПа", n(s.Ground), n(s.QReduced(1))))
	}
	for i, line := range snowWordCoefTrace(s) {
		if i < 7 || strings.Contains(line, "Пониженная нормативная нагрузка по п. 10.11") || (s.Shape == "cone" || s.Shape == "dome") && strings.Contains(line, "ce =") {
			continue
		}
		p(line)
	}
	return b.String()
}

func snow68CaseExample(s SnowCalc, c SnowCase) string {
	s = snowCaseCalc(s, c)
	n := func(v float64) string { return word68Number(v, 3) }
	mu := s.MaxMu(c)
	for _, p := range c.Polar {
		mu = math.Max(mu, p.Mu)
	}
	var b strings.Builder
	b.WriteString(snowWordParagraph("Для примера определяем нагрузку в точке с максимальным коэффициентом формы. Остальные ординаты определяем по тем же зависимостям; результаты приводим в таблицах."))
	for _, f := range []string{fmt.Sprintf("@s{S}{н}=%s·%s·%s·%s=%s кПа", n(mu), n(s.CE), n(s.CT), n(s.Ground), n(s.Q(mu))), fmt.Sprintf("@s{S}{р}=%s·%s=%s кПа", n(s.Gamma), n(s.Q(mu)), n(s.QDesign(mu)))} {
		b.WriteString(word68Math(f))
	}
	if s.ReducedApplicable() {
		b.WriteString(word68Math(fmt.Sprintf("@s{S}{пониж}=0,5·%s·%s=%s кПа", n(mu), n(s.Ground), n(s.QReduced(mu)))))
	}
	return b.String()
}

// A standalone paragraph of application instructions in brief reports; shared
// normative and combination instructions remain in the existing summary.
func snow68BriefApplication(s SnowCalc, v SnowLoadView) string {
	var a []string
	if snowLoadKind0664(v) == 1 {
		a = append(a, "Учитывать при более неблагоприятной работе конструкций при частичном загружении (п. 10.4).")
	}
	if s.RightRoof != nil && s.RightRoof.Shape != "none" && s.RoofAssembly == nil {
		if len(v.Cases) > 0 && snowContextActive(s, v.Cases[0]) != 0 {
			a = append(a, "Рассматривать совместно с каждым загружением другого пролёта с учётом правил сопряжения.")
		}
	} else if !snowHasStepGroups(s) {
		a = append(a, "Самостоятельное загружение; с другими вариантами не суммировать.")
	}
	return strings.Join(a, " ")
}
