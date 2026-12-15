package main

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Word report presentation uses saved values only.
func windWordFmt(v float64, decimals int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "—"
	}
	if math.Abs(v) < .5/math.Pow10(decimals) {
		v = 0
	}
	return strings.ReplaceAll(decimalInput(v, decimals), "-", "−")
}
func windWordHeader(values []string, widths []int) string {
	return tempTableHeaderRow(values, widths)
}
func wind696Number(v float64) string { return windWordFmt(v, 3) }
func wind696Unit(i WindInput) (string, float64, int) {
	if i.DisplayUnit == "kgf" {
		return "кгс/м²", kgfPerKN / 1000, 1
	}
	return "кПа", .001, 3
}
func wind696Points(c WindCalculation) []WindProfilePoint {
	if len(c.Profile) > 0 {
		return c.Profile
	}
	return []WindProfilePoint{{Z: c.Input.Z, Result: c.Result}}
}
func wind696Table(b *strings.Builder, title string, headers []string, widths []int, rows [][]string) {
	if len(rows) == 0 {
		return
	}
	b.WriteString(snowWordHeading("Таблица SNOW68_TABLE. " + title))
	b.WriteString(tempTableStart(widths))
	b.WriteString(windWordHeader(headers, widths))
	for _, row := range rows {
		b.WriteString(tempTableRow(row, widths))
	}
	b.WriteString("</w:tbl>")
}
func wind696Level(points []WindProfilePoint, k int) string {
	p := points[k]
	s := wind696Number(p.Z)
	if k+1 < len(points) && math.Abs(points[k+1].Z-p.Z) < 1e-8 && points[k+1].Z != p.Z {
		s += " (снизу)"
	} else if k > 0 && math.Abs(points[k-1].Z-p.Z) < 1e-8 && points[k-1].Z != p.Z {
		s += " (сверху)"
	}
	return s
}
func windWordZoneTitle(z WindZoneCalculation) string {
	name := strings.TrimPrefix(z.Name, "Крыша: ")
	if z.Code == "F" && z.Surface == "roof" {
		name = "Наветренные углы"
	}
	if strings.Contains(name, "зона "+z.Code) || strings.Contains(name, "Зона "+z.Code) {
		return name
	}
	return "Зона " + z.Code + ". " + name
}
func windWordTable(c WindCalculation, title string) string {
	unit, factor, prec := wind696Unit(c.Input)
	points := wind696Points(c)
	rows := [][]string{}
	vals := wind698Values(c.Input.PulseMode)
	// No linear approximation of a nonlinear product k*zeta.
	for _, g := range wind697Groups(points, vals, c.Input.PulseMode == "mean" && c.Input.KMode != "formula") {
		row := []string{wind697Level(points, g)}
		for k, v := range vals(points[g[0]].Result) {
			end := vals(points[g[1]].Result)[k]
			a, b := windWordFmt(v*factor, prec), windWordFmt(end*factor, prec)
			if math.Abs(v-end) > 1e-10 {
				a += " → " + b
			}
			row = append(row, a)
		}
		rows = append(rows, row)
	}
	var b strings.Builder
	headers, widths := wind698PressureHeaders(c.Input.PulseMode, unit)
	wind696Table(&b, title, append([]string{"Отметка, м"}, headers...), append([]int{1700}, widths...), rows)
	return b.String()
}

func wind698Values(mode string) func(WindResult) []float64 {
	return func(r WindResult) []float64 {
		if mode == "mean" {
			return []float64{r.MeanPa, r.DesignPa}
		}
		return []float64{r.MeanPa, r.PulsePa, r.NormPa, r.DesignPa}
	}
}
func wind698PressureHeaders(mode, unit string) ([]string, []int) {
	if mode == "mean" {
		return []string{"Средняя нормативная, " + unit, "Средняя расчётная, " + unit}, []int{4055, 4055}
	}
	return []string{"Средняя нормативная, " + unit, "Пульсационная нормативная, " + unit, "Суммарная нормативная, " + unit, "Суммарная расчётная, " + unit}, []int{1960, 2050, 2060, 2040}
}
func wind698RoofResults(v WindVariant, alt string) string {
	var b strings.Builder
	var rows [][]string
	var headers []string
	var widths []int
	for _, z := range v.Zones {
		if z.Surface != "roof" || z.Alternative != alt {
			continue
		}
		c := z.Calculation
		unit, fac, prec := wind696Unit(c.Input)
		headers, widths = wind698PressureHeaders(c.Input.PulseMode, unit)
		vals := wind698Values(c.Input.PulseMode)
		p := wind696Points(c)
		for _, g := range wind697Groups(p, vals, c.Input.PulseMode == "mean" && c.Input.KMode != "formula") {
			row := []string{z.Code, wind697Level(p, g)}
			for k, a := range vals(p[g[0]].Result) {
				end := vals(p[g[1]].Result)[k]
				s := windWordFmt(a*fac, prec)
				if math.Abs(a-end) > 1e-10 {
					s += " → " + windWordFmt(end*fac, prec)
				}
				row = append(row, s)
			}
			rows = append(rows, row)
		}
	}
	if len(rows) == 0 {
		return ""
	}
	// Preserve every saved ordinate, grouped only by the existing lossless rule.
	for k := range widths {
		widths[k] = widths[k] * 7200 / 8110
	}
	wind696Table(&b, "Ветровая нагрузка на кровлю", append([]string{"Зона", "Отметка, м"}, headers...), append([]int{900, 1710}, widths...), rows)
	return b.String()
}

func wind697Groups(p []WindProfilePoint, values func(WindResult) []float64, linear bool) [][2]int {
	var out [][2]int
	for a := 0; a < len(p); {
		b := a
		for k := a + 1; k < len(p); k++ {
			if p[k].Z-p[k-1].Z < 1e-8 {
				break
			}
			v0, v1 := values(p[a].Result), values(p[k].Result)
			ok := true
			for j := a; j <= k && ok; j++ {
				v := values(p[j].Result)
				t := 0.
				if linear {
					t = (p[j].Z - p[a].Z) / (p[k].Z - p[a].Z)
				}
				for m := range v {
					want := v0[m] + t*(v1[m]-v0[m])
					if math.Abs(v[m]-want) > 1e-10*math.Max(1, math.Abs(want)) {
						ok = false
						break
					}
				}
			}
			if !ok {
				break
			}
			b = k
		}
		out = append(out, [2]int{a, b})
		if linear && b > a && b+1 < len(p) && p[b+1].Z-p[b].Z >= 1e-8 {
			a = b
		} else {
			a = b + 1
		}
	}
	return out
}
func wind697Range(a, b float64) string {
	if math.Abs(a-b) < 1e-10 {
		return wind696Number(a)
	}
	return wind696Number(a) + " → " + wind696Number(b)
}
func wind697Level(p []WindProfilePoint, r [2]int) string {
	if r[0] == r[1] {
		return wind696Level(p, r[0])
	}
	return wind696Number(p[r[0]].Z) + "–" + wind696Number(p[r[1]].Z)
}
func wind697HeightCondition(i WindInput, d float64) string {
	n := wind696Number
	h := i.Height
	var b strings.Builder
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(word68Math(t)) }
	prefix := "Для рассматриваемого здания по п. 11.1.5 СП 20.13330.2016, подпункт 2, применяется перечисление "
	if h <= d {
		p(prefix + "а). При высоте здания " + n(h) + " м выполняется условие:")
		f("h ≤ d = " + n(d) + " м")
		p("На всей высоте стены:")
		f("@s{z}{e}=h=" + n(h) + " м")
	} else if h <= 2*d {
		p(prefix + "б). При высоте здания " + n(h) + " м выполняется условие:")
		f(n(d) + " м < h ≤ " + n(2*d) + " м")
		p("Граница участков по высоте:")
		f("h−d=" + n(h) + "−" + n(d) + "=" + n(h-d) + " м")
		f("0 ≤ z < h−d: @s{z}{e}=d=" + n(d) + " м")
		f("h−d ≤ z ≤ h: @s{z}{e}=h=" + n(h) + " м")
	} else {
		p(prefix + "в). При высоте здания " + n(h) + " м выполняется условие:")
		f("h > 2d = " + n(2*d) + " м")
		p("Границы участков по высоте:")
		f("d=" + n(d) + " м")
		f("h−d=" + n(h) + "−" + n(d) + "=" + n(h-d) + " м")
		f("0 ≤ z ≤ d: @s{z}{e}=d=" + n(d) + " м")
		f("d < z < h−d: @s{z}{e}=z")
		f("h−d ≤ z ≤ h: @s{z}{e}=h=" + n(h) + " м")
	}
	return b.String()
}

func wind696Method(c WindCalculation) string {
	i := c.Input
	var b strings.Builder
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(snow68MainMath(t)) }
	b.WriteString(snowWordHeading("3. Методика расчёта"))
	p("Коэффициент k учитывает изменение давления по высоте. Коэффициент c определяет величину и знак давления на поверхность.")
	p(wind06910AeroExplanation(i))
	if i.Geometry == "building" {
		p("Эквивалентную высоту zₑ для стен определяем по п. 11.1.5. Здесь d — размер здания поперёк направления ветра, h — высота здания, z — отметка над землёй.")
		if len(c.Variants) == 0 {
			b.WriteString(wind697HeightCondition(i, i.Depth))
		}
		if len(c.Variants) > 0 {
			p("Для кровельных зон давление определяем на эквивалентной высоте h; по высоте от карниза до конька оно принимается постоянным.")
		}
	} else if i.Geometry == "free_wall" {
		p("Для отдельно стоящей стены эквивалентная высота равна высоте стены (схема В.1.1).")
		f("@s{z}{e}=h")
	} else if i.Geometry == "tower" {
		p("Для башенного сооружения по п. 11.1.5 эквивалентная высота совпадает с отметкой над землёй.")
		f("@s{z}{e}=z")
	}
	if i.KMode == "formula" {
		p("Коэффициент k при zₑ ≥ 10 м определяем по формуле (11.4), параметры k₁₀ и α — по таблице 11.3; при zₑ < 10 м используем таблицу 11.2.")
		f("k=@s{k}{10}·@p{@d{@f{@s{z}{e}}{10}}}{2α}")
	} else {
		p("Коэффициент k определяем по таблице 11.2. Между табличными отметками применяем линейную интерполяцию; до 5 м принимаем значение для 5 м.")
	}
	p("Среднюю составляющую определяем по формуле (11.2) СП 20.13330.2016.")
	f("@s{w}{m}=@s{w}{0}·k@d{@s{z}{e}}·c")
	if i.PulseMode != "mean" {
		p("Коэффициент пульсаций ζ определяем по таблице 11.4, коэффициент пространственной корреляции ν — по таблицам 11.6 и 11.7 в зависимости от размеров ρ и χ. Между узлами таблицы 11.6 применяем билинейную интерполяцию.")

		if i.PulseMode == "dynamic" {
			p("По формуле (11.7) для сохранённого динамического расчёта применяется коэффициент динамичности ξ. Его значения и безразмерный период Tg₁ приведены ниже. Принятая аппроксимация графика рисунка 11.1 не является нормативной формулой.")
			f("@s{w}{g}=@s{w}{m}·ξ·ζ@d{@s{z}{e}}·ν")
		} else {
			p("Для безрезонансной ветви пульсационную составляющую определяем по п. 11.1.8а, формуле (11.5).")
			f("@s{w}{g}=@s{w}{m}·ζ@d{@s{z}{e}}·ν")
		}
	} else {
		p("Определяем среднюю составляющую ветровой нагрузки.")
	}
	if i.PulseMode != "mean" {
		p("Суммарную нормативную нагрузку определяем по формуле (11.1) СП 20.13330.2016.")
		f("w=@s{w}{m}+@s{w}{g}")
	}
	p("Расчётное давление определяем умножением нормативного значения на коэффициент надёжности по нагрузке γf (п. 11.4).")
	if i.PulseMode == "mean" {
		f("@s{w}{m,р}=@s{γ}{f}·@s{w}{m}")
	} else {
		f("@s{w}{р}=@s{γ}{f}·w")
	}
	return b.String()
}

// Retain the single-zone entry point used by legacy saved calculations.
func windWordMethod(i WindInput) string { return wind696Method(WindCalculation{Input: i}) }
func wind696Input(c WindCalculation) string {
	i := c.Input
	unit, fac, prec := wind696Unit(i)
	var b strings.Builder
	b.WriteString(snowWordHeading("1. Общие положения"))
	intro := "Определяем внешнее ветровое давление"
	if i.Geometry == "free_wall" {
		intro = "Определяем ветровую нагрузку на отдельно стоящую стену"
	}
	b.WriteString(snowWordParagraph(intro + " по разделу 11 и приложению В СП 20.13330.2016. Внутреннее давление, силы трения и пиковые нагрузки в данном расчёте не рассматриваются. Положительные значения соответствуют давлению на поверхность, отрицательные — отсосу. Расчёт ведём без промежуточного округления; в отчёте величины приведены до трёх знаков после запятой, углы — до одного."))
	if i.DisplayUnit == "kgf" {
		b.WriteString(snowWordParagraph("Давления в таблицах приведены в кгс/м² с округлением до одного знака после запятой."))
	}
	b.WriteString(snowWordHeading("2. Исходные данные"))
	rows := [][]string{}
	w0Name := "Нормативное ветровое давление"
	if !i.ManualW0 {
		rows = append(rows, []string{"Ветровой район", "—", i.Region})
		w0Name += " (таблица 11.1 СП 20.13330.2016)"
	}
	rows = append(rows, []string{w0Name + ", " + unit, "w₀", windWordFmt(c.Result.W0Pa*fac, prec)}, []string{"Тип местности", "—", i.Terrain}, []string{"Коэффициент надёжности по нагрузке", "γf", wind696Number(i.Gamma)})
	if i.PulseMode == "dynamic" {
		rows = append(rows, []string{"Первая собственная частота, Гц", "f₁", wind696Number(i.Frequency)}, []string{"Логарифмический декремент", "δ", wind696Number(i.Delta)})
	}
	wind696Table(&b, "Исходные параметры", []string{"Параметр", "Обозначение в формулах СП", "Значение"}, []int{4800, 2500, 2510}, rows)
	return b.String()
}
func wind696Geometry(c WindCalculation) string {
	i := c.Input
	var rows [][]string
	if len(c.Variants) > 0 && i.Geometry == "building" {
		along, across, height, edge := "Размер вдоль конька, м", "Размер поперёк конька, м", "Высота от земли до конька, м", "Высота карниза, м"
		if i.RoofRise == 0 {
			along, across, height, edge = "Продольный размер в плане, м", "Поперечный размер в плане, м", "Высота от земли до плоского покрытия, м", "Высота кромки покрытия, м"
		}
		if i.RoofRise < 0 {
			along, across, height = "Продольный размер в плане, м", "Поперечный размер в плане, м", "Высота здания, м"
		}
		rows = append(rows, []string{along, "B", wind696Number(i.Depth)}, []string{across, "L", wind696Number(i.Rho)}, []string{height, "h", wind696Number(i.Height)})
		if i.RoofRise >= 0 {
			rows = append(rows, []string{"Подъём кровли, м", "f", wind696Number(i.RoofRise)}, []string{edge, "h−f", wind696Number(i.Height - i.RoofRise)}, []string{"Уклон кровли, °", "β", windWordFmt(math.Atan2(2*i.RoofRise, i.Rho)*180/math.Pi, 1)})
		}

	} else {
		rows = append(rows, []string{"Высота сооружения, м", "h", wind696Number(i.Height)})
		if i.Geometry == "free_wall" {
			rows = append(rows, []string{"Длина стены, м", "L", wind696Number(i.Rho)})
		} else if i.Geometry == "building" {
			rows = append(rows, []string{"Размер поперёк ветра, м", "d", wind696Number(i.Depth)})
		}
		if len(c.Variants) == 0 {
			rows = append(rows, []string{"Расчётная отметка, м", "z", wind696Number(i.Z)})
		}
	}
	var b strings.Builder
	wind696Table(&b, "Геометрические параметры", []string{"Параметр", "Обозначение в формулах СП", "Значение"}, []int{4800, 2500, 2510}, rows)
	return b.String()
}
func wind696Image(png []byte, caption string, imageNum *int, rel *strings.Builder, entries map[string]string) string {
	*imageNum++
	id := *imageNum
	path := fmt.Sprintf("word/media/wind_%d.png", id)
	entries[path] = string(png)
	fmt.Fprintf(rel, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/wind_%d.png"/>`, id, id)
	tag := strings.ReplaceAll(tempWordImageInline(id, 1400, 470), "Схема транспортной нагрузки", "Ветровая нагрузка")
	tag = snow693ImageCenter(tag, true)
	cap := snow68FigureCaption(caption)
	cap = strings.ReplaceAll(cap, "<w:keepNext/>", "")
	cap = strings.Replace(cap, "</w:pPr>", `<w:jc w:val="center"/></w:pPr>`, 1)
	return tag + cap
}
func windWordAddFigure(v WindVariant, roof bool, alt string, imageNum *int, rel *strings.Builder, entries map[string]string) (string, error) {
	png, e := windReportDiagram(v, roof, alt)
	if e != nil {
		return "", e
	}
	cap := "План здания. " + v.Name + ". Разбивка стен на зоны (коэффициенты cₑ)"
	if roof {
		cap = "План здания. " + v.Name + ". Разбивка кровли на зоны (коэффициенты cₑ)"
	}
	if v.ID == "W" {
		cap = "Разбивка отдельно стоящей стены на зоны (коэффициенты cₓ)"
	}
	return wind696Image(png, cap, imageNum, rel, entries), nil
}
func wind696ZoneRows(v WindVariant, roof bool, alt string, pulse bool) [][]string {
	rows := [][]string{}
	for _, z := range v.Zones {
		if (z.Surface == "roof") != roof || roof && z.Alternative != alt {
			continue
		}
		i, r := z.Calculation.Input, z.Calculation.Result
		a, b, n := "—", "—", "1"
		if roof && len(z.Rectangles) > 0 {
			x := z.Rectangles[0]
			a = wind696Number(x.Y1 - x.Y0)
			b = wind696Number(x.X1 - x.X0)
			n = fmt.Sprint(len(z.Rectangles))
		} else if v.ID == "W" || z.Code == "D" || z.Code == "E" {
			a = wind696Number(z.To - z.From)
		} else {
			b = wind696Number(z.To - z.From)
			n = "2"
		}
		row := []string{z.Code, a, b, n, wind696Number(r.C)}
		if !roof {
			row = []string{z.Code, wind696Number(z.To - z.From), n, wind696Number(r.C)}
		}
		if pulse {
			row = append(row, wind696Number(i.Rho), wind696Number(i.Chi), wind696Number(r.Nu))
		}
		rows = append(rows, row)
	}
	return rows
}
func wind696Coefficients(v WindVariant, roof bool, alt string, pulse bool, full bool) string {
	var b strings.Builder
	title := "Размеры участков стен"
	src := "таблица В.2, рисунок В.3"
	if v.ID == "W" {
		src = "таблица В.1, схема В.1.1"
	}
	if roof {
		title = "Размеры участков кровли"
		src = "таблица В.3б, рисунок В.4"
		if v.ID == "CROSS" {
			src = "таблица В.3а, рисунок В.4"
		}
	}
	h := []string{"Зона", "Ширина одного участка, м", "Протяжённость одного участка, м", "Число участков", "Аэродинамический коэффициент c"}
	w := []int{900, 2350, 2500, 1600, 2000}
	if !roof {
		h = []string{"Зона", "Длина участка стены, м", "Число участков", "Аэродинамический коэффициент c"}
		w = []int{1100, 3100, 2200, 3410}
	}
	if pulse {
		h = append(h, "Размер поверхности ρ, м (таблица 11.7)", "Размер поверхности χ, м (таблица 11.7)", "Коэффициент пространственной корреляции ν (таблица 11.6)")
		w = []int{650, 1650, 1800, 1200, 1100, 1250, 1250, 1100}
		if !roof {
			w = []int{750, 1700, 1250, 1700, 1350, 1350, 1710}
		}
	}
	coefTable := strings.Split(src, ",")[0]
	for k := range h {
		if h[k] == "Аэродинамический коэффициент c" {
			symbol := "cₑ"
			if v.ID == "W" {
				symbol = "cₓ"
			}
			h[k] = "Аэродинамический коэффициент " + symbol + " (" + coefTable + " СП 20.13330.2016)"
		}
	}
	symbol := "cₑ"
	if v.ID == "W" {
		symbol = "cₓ"
	}
	b.WriteString(snowWordParagraph("Аэродинамические коэффициенты " + symbol + ": " + src + " СП 20.13330.2016."))
	if roof && full {
		b.WriteString(snowWordParagraph("Коэффициенты cₑ определяем по углу β и соответствующему знаковому варианту таблицы; промежуточные значения — линейной интерполяцией. Размеры участков кровли приведены в горизонтальной проекции."))
	}
	if pulse {
		b.WriteString(snowWordParagraph("Коэффициент пространственной корреляции ν определяем по таблице 11.6 по размерам расчётной поверхности ρ и χ (таблица 11.7). В принятой зональной методике для боковых стен здания (зоны A/B/C) принимаем ρ = 0,4 длины зоны, для торцевых стен D/E и отдельно стоящей стены — прежний размер зоны; χ — общая высота. Для кровли сохраняем размеры одного участка в плане. Расчёт пульсаций для отдельного элемента требует уточнения расчётной поверхности."))
	}
	wind696Table(&b, title+" и коэффициенты", h, w, wind696ZoneRows(v, roof, alt, pulse))
	return b.String()
}

// Tabular k and zeta are shared across zones of one direction. Use exact
// stored profile ordinates, not a recalculation or a rounded pressure law.
func wind696Heights(c WindCalculation) string {
	points := wind696Points(c)
	rows := [][]string{}
	pulse := c.Input.PulseMode != "mean"
	h := []string{"Интервал высот z, м", "Эквивалентная высота zₑ, м", "Коэффициент изменения давления k"}
	if c.Input.KMode == "formula" {
		h[2] += " (формула (11.4), таблица 11.3)"
	} else {
		h[2] += " (таблица 11.2 СП 20.13330.2016)"
	}
	w := []int{3200, 3300, 3310}
	if pulse {
		h = append(h, "Коэффициент пульсаций ζ (таблица 11.4 СП 20.13330.2016)")
		w = []int{2500, 2500, 2400, 2410}
	}
	vals := func(r WindResult) []float64 {
		if pulse {
			return []float64{r.Ze, r.K, r.Zeta}
		}
		return []float64{r.Ze, r.K}
	}
	for _, g := range wind697Groups(points, vals, c.Input.KMode != "formula") {
		a, b := vals(points[g[0]].Result), vals(points[g[1]].Result)
		row := []string{wind697Level(points, g)}
		for k := range a {
			row = append(row, wind697Range(a[k], b[k]))
		}
		rows = append(rows, row)
	}
	var b strings.Builder
	if c.Input.KMode != "formula" {
		b.WriteString(snowWordParagraph("Стрелка в таблице обозначает линейное изменение между границами указанного участка."))
	}
	wind696Table(&b, "Эквивалентные высоты и коэффициенты", h, w, rows)
	return b.String()
}
func wind696Substitution(c WindCalculation) string {
	r := c.Result
	i := c.Input
	n := wind696Number
	unit, fac, prec := wind696Unit(i)
	load := func(v float64) string { return windWordFmt(v*fac, prec) }
	var b strings.Builder
	b.WriteString(snowWordParagraph("Пример численной подстановки для одной строки таблицы результатов. Остальные строки рассчитаны аналогично; числа в подстановке показаны с округлением. Зона " + i.AeroZone + " на отметке " + n(i.Z) + " м: zₑ=" + n(r.Ze) + " м, k=" + n(r.K) + ", " + wind06910AeroSymbol(i) + "=" + n(r.C) + "."))
	b.WriteString(word68Math("@s{w}{m}=" + load(r.W0Pa) + "·" + n(r.K) + "·" + n(r.C) + "=" + load(r.MeanPa) + " " + unit))
	if i.PulseMode != "mean" {
		b.WriteString(snowWordParagraph("Принимаем ζ=" + n(r.Zeta) + " и ν=" + n(r.Nu) + "."))
		x := load(r.MeanPa) + "·" + n(r.Zeta) + "·" + n(r.Nu)
		if i.PulseMode == "dynamic" {
			b.WriteString(snowWordParagraph("Для сохранённого расчёта Tg₁=" + n(r.Tg1) + ", ξ=" + n(r.Xi) + "."))
			x += "·" + n(r.Xi)
		}
		b.WriteString(word68Math("@s{w}{g}=" + x + "=" + load(r.PulsePa) + " " + unit))
	}
	if i.PulseMode == "mean" {
		b.WriteString(word68Math("@s{w}{m,р}=" + n(i.Gamma) + "·" + load(r.MeanPa) + "=" + load(r.DesignPa) + " " + unit))
	} else {
		b.WriteString(word68Math("w=" + load(r.MeanPa) + "+" + load(r.PulsePa) + "=" + load(r.NormPa) + " " + unit))
		b.WriteString(word68Math("@s{w}{р}=" + n(i.Gamma) + "·" + load(r.NormPa) + "=" + load(r.DesignPa) + " " + unit))
	}
	return b.String()
}
func wind696Warnings(c WindCalculation) string {
	var b strings.Builder
	if c.Input.PulseMode == "mean" {
		b.WriteString(snowWordParagraph("Пульсационная составляющая в данном расчёте не учитывается. Необходимость её учёта проверяется по п. 11.1.8 СП 20.13330.2016."))
	} else if c.Input.PulseMode == "nonresonant" {
		b.WriteString(snowWordParagraph("Применимость формулы (11.5) необходимо подтвердить условиями п. 11.1.8 СП 20.13330.2016."))
	}
	if len(c.Variants) > 0 && c.Input.RoofRise > 0 && c.Input.PulseMode != "mean" {
		b.WriteString(snowWordParagraph("Для наклонной кровли необходимо проверить применимость размеров корреляции по горизонтальной проекции (таблица 11.7)."))
	}
	seen := map[string]bool{}
	check := func(r WindResult) {
		for _, s := range r.Warnings {
			if strings.Contains(s, "за пределами") || strings.Contains(s, "превышает предельную") || strings.Contains(s, "вне проверенной") || strings.Contains(s, "не меньше высоты") || strings.Contains(s, "f₁≤f_lim") || strings.Contains(s, "f₁≥f_lim") || strings.Contains(s, "Нетипичное соотношение") {
				if !seen[s] {
					b.WriteString(snowWordParagraph(s))
					seen[s] = true
				}
			}
		}
	}
	check(c.Result)
	for _, v := range c.Variants {
		for _, z := range v.Zones {
			check(z.Calculation.Result)
			for _, p := range z.Calculation.Profile {
				check(p.Result)
			}
		}
	}
	return b.String()
}
func wind696Result(b *strings.Builder, c WindCalculation, title string, imageNum *int, rel *strings.Builder, entries map[string]string) error {
	b.WriteString(windWordTable(c, title))
	if imageNum != nil {
		png, e := wind696Epure(c)
		if e != nil {
			return e
		}
		b.WriteString(wind696Image(png, "Эпюра ветровой нагрузки. "+title, imageNum, rel, entries))
	}
	return nil
}
func windWordAppend(c WindCalculation, title string) string {
	s, e := windWordGroup(c, title, nil, nil, nil, wordReportFull)
	if e != nil {
		return ""
	}
	return s
}
func windWordGroup(c WindCalculation, title string, imageNum *int, rel *strings.Builder, entries map[string]string, modes ...wordReportMode) (string, error) {
	full := len(modes) == 0 || modes[0] != wordReportBrief
	var b strings.Builder
	b.WriteString(snowWordHeading(title))
	b.WriteString(wind696Input(c))
	b.WriteString(wind696Geometry(c))
	if imageNum != nil && c.Input.Geometry == "building" && len(c.Variants) > 0 {
		png, e := wind06910GeometryFigure(c.Input)
		if e != nil {
			return "", e
		}
		b.WriteString(wind696Image(png, "Исходная размерная схема здания (условно, не в масштабе)", imageNum, rel, entries))
	}
	if full {
		b.WriteString(wind696Method(c))
	}
	root := "3"
	if full {
		root = "4"
	}
	b.WriteString(snowWordHeading(root + ". Результаты расчёта"))
	b.WriteString(wind696Warnings(c))
	b.WriteString(snowWordParagraph("В таблицах результатов одинаковые значения приведены на интервалах высот; стрелка обозначает линейное изменение нагрузки. На границах скачка учитываются значения с обеих сторон."))
	if len(c.Variants) == 0 {
		b.WriteString(snowWordParagraph(wind06910AeroExplanation(c.Input)))
		b.WriteString(snowWordParagraph("Аэродинамический коэффициент " + wind06910AeroSymbol(c.Input) + "=" + wind696Number(c.Result.C) + "."))
		if c.Input.AeroTable != "manual" {
			b.WriteString(snowWordParagraph("Таблица " + c.Input.AeroTable + " СП 20.13330.2016, зона " + c.Input.AeroZone + "."))
		}
		if full {
			if c.Input.PulseMode != "mean" {
				b.WriteString(snowWordParagraph("Размеры для корреляции: ρ=" + wind696Number(c.Input.Rho) + " м, χ=" + wind696Number(c.Input.Chi) + " м; ν=" + wind696Number(c.Result.Nu) + "."))
			}
			b.WriteString(wind696Heights(c))
			b.WriteString(wind696Substitution(c))
		}
		if e := wind696Result(&b, c, "Давление на расчётную поверхность", imageNum, rel, entries); e != nil {
			return "", e
		}
		return snow68NumberBody(b.String()), nil
	}
	substituted := false
	for j, v := range c.Variants {
		section := fmt.Sprintf("%s.%d", root, j+1)
		b.WriteString(snowWordHeading(section + ". " + v.Name))
		if v.ID != "W" {
			application := "Зоны стен данного направления действуют совместно."
			if c.Input.RoofRise >= 0 {
				application = "Зоны стен и соответствующего варианта кровли данного направления действуют совместно."
			}
			b.WriteString(snowWordParagraph("Размер поперёк ветра d=" + wind696Number(v.AcrossM) + " м; размер вдоль ветра " + wind696Number(v.AlongM) + " м. " + application + " Противоположное направление получают зеркальным расположением зон; два направления рассматривают раздельно."))
			if full {
				b.WriteString(wind697HeightCondition(c.Input, v.AcrossM))
				b.WriteString(wind06910ZoneGeometry(c.Input, v))
			}
		} else {
			b.WriteString(snowWordParagraph("Ветер направлен перпендикулярно стене. Зоны A–D (при наличии) действуют совместно."))
			if full {
				b.WriteString(snowWordParagraph("Границы зон от края стены определяем по схеме В.1.1: 0,3h; 2,3h; 6,3h, в пределах фактической длины стены."))
			}
		}
		if imageNum != nil {
			photo, e := windWordAddFigure(v, false, "", imageNum, rel, entries)
			if e != nil {
				return "", e
			}
			b.WriteString(photo)
		}
		alts := []string{}
		seen := map[string]bool{}
		for _, z := range v.Zones {
			if z.Surface == "roof" && !seen[z.Alternative] {
				seen[z.Alternative] = true
				alts = append(alts, z.Alternative)
			}
		}
		if len(alts) > 0 && imageNum != nil {
			photo, e := windWordAddFigure(v, true, alts[0], imageNum, rel, entries)
			if e != nil {
				return "", e
			}
			b.WriteString(photo)
		}
		b.WriteString(snowWordHeading(section + ".1. Результаты для стен"))
		b.WriteString(wind696Coefficients(v, false, "", c.Input.PulseMode != "mean", full))
		if full {
			var tallest *WindCalculation
			for j := range v.Zones {
				z := &v.Zones[j]
				if z.Surface != "roof" && (tallest == nil || z.Calculation.Input.Z > tallest.Input.Z) {
					tallest = &z.Calculation
				}
			}
			if tallest != nil {
				b.WriteString(wind696Heights(*tallest))
			}
			if !substituted {
				for _, z := range v.Zones {
					if z.Surface != "roof" && z.Calculation.Result.C != 0 {
						b.WriteString(wind696Substitution(z.Calculation))
						substituted = true
						break
					}
				}
			}
		}
		for _, z := range v.Zones {
			if z.Surface != "roof" {
				if e := wind696Result(&b, z.Calculation, windWordZoneTitle(z), imageNum, rel, entries); e != nil {
					return "", e
				}
			}
		}
		if len(alts) > 0 {
			b.WriteString(snowWordHeading(section + ".2. Результаты для кровли"))
			if full {
				for _, z := range v.Zones {
					if z.Surface == "roof" {
						r := z.Calculation.Result
						b.WriteString(snowWordParagraph("Для всех кровельных зон данного направления: zₑ=" + wind696Number(r.Ze) + " м, k=" + wind696Number(r.K) + "."))
						if c.Input.PulseMode != "mean" {
							b.WriteString(snowWordParagraph("Коэффициент пульсаций ζ=" + wind696Number(r.Zeta) + "."))
						}
						// Roof uses the upper equivalent height already included
						// in the common wall coefficient table.
						break
					}
				}
			}
			if len(alts) > 1 {
				b.WriteString(snowWordParagraph("Знаковые варианты кровельной нагрузки самостоятельны. Каждый прикладывается совместно со стеновыми зонами данного направления; значения разных вариантов не суммируются."))
			}
			for k, alt := range alts {
				if len(alts) > 1 {
					b.WriteString(snowWordHeading(fmt.Sprintf("%s.2.%d. Знаковый вариант %s по таблице В.3а", section, k+1, alt)))
				}
				for _, z := range v.Zones {
					if z.Surface == "roof" && z.Alternative == alt && z.Calculation.Input.RoofBoundaryDeg != nil {
						b.WriteString(snowWordParagraph("Дополнительное загружение: фактический угол " + windWordFmt(z.Calculation.Input.RoofPitchDeg, 1) + "°, коэффициенты cₑ определены для граничного угла " + windWordFmt(*z.Calculation.Input.RoofBoundaryDeg, 1) + "°. Рекомендуется проверить это загружение совместно со стеновыми зонами; фактическая геометрия сохранена."))
						break
					}
				}
				b.WriteString(wind696Coefficients(v, true, alt, c.Input.PulseMode != "mean", full))
				b.WriteString(wind698RoofResults(v, alt))
			}
		}
	}
	return snow68NumberBody(b.String()), nil
}

var windExprNameRx = regexp.MustCompile(`[A-Za-z_][A-Za-z_0-9]*`)

func windExcelExpr(db *windDB, id string, vars map[string]string) (string, error) {
	f, ok := db.Formulas[id]
	if !ok {
		return "", fmt.Errorf("Нет формулы %s", id)
	}
	errText := ""
	expr := windExprNameRx.ReplaceAllStringFunc(f.Expression, func(id string) string {
		if id == "sqrt" {
			return "SQRT"
		}
		if id == "pi" {
			return "PI()"
		}
		val, ok := vars[id]
		if !ok {
			errText = id
			return id
		}
		return "(" + val + ")"
	})
	if errText != "" {
		return "", fmt.Errorf("Выражение %s: неизвестная переменная %s", id, errText)
	}
	return "=" + strings.ReplaceAll(expr, "**", "^"), nil
}
func windExcelTables(entries map[string]string, db *windDB) error {
	keys := []string{"11.1", "11.2", "11.3", "11.4", "11.5"}
	for _, key := range keys {
		table := db.Tables[key]
		var rows strings.Builder
		rows.WriteString(tempExcelRow(1, "На этом листе приведены нормативные данные СП 20.13330.2016, таблица "+key))
		rows.WriteString(tempExcelRow(2, table.Columns...))
		for k, row := range table.Rows {
			vals := make([]string, len(row))
			for i, x := range row {
				vals[i] = fmt.Sprint(x)
			}
			rows.WriteString(tempExcelRow(k+3, vals...))
		}
		if _, e := snowExcelSheet(entries, "Ветер "+key, rows.String(), false); e != nil {
			return e
		}
	}
	{
		t := db.Tables["11.6"]
		var rows strings.Builder
		rows.WriteString(tempExcelRow(1, "На этом листе приведены данные СП 20.13330.2016, таблица 11.6: коэффициент пространственной корреляции ν"))
		rows.WriteString(tempExcelRow(2, "Оси: ρ, χ, м"))
		headers := []string{"ρ / χ"}
		for _, v := range t.Arguments["chi_m"] {
			headers = append(headers, strconv.FormatFloat(v, 'f', -1, 64))
		}
		rows.WriteString(tempExcelRow(3, headers...))
		for i, r := range t.Values {
			v := []string{strconv.FormatFloat(t.Arguments["rho_m"][i], 'f', -1, 64)}
			for _, x := range r {
				v = append(v, strconv.FormatFloat(x, 'f', -1, 64))
			}
			rows.WriteString(tempExcelRow(i+4, v...))
		}
		if _, e := snowExcelSheet(entries, "Ветер 11.6", rows.String(), false); e != nil {
			return e
		}
	}
	for _, id := range []string{"В.1", "В.2"} {
		rows := []windRefRow{}
		for _, r := range db.Refs {
			if r.TableID == id && r.Condition == "" && r.ResultValue != "" {
				rows = append(rows, r)
			}
		}
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].SchemeID < rows[j].SchemeID })
		var out strings.Builder
		out.WriteString(tempExcelRow(1, "На этом листе приведены аэродинамические коэффициенты СП 20.13330.2016, таблица "+id))
		out.WriteString(tempExcelRow(2, "Зона", "Аэродинамический коэффициент"))
		for k, row := range rows {
			out.WriteString(tempExcelRow(3+k, row.SchemeID, row.ResultValue))
		}
		if _, e := snowExcelSheet(entries, "Ветер "+id, out.String(), false); e != nil {
			return e
		}
	}
	return windExcelRoofTables(entries, db)
}

// Export the exact normative source data for roof tables, including sign
// alternatives. Every cell comes from the checked JSON, not Go constants.
func windExcelRoofTables(entries map[string]string, db *windDB) error {
	low, high, ridge, _, _, err := db.roofTableAxisGroups()
	if err != nil {
		return err
	}
	for _, spec := range []struct {
		name, source string
		branch       int
		angles       []float64
		zones        []string
	}{
		{"Ветер В.3а 1", "В.3а", 1, low, []string{"F", "G", "H", "I", "J"}},
		{"Ветер В.3а 2", "В.3а", 2, high, []string{"F", "G", "H", "I", "J"}},
		{"Ветер В.3б", "В.3б", 1, ridge, []string{"F", "G", "H", "I"}},
	} {
		var out strings.Builder
		out.WriteString(tempExcelRow(1, "На этом листе приведены коэффициенты СП 20.13330.2016, таблица "+spec.source+", знаковая ветвь "+strconv.Itoa(spec.branch)))
		out.WriteString(tempExcelRow(2, "Источник", spec.source))
		out.WriteString(tempExcelRow(3, append([]string{"β, град"}, spec.zones...)...))
		for idx, beta := range spec.angles {
			row := []string{xnum(beta)}
			for _, zone := range spec.zones {
				c, e := db.roofCoefficient(spec.source, zone, beta, spec.branch)
				if e != nil {
					return fmt.Errorf("Таблица Excel %s: %w", spec.name, e)
				}
				row = append(row, xnum(c))
			}
			out.WriteString(tempExcelRow(idx+4, row...))
		}
		if _, e := snowExcelSheet(entries, spec.name, out.String(), false); e != nil {
			return e
		}
	}
	return nil
}

// Linear interpolation INSIDE one normative table/alternative. The angle and
// both c endpoints remain visible and editable in the normative XLSX sheet.
func windExcelRoofInterp(sheet string, last int, beta, zone string) string {
	axis := "'" + sheet + "'!$A$4:$A$" + strconv.Itoa(last)
	headers := "'" + sheet + "'!$B$3:$F$3"
	vals := "'" + sheet + "'!$B$4:$F$" + strconv.Itoa(last)
	if sheet == "Ветер В.3б" {
		headers = "'" + sheet + "'!$B$3:$E$3"
		vals = "'" + sheet + "'!$B$4:$E$" + strconv.Itoa(last)
	}
	col := "MATCH(" + zone + "," + headers + ",0)"
	i := "IF(" + beta + "<=INDEX(" + axis + ",1),1,IF(" + beta + ">=INDEX(" + axis + ",ROWS(" + axis + ")),ROWS(" + axis + ")-1,MATCH(" + beta + "," + axis + ",1)))"
	low := "INDEX(" + axis + "," + i + ")"
	high := "INDEX(" + axis + ",(" + i + ")+1)"
	loVal := "INDEX(" + vals + "," + i + "," + col + ")"
	hiVal := "INDEX(" + vals + ",(" + i + ")+1," + col + ")"
	return "(" + loVal + "+(" + beta + "-" + low + ")/(" + high + "-" + low + ")*(" + hiVal + "-" + loVal + "))"
}

// Derive ρ/χ from editable overall geometry and the normative V.4 geometry.
// These are Excel calculations: do NOT forward calculated Go zone dimensions.
func windExcelRoofCorrelation(in WindInput, ref func(int) string) (string, string, string) {
	B, L, H := ref(25), ref(24), ref(8)
	e := "MIN(" + L + ",2*" + H + ")"
	if in.RoofFlow == "CROSS" {
		e = "MIN(" + B + ",2*" + H + ")"
	}
	var rho, chi string
	if in.RoofFlow == "CROSS" {
		a := "MIN(0.1*B45," + L + "/2)"
		chi = a
		if in.AeroZone == "H" || in.AeroZone == "I" {
			chi = "MAX(0," + L + "/2-" + a + ")"
		}
		switch in.AeroZone {
		case "F":
			rho = "MIN(B45/4," + B + "/2)"
		case "G":
			rho = "MAX(0," + B + "-2*MIN(B45/4," + B + "/2))"
		default:
			rho = B
		}
	} else {
		a := "MIN(B45/10," + B + ")"
		b := "MIN(B45/2," + B + ")"
		switch in.AeroZone {
		case "F", "G":
			chi = a
		case "H":
			chi = "MAX(0," + b + "-" + a + ")"
		default:
			chi = "MAX(0," + B + "-" + b + ")"
		}
		switch in.AeroZone {
		case "F":
			rho = "MIN(B45/4," + L + "/2)"
		case "G":
			rho = "MAX(0," + L + "/2-MIN(B45/4," + L + "/2))"
		default:
			rho = L + "/2"
		}
	}
	return "=" + e, "=" + rho, "=" + chi
}

// Geometry is calculated AGAIN inside the workbook from accepted B, L, H.
// The normative patch topology (zone code) is the selected worksheet branch;
// widths and extents are never copied from calculated Go rectangles.
func wind064ZoneGeometry(i WindInput, ref func(int) string) (width, extent, count string) {
	L, B, H := ref(24), ref(25), ref(8)
	if i.Geometry == "free_wall" {
		a := "MIN(" + L + ",0.3*" + H + ")"
		b := "MIN(" + L + ",2.3*" + H + ")"
		c := "MIN(" + L + ",6.3*" + H + ")"
		switch i.AeroZone {
		case "A":
			width = "=" + a
		case "B":
			width = "=MAX(0," + b + "-" + a + ")"
		case "C":
			width = "=MAX(0," + c + "-" + b + ")"
		case "D":
			width = "=MAX(0," + L + "-" + c + ")"
		}
		return width, "", "=1"
	}
	if i.AeroTable != "В.3а" && i.AeroTable != "В.3б" {
		cross := "IF(" + ref(27) + "=\"Ветер поперёк конька\"," + B + "," + L + ")"
		along := "IF(" + ref(27) + "=\"Ветер поперёк конька\"," + L + "," + B + ")"
		e := "MIN(" + cross + ",2*" + H + ")"
		a := "MIN(" + along + "," + e + "/5)"
		b := "MIN(" + along + "," + e + ")"
		switch i.AeroZone {
		case "D", "E":
			return "=" + cross, "", "=1"
		case "A":
			extent = "=" + a
		case "B":
			extent = "=MAX(0," + b + "-" + a + ")"
		case "C":
			extent = "=MAX(0," + along + "-" + b + ")"
		}
		return "", extent, "=2"
	}
	// B45 contains the same independently determined e as used by Fig V.4.
	e, f, a := "B45", "", ""
	if i.RoofFlow == "CROSS" {
		f = "MIN(" + e + "/4," + B + "/2)"
		a = "MIN(" + e + "/10," + L + "/2)"
		switch i.AeroZone {
		case "F":
			width, extent, count = "="+f, "="+a, "=2"
		case "G":
			width, extent, count = "=MAX(0,"+B+"-2*"+f+")", "="+a, "=1"
		case "H":
			width, extent, count = "="+B, "=MAX(0,"+L+"/2-"+a+")", "=1"
		case "J":
			width, extent, count = "="+B, "=MAX(0,MIN("+L+","+L+"/2+"+e+"/10)-"+L+"/2)", "=1"
		case "I":
			width, extent, count = "="+B, "=MAX(0,"+L+"-MIN("+L+","+L+"/2+"+e+"/10))", "=1"
		}
	} else {
		f = "MIN(" + e + "/4," + L + "/2)"
		a = "MIN(" + e + "/10," + B + ")"
		b := "MIN(" + e + "/2," + B + ")"
		switch i.AeroZone {
		case "F":
			width, extent, count = "="+f, "="+a, "=2"
		case "G":
			width, extent, count = "=MAX(0,"+L+"/2-"+f+")", "="+a, "=2"
		case "H":
			width, extent, count = "="+L+"/2", "=MAX(0,"+b+"-"+a+")", "=2"
		case "I":
			width, extent, count = "="+L+"/2", "=MAX(0,"+B+"-"+b+")", "=2"
		}
	}
	return width, extent, count
}

func windExcelSingle(entries map[string]string, db *windDB, c WindCalculation, title string, index int) error {
	i := c.Input
	src := fmt.Sprintf("Ветер Исходные %d", index)
	dst := fmt.Sprintf("Ветер Расчёт %d", index)
	A := func(r int) string { return fmt.Sprintf("'%s'!B%d", src, r) }
	var b strings.Builder
	b.WriteString(tempExcelInputRow(1, "На этом листе вводятся исходные данные расчёта ветра. Изменения влияют на коэффициенты и нагрузки на расчётных листах."))
	b.WriteString(tempExcelInputRow(2, "Название", title))
	// Input sheet rows have stable addresses because the independent Excel
	// formulas reference them. A technical parameter that does not apply is
	// OMITTED (not printed as a zero or a development flag).
	direction := "Ветер вдоль конька"
	if i.RoofFlow == "CROSS" {
		direction = "Ветер поперёк конька"
	}
	if i.Geometry == "free_wall" {
		direction = "Ветер поперёк стенки"
	}
	geometry := "Здание с двускатной крышей"
	if i.Geometry == "free_wall" {
		geometry = "Отдельно стоящая стена"
	}
	pressureSource := "По ветровому району"
	if i.ManualW0 {
		pressureSource = "Заданное значение"
	}
	methodK := "По таблице 11.2"
	if i.KMode == "formula" {
		methodK = "По формуле (11.4)"
	}
	pulseName := "Не учитывать пульсацию"
	if i.PulseMode != "mean" {
		pulseName = "Упрощённый учёт пульсации"
	}
	unit := "кПа"
	if i.DisplayUnit == "kgf" {
		unit = "кгс/м²"
	}
	structName := ""
	if i.PulseMode != "mean" {
		switch i.StructuralType {
		case "steel":
			structName = "Стальное сооружение"
		case "mixed":
			structName = "Смешанное без сплошных ограждений или стеклянные конструкции"
		default:
			structName = "Железобетонное / каменное / стальной каркас со сплошными ограждениями"
		}
	}
	fields := map[int][]string{
		3:  {"Ветровой район", i.Region},
		4:  {"Источник базового давления", pressureSource},
		5:  {"Значение ветрового давления w₀, кПа", xnum(i.W0KPa)},
		6:  {"Тип местности", i.Terrain},
		7:  {"Тип сооружения", geometry},
		8:  {"Высота сооружения H, м", xnum(i.Height)},
		11: {"Источник аэродинамического коэффициента", i.AeroTable},
		12: {"Расчётная зона", i.AeroZone},
		14: {"Определение коэффициента изменения давления k", methodK},
		15: {"Учёт пульсации", pulseName},
		20: {"Коэффициент надёжности по нагрузке γf", xnum(i.Gamma)},
		21: {"Единица вывода результатов", unit},
		23: {"Шаг эпюры, м", xnum(i.ProfileStep)},
		24: {"Ширина здания L, м", xnum(i.RoofSpan)},
		25: {"Длина здания B, м", xnum(i.RoofLength)},
		27: {"Направление ветра", direction},
	}
	if i.Geometry == "free_wall" {
		fields[24] = []string{"Длина отдельно стоящей стены L, м", xnum(i.RoofSpan)}
		delete(fields, 25)
	} else {
		fields[9] = []string{"Поперечный размер здания относительно ветра, м", ""}
		fields[22] = []string{"Подъём двускатной крыши h, м", xnum(i.RoofRise)}
	}
	if i.AeroTable == "manual" {
		fields[11] = []string{"Источник аэродинамического коэффициента", "Заданное значение"}
		fields[13] = []string{"Аэродинамический коэффициент c", xnum(i.ManualC)}
	}
	if i.AeroTable == "В.3а" && i.RoofBranch != "" {
		fields[26] = []string{"Знаковый вариант кровельной нагрузки", i.RoofBranch}
	}
	if i.PulseMode != "mean" {
		if i.AeroTable != "В.3а" && i.AeroTable != "В.3б" {
			fields[16] = []string{"Размер зоны ρ для коэффициента корреляции, м", xnum(i.Rho)}
			fields[17] = []string{"Размер зоны χ для коэффициента корреляции, м", xnum(i.Chi)}
		}
		fields[19] = []string{"Логарифмический декремент колебаний δ (п. 11.1.10)", xnum(i.Delta)}
		fields[28] = []string{"Конструктивная система", structName}
	}
	for row := 3; row <= 28; row++ {
		if cell, found := fields[row]; found {
			if row == 9 { // cross-wind dimension derives from actual editable B/L
				b.WriteString(tempExcelRow(row, cell[0], "=IF(B27=\"Ветер поперёк конька\",B25,B24)"))
			} else {
				b.WriteString(tempExcelInputRow(row, cell...))
			}
		}
	}
	if _, e := snowExcelSheet(entries, src, b.String(), false); e != nil {
		return e
	}
	var rows strings.Builder
	add := func(r int, label, formula string) { rows.WriteString(tempExcelRow(r, label, formula)) }
	add(1, "На этом листе выполнен независимый расчёт по формулам и таблицам СП 20.13330.2016; исходные данные редактируются отдельно.", "")
	add(2, "Параметр", "Формула или результат")
	w0Multiplier := strings.TrimPrefix(db.Formulas["11.1.lookup_w0"].Expression, "lookup(11.1,wind_region).w0_kPa*")
	if _, e := strconv.ParseFloat(w0Multiplier, 64); e != nil {
		return fmt.Errorf("Не удалось разобрать нормативную конверсию w0: %w", e)
	}
	add(3, "w₀, кПа", fmt.Sprintf("=IF(%s=\"Заданное значение\",%s,VLOOKUP(%s,'Ветер 11.1'!$A$3:$B$10,2,FALSE))", A(4), A(5), A(3)))
	zeFormula := windExcelZeExpr(A(7), A(8), A(9), A(8))
	if i.AeroTable == "В.3а" || i.AeroTable == "В.3б" {
		zeFormula = "=" + A(8)
	}
	add(4, "Эквивалентная высота zₑ, м", zeFormula)
	kTable := "'Ветер 11.2'!$A$3:$A$13"
	kData := "'Ветер 11.2'!$A$3:$D$13"
	col := fmt.Sprintf("MATCH(%s,'Ветер 11.2'!$A$2:$D$2,0)", A(6))
	add(5, "Тип местности: номер столбца", "="+col)
	add(6, "Номер нижнего узла высоты", fmt.Sprintf("=IF(B4<=INDEX(%s,1),1,IF(B4>=INDEX(%s,ROWS(%s)),ROWS(%s)-1,MATCH(B4,%s,1)))", kTable, kTable, kTable, kTable, kTable))
	add(7, "Нижняя высота, м", fmt.Sprintf("=INDEX(%s,B6)", kTable))
	add(8, "Верхняя высота, м", fmt.Sprintf("=INDEX(%s,B6+1)", kTable))
	add(9, "k нижнего узла", fmt.Sprintf("=INDEX(%s,B6,B5)", kData))
	add(10, "k верхнего узла", fmt.Sprintf("=INDEX(%s,B6+1,B5)", kData))
	add(11, "k по табл.11.2", fmt.Sprintf("=IF(B4<=INDEX(%s,1),B9,B9+(B4-B7)/(B8-B7)*(B10-B9))", kTable))
	add(12, "α по табл.11.3", fmt.Sprintf("=INDEX('Ветер 11.3'!$B$3:$D$5,1,B5-1)"))
	add(13, "k₁₀ по табл.11.3", fmt.Sprintf("=INDEX('Ветер 11.3'!$B$3:$D$5,2,B5-1)"))
	kFormula, e := windExcelExpr(db, "11.4", map[string]string{"k10": "B13", "z_e": "B4", "alpha_terrain": "B12"})
	if e != nil {
		return e
	}
	add(14, "k по формуле (11.4)", kFormula)
	add(15, "Принятый коэффициент k", fmt.Sprintf("=IF(%s=\"По формуле (11.4)\",B14,B11)", A(14)))
	low, high, ridge, forkMin, forkMax, err := db.roofTableAxisGroups()
	if err != nil {
		return err
	}
	roof1 := windExcelRoofInterp("Ветер В.3а 1", len(low)+3, "B44", A(12))
	roof2 := windExcelRoofInterp("Ветер В.3а 2", len(high)+3, "B44", A(12))
	roofB := windExcelRoofInterp("Ветер В.3б", len(ridge)+3, "B44", A(12))
	axisRow := func(angle float64) (int, error) {
		for ix, b := range low {
			if b == angle {
				return 4 + ix, nil
			}
		}
		return 0, fmt.Errorf("Ветер В.3а: нет угла %.3f в основной ветви", angle)
	}
	rmin, err := axisRow(forkMin)
	if err != nil {
		return err
	}
	rmax, err := axisRow(forkMax)
	if err != nil {
		return err
	}
	t15 := fmt.Sprintf("'Ветер В.3а 1'!$A$%d", rmin)
	t30 := fmt.Sprintf("'Ветер В.3а 1'!$A$%d", rmax)
	roofA := fmt.Sprintf("IF(B44<%s,%s,IF(B44<=%s,IF(%s=2,%s,%s),%s))", t15, roof1, t30, A(26), roof2, roof1, roof2)
	add(16, "Аэродинамический коэффициент c", fmt.Sprintf("=IF(%s=\"Заданное значение\",%s,IF(%s=\"В.1\",VLOOKUP(%s,'Ветер В.1'!$A$3:$B$6,2,FALSE),IF(%s=\"В.2\",VLOOKUP(%s,'Ветер В.2'!$A$3:$B$7,2,FALSE),IF(%s=\"В.3а\",%s,%s))))", A(11), A(13), A(11), A(12), A(11), A(12), A(11), roofA, roofB))
	mean, e := windExcelExpr(db, "11.2", map[string]string{"w0": "B3*" + w0Multiplier, "k": "B15", "c_aerodynamic": "B16"})
	if e != nil {
		return e
	}
	add(17, "Средняя составляющая wₘ, Па", mean)
	// Only display and evaluate pulsation coefficients if the selected mode
	// actually includes formula (11.5). δ and f₁ are NOT used by (11.5).
	if i.PulseMode != "mean" {
		zData := "'Ветер 11.4'!$A$3:$D$13"
		add(18, "Коэффициент пульсации ветрового давления ζ", fmt.Sprintf("=IF(B4<=INDEX(%s,1,1),INDEX(%s,1,B5),INDEX(%s,B6,B5)+(B4-B7)/(B8-B7)*(INDEX(%s,B6+1,B5)-INDEX(%s,B6,B5)))", zData, zData, zData, zData, zData))
		add(19, "Корреляция пульсаций: таблица 11.6", "Билинейная интерполяция по размерам зоны")
		rhoRef, chiRef := A(16), A(17)
		if i.AeroTable == "В.3а" || i.AeroTable == "В.3б" {
			rhoRef, chiRef = "B46", "B47"
		}
		xAxis := "'Ветер 11.6'!$A$4:$A$10"
		yAxis := "'Ветер 11.6'!$B$3:$H$3"
		xy := "'Ветер 11.6'!$B$4:$H$10"
		add(21, "Нижний индекс ρ", fmt.Sprintf("=IF(%s<=INDEX(%s,1),1,IF(%s>=INDEX(%s,ROWS(%s)),ROWS(%s)-1,MATCH(%s,%s,1)))", rhoRef, xAxis, rhoRef, xAxis, xAxis, xAxis, rhoRef, xAxis))
		add(22, "Нижний индекс χ", fmt.Sprintf("=IF(%s<=INDEX(%s,1,1),1,IF(%s>=INDEX(%s,1,COLUMNS(%s)),COLUMNS(%s)-1,MATCH(%s,%s,1)))", chiRef, yAxis, chiRef, yAxis, yAxis, yAxis, chiRef, yAxis))
		add(23, "ρниж, м", fmt.Sprintf("=INDEX(%s,B21)", xAxis))
		add(24, "ρверх, м", fmt.Sprintf("=INDEX(%s,B21+1)", xAxis))
		add(25, "χниж, м", fmt.Sprintf("=INDEX(%s,1,B22)", yAxis))
		add(26, "χверх, м", fmt.Sprintf("=INDEX(%s,1,B22+1)", yAxis))
		add(27, "ν в нижней точке (ρ,χ)", fmt.Sprintf("=INDEX(%s,B21,B22)", xy))
		add(28, "ν при ρниж и χверх", fmt.Sprintf("=INDEX(%s,B21,B22+1)", xy))
		add(29, "ν при ρверх и χниж", fmt.Sprintf("=INDEX(%s,B21+1,B22)", xy))
		add(30, "ν в верхней точке (ρ,χ)", fmt.Sprintf("=INDEX(%s,B21+1,B22+1)", xy))
		add(31, "Коэффициент пространственной корреляции ν", fmt.Sprintf("=B27+(%s-B23)/(B24-B23)*(B29-B27)+(%s-B25)/(B26-B25)*((B28-B27)+(%s-B23)/(B24-B23)*(B30-B29-B28+B27))", rhoRef, chiRef, rhoRef))
	}
	pulseFormula := "=0" // without pulsation there is no ζ or ν calculation
	if i.PulseMode != "mean" {
		pulse5, e := windExcelExpr(db, "11.5", map[string]string{"w_m": "B17", "zeta": "B18", "v_corr": "B31"})
		if e != nil {
			return e
		}
		pulseFormula = pulse5
	}
	add(35, "Пульсационная составляющая wₚ, Па", pulseFormula)
	norm, e := windExcelExpr(db, "11.1", map[string]string{"w_m": "B17", "w_g": "B35"})
	if e != nil {
		return e
	}
	add(36, "Итого нормативная нагрузка w, Па", norm)
	add(37, "Итого расчётная нагрузка, Па", fmt.Sprintf("=B36*%s", A(20)))
	if i.AeroTable == "В.3а" || i.AeroTable == "В.3б" {
		add(44, "Уклон β двускатной крыши, град", fmt.Sprintf("=IF(%s>0,DEGREES(ATAN(2*%s/%s)),0)", A(24), A(22), A(24)))
	}
	eExpr, rhoExpr, chiExpr := windExcelRoofCorrelation(i, A)
	if i.AeroTable == "В.3а" || i.AeroTable == "В.3б" {
		add(45, "Характерный размер e для разбивки кровли по рисунку В.4, м", eExpr)
		if i.PulseMode != "mean" {
			add(46, "Размер ρ для пространственной корреляции пульсаций, м", rhoExpr)
			add(47, "Размер χ для пространственной корреляции пульсаций, м", chiExpr)
		}
	}
	widthExpr, extentExpr, countExpr := wind064ZoneGeometry(i, A)
	if widthExpr != "" {
		add(48, "Ширина зоны поперёк ветра, м", widthExpr)
	}
	if extentExpr != "" {
		add(49, "Протяжённость зоны вдоль ветра, м", extentExpr)
	}
	add(50, "Количество участков данной зоны", countExpr)
	if i.AeroTable == "В.3а" || i.AeroTable == "В.3б" {
		add(51, "Геометрия зон кровли", "Рисунок В.4 СП 20.13330.2016: ширина поперёк ветра, протяжённость вдоль ветра")
	} else {
		add(51, "Геометрия стеновых зон", "Линейные участки вдоль стены; поперечный размер стены задаётся её геометрией")
	}
	if _, e := snowExcelSheet(entries, dst, rows.String(), false); e != nil {
		return e
	}
	return nil
}
func boolNumber(b bool) int {
	if b {
		return 1
	}
	return 0
}
func windExcelAdd(entries map[string]string, calculations []WindCalculation, titles []string) error {
	calculations, titles = windExpandReports(calculations, titles)
	if len(calculations) == 0 {
		return nil
	}
	db, e := getWindDB()
	if e != nil {
		return e
	}
	for j, c := range calculations {
		if c.Result.DataSHA256 != db.SHA {
			return fmt.Errorf("Ветер №%d: сохранённый расчёт выполнен по другой версии базы; при экспорте независимого Excel требуется совпадение набора нормативных данных", j+1)
		}
	}
	if err := windExcelTables(entries, db); err != nil {
		return err
	}
	for j, c := range calculations {
		title := fmt.Sprintf("Ветровая нагрузка %d", j+1)
		if j < len(titles) {
			title = titles[j]
		}
		if e := windExcelSingle(entries, db, c, title, j+1); e != nil {
			return e
		}
		if len(c.Profile) > 0 {
			if e := windExcelEpure(entries, db, c, j+1); e != nil {
				return e
			}
		}
	}
	return nil
}

// For Excel geometry follows the same approved 11.1.5 and В.1.1 branches.
func windExcelZeExpr(geometry, h, d, z string) string {
	low := fmt.Sprintf("IF(%s<=%s,%s", h, d, h)
	mid := fmt.Sprintf("IF(%s<=2*%s,IF(%s>=%s-%s,%s,%s)", h, d, z, h, d, h, d)
	high := fmt.Sprintf("IF(%s>=%s-%s,%s,IF(%s<=%s,%s,%s))", z, h, d, h, z, d, d, z)
	building := low + "," + mid + "," + high + "))"
	return "=IF(" + geometry + "=\"Отдельно стоящая стена\"," + h + ",IF(" + geometry + "=\"tower\"," + z + "," + building + "))"
}

func lenRoofIntervals(in WindInput) int {
	zs, err := WindRoofProfileHeights(in.Height, in.RoofRise, in.ProfileStep)
	if err != nil || len(zs) < 2 {
		return 1
	}
	return len(zs) - 1
}

// Coordinates are derived from the editable source dimensions and user step.
// Structural row count is fixed at export (as in the other Ebala Excel
// reports), but changing H or the step changes the ordinate formulas.
func windExcelProfileHeight(in WindInput, z float64, ref func(int) string) string {
	H, d, step := ref(8), ref(9), ref(23)
	if in.AeroTable == "В.3а" || in.AeroTable == "В.3б" {
		if math.Abs(z-in.Height) < 1e-8 {
			return "=" + H
		}
		low := math.Max(0, in.Height-in.RoofRise)
		if math.Abs(z-low) < 1e-8 {
			return "=MAX(0," + H + "-" + ref(22) + ")"
		}
		span := in.Height - low
		if span <= 0 {
			return "=" + H
		}
		// Number of intervals recalculates from the independent Excel input
		// H, h, and step. The number of sheet rows is fixed at export.
		n := int(math.Round((z - low) / span * float64(lenRoofIntervals(in))))
		bottom := "MAX(0," + H + "-" + ref(22) + ")"
		actualHeight := "(" + H + "-" + bottom + ")"
		count := "MAX(5,ROUNDUP(" + actualHeight + "/" + step + ",0))"
		return fmt.Sprintf("=MIN(%s,%s+%s*%d/(%s))", H, bottom, actualHeight, n, count)
	}
	clamp := func(s string) string { return "=MIN(" + H + "," + s + ")" }
	if z == 0 {
		return "=0"
	}
	if z == in.Height {
		return "=" + H
	}
	if math.Abs(z-5) < 1e-10 {
		return clamp("5")
	}
	if in.Geometry == "building" {
		upper := in.Height - in.Depth
		if upper > 0 && upper < in.Height {
			if z == upper {
				return clamp(H + "-" + d)
			}
			if z == math.Nextafter(upper, 0) {
				return "=MAX(0," + H + "-" + d + "-0.00000001)"
			}
		}
		if in.Depth > 0 && in.Depth < in.Height && z == in.Depth {
			return clamp(d)
		}
	}
	if in.ProfileStep == 0 {
		if z > 5 {
			n := math.Round((z - 5) / 2.5)
			if math.Abs(z-(5+n*2.5)) < 1e-8 {
				return clamp(fmt.Sprintf("5+2.5*%.0f", n))
			}
		}
	} else {
		base := 0.0
		if z > 5 {
			base = 5
		}
		n := math.Round((z - base) / in.ProfileStep)
		if math.Abs(z-(base+n*in.ProfileStep)) < 1e-8 {
			if base == 0 {
				return clamp(fmt.Sprintf("MIN(5,%s*%.0f)", step, n))
			}
			return clamp(fmt.Sprintf("5+%s*%.0f", step, n))
		}
	}
	// A final deterministic fallback for any additional geometry/normative
	// grid point: keep it height-linked, never a pressure value from Go.
	return clamp(fmt.Sprintf("%.17g", z))
}

// A full, independently recalculating profile. Each elevation has its own
// table interpolation, normative load and design load formulas.
func windExcelEpure(entries map[string]string, db *windDB, c WindCalculation, index int) error {
	src := fmt.Sprintf("Ветер Исходные %d", index)
	calc := fmt.Sprintf("Ветер Расчёт %d", index)
	srcRef := func(row int) string { return fmt.Sprintf("'%s'!$B$%d", src, row) }
	calcRef := func(row int) string { return fmt.Sprintf("'%s'!$B$%d", calc, row) }
	var out strings.Builder
	out.WriteString(tempExcelRow(1, "На этом листе приведена эпюра ветровой нагрузки: все ординаты рассчитываются формулами Excel по исходным и нормативным данным."))
	out.WriteString(tempExcelRow(2, "z, м", "zₑ, м", "k(zₑ)", "ζ(zₑ)", "wₘ, Па", "wₚ, Па", "wн, Па", "wр, Па", "wн, выбранная единица", "wр, выбранная единица"))
	kData := "'Ветер 11.2'!$A$3:$D$13"
	kAxis := "'Ветер 11.2'!$A$3:$A$13"
	zData := "'Ветер 11.4'!$A$3:$D$13"
	zAxis := "'Ветер 11.4'!$A$3:$A$13"
	col := "MATCH(" + srcRef(6) + ",'Ветер 11.2'!$A$2:$D$2,0)"
	for j, point := range c.Profile {
		r := j + 3
		a := fmt.Sprintf("A%d", r)
		b := fmt.Sprintf("B%d", r)
		k := fmt.Sprintf("C%d", r)
		zeta := fmt.Sprintf("D%d", r)
		mean := fmt.Sprintf("E%d", r)
		pulse := fmt.Sprintf("F%d", r)
		norm := fmt.Sprintf("G%d", r)
		hExpr := windExcelProfileHeight(c.Input, point.Z, srcRef)
		ze := windExcelZeExpr(srcRef(7), srcRef(8), srcRef(9), a)
		if c.Input.AeroTable == "В.3а" || c.Input.AeroTable == "В.3б" {
			ze = "=" + calcRef(4)
		}
		interp := func(axis, data string) string {
			idx := "IF(" + b + "<=INDEX(" + axis + ",1),1,IF(" + b + ">=INDEX(" + axis + ",ROWS(" + axis + ")),ROWS(" + axis + ")-1,MATCH(" + b + "," + axis + ",1)))"
			lo := "INDEX(" + axis + "," + idx + ")"
			hi := "INDEX(" + axis + ",(" + idx + ")+1)"
			v0 := "INDEX(" + data + "," + idx + "," + col + ")"
			v1 := "INDEX(" + data + ",(" + idx + ")+1," + col + ")"
			return "=IF(" + b + "<=INDEX(" + axis + ",1)," + v0 + "," + v0 + "+(" + b + "-" + lo + ")/(" + hi + "-" + lo + ")*(" + v1 + "-" + v0 + "))"
		}
		// Interpolation strings use source column names. No intermediate value
		// from the Go profile is written into normative-load Excel cells.
		kv := interp(kAxis, kData)
		zv := ""
		if c.Input.PulseMode != "mean" {
			zv = interp(zAxis, zData)
		}
		m, e := windExcelExpr(db, "11.2", map[string]string{"w0": "(" + calcRef(3) + "*1000)", "k": k, "c_aerodynamic": calcRef(16)})
		if e != nil {
			return e
		}
		pp, e := windExcelExpr(db, "11.5", map[string]string{"w_m": mean, "zeta": zeta, "v_corr": calcRef(31)})
		if e != nil {
			return e
		}
		if c.Input.PulseMode == "mean" {
			pp = "=0"
		}
		nn, e := windExcelExpr(db, "11.1", map[string]string{"w_m": mean, "w_g": pulse})
		if e != nil {
			return e
		}
		design := "=" + norm + "*" + srcRef(20)
		normOut := fmt.Sprintf("=IF(%s=\"кгс/м²\",G%d*%.12g,G%d/1000)", srcRef(21), r, kgfPerKN/1000, r)
		designOut := fmt.Sprintf("=IF(%s=\"кгс/м²\",H%d*%.12g,H%d/1000)", srcRef(21), r, kgfPerKN/1000, r)
		out.WriteString(tempExcelRow(r, hExpr, ze, kv, zv, m, pp, nn, design, normOut, designOut))
	}
	_, e := snowExcelSheet(entries, fmt.Sprintf("Ветер Эпюра %d", index), out.String(), false)
	return e
}

// The normative tables are used here only for explaining the saved values.
// A saved result is never replaced with a newly evaluated one.
