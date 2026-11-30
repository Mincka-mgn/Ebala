package main

import (
	"fmt"
	"math"
	"strings"
)

// Load precision is a presentation rule only. Keep coefficients and
// coordinates independently precise, and never round the calculated model.
func snowWordLoad(v float64) string { return decimalInput(v, 2) }

func snowWordParapetRows(s SnowCalc, c SnowCase) ([][]string, []string, []int) {
	s = snowCaseCalc(s, c)
	headers := []string{"x1, м", "x2, м", "μ", "Sн, кПа", "Sр, кПа"}
	if s.Shape == "vault" || s.Shape == "multi_vault" {
		headers[0], headers[1] = "Начало x1, м", "Конец x2, м"
	}
	widths := []int{1450, 1450, 1800, 2400, 2400}
	if s.ReducedApplicable() {
		headers = append(headers, "Sпониж, кПа")
		widths = []int{1150, 1150, 1450, 1800, 1800, 2150}
	}
	rows := [][]string{}
	intervals := make([]SnowInterval, 0, len(c.Intervals))
	for _, v := range c.Intervals {
		if len(intervals) > 0 {
			prev := &intervals[len(intervals)-1]
			if prev.X2 == v.X1 && prev.Mu == prev.endMu() && v.Mu == v.endMu() && prev.Mu == v.Mu {
				prev.X2 = v.X2
				continue
			}
		}
		intervals = append(intervals, v)
	}
	for _, v := range intervals {
		mu := snowIntervalText(v, func(m float64) string { return decimalInput(m, 4) })
		norm := snowIntervalText(v, func(m float64) string { return snowWordLoad(s.Q(m)) })
		design := snowIntervalText(v, func(m float64) string { return snowWordLoad(s.QDesign(m)) })
		row := []string{decimalInput(v.X1, 3), decimalInput(v.X2, 3), mu, norm, design}
		if s.ReducedApplicable() {
			row = append(row, snowIntervalText(v, func(m float64) string { return snowWordLoad(s.QReduced(m)) }))
		}
		rows = append(rows, row)
	}
	return rows, headers, widths
}

// Check whether the saved case matches the current method before describing
// a derivation. Old saved cases must not be silently recalculated or supplied
// with a new explanation that contradicts their stored ordinates.
func snowParapetWordCurrent(s SnowCalc, c SnowCase) bool {
	close := func(a, b float64) bool { return math.Abs(a-b) <= 1e-9 }
	for _, v := range snowParapetCases(s) {
		if v.Title != c.Title || len(v.Intervals) != len(c.Intervals) {
			continue
		}
		ok := true
		for i, a := range v.Intervals {
			b := c.Intervals[i]
			if !close(a.X1, b.X1) || !close(a.X2, b.X2) || !close(a.Mu, b.Mu) || !close(a.endMu(), b.endMu()) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

func snowParapetWordTrace(s SnowCalc, c SnowCase) []string {
	d := func(v float64) string { return decimalInput(v, 4) }
	l, h, sg := s.Span, s.H, s.Ground
	if !snowParapetWordCurrent(s, c) {
		out := []string{"Приведены сохранённые результаты. Для расчётного обоснования по текущей методике требуется повторный расчёт."}
		if c.Note != "" {
			out = append(out, c.Note)
		}
		return out
	}
	if strings.Contains(c.Title, "Основная нагрузка") {
		return []string{"Равномерное загружение: μ = 1 (Б.13, рисунок Б.16)."}
	}
	if snowParapetLocalCase(s, c) {
		peak := math.Min(3, 2*h/sg)
		b := 2 * h
		out := []string{
			fmt.Sprintf("Б.13(б), рисунок Б.16: h = %s м > Sg/2 = %s м; местная нагрузка учитывается.", d(h), d(sg/2)),
			fmt.Sprintf("μmax = min(2h/Sg; 3) = min(2 × %s / %s; 3) = %s.", d(h), snowWordLoad(sg), d(peak)),
			fmt.Sprintf("b = 2h = 2 × %s = %s м.", d(h), d(b)),
			fmt.Sprintf("На 0 ≤ x ≤ min(b; L): μ(x) = μmax + (1 − μmax) × x/b = %s + (1 − %s) × x/%s.", d(peak), d(peak), d(b)),
		}
		if b < l {
			out = append(out, "За пределами мешка μ = 1.")
		} else if b > l {
			out = append(out, fmt.Sprintf("Мешок усечён краем покрытия при x = L = %s м; ордината не принудительно приравнивается к 1.", d(l)))
		}
		return out
	}
	p := snowParapetB8(s)
	ref := 2 * h / sg
	hEff := math.Min(h, 8)
	limit := 4 + 2*math.Min(1, math.Max(0, (l-48)/24))
	out := []string{
		fmt.Sprintf("Б.13(в): α = %s° < 15°; L = %s м, h = %s м. В принятой методике дополнительная схема рассматривается при L > 24 м или h > 1,2 м независимо от h/Sg. Примечание 3 к Б.8 для двух смежных покрытий к парапету не применяется.", d(s.Angle), d(l), d(h)),
		"Б.8(б, в): верхнее покрытие отсутствует, m1 = 0; длина снегопереноса l2′ = L (ограничение 3B для кровли без парапета не используется).",
	}
	if s.Width < 21 {
		out = append(out, fmt.Sprintf("m2 = max(0,1; 0,5 × √(B/21) × (1 − α/35)) = %s (B = %s м).", d(p.m2), d(s.Width)))
	} else {
		out = append(out, "При B ≥ 21 м для плоского покрытия m2 = 0,4.")
	}
	out = append(out, fmt.Sprintf("По (Б.5): hэфф = min(h; 8) = %s м; μ без ограничений = 1 + m2 × L/hэфф = 1 + %s × %s/%s = %s.", d(hEff), d(p.m2), d(l), d(hEff), d(p.raw)),
		fmt.Sprintf("Сравнение с 2h/Sg = %s.", d(ref)))
	switch p.widthMethod {
	case "nonpositive":
		out = append(out, fmt.Sprintf("По (Б.6): D = 2h/Sg − 1 + 2m2 = %s ≤ 0. При μmax > 1 принято b = bпред = min(5h; 16) = %s м. При D = 0 — предельный переход, при D < 0 — согласованное инженерное продолжение.", d(p.denominator), d(p.width)))
	case "capped":
		out = append(out, fmt.Sprintf("По (Б.6): N = 2h(μ* − 1 + 2m2), D = 2h/Sg − 1 + 2m2 = %s; bпред = min(5h; 16) = %s м. N ≥ D × bпред, поэтому b = %s м без деления на D.", d(p.denominator), d(p.widthLimit), d(p.width)))
	case "quotient":
		out = append(out, fmt.Sprintf("По (Б.6): b = 2h × (μ* − 1 + 2m2)/(2h/Sg − 1 + 2m2) = %s м; D = %s > 0, N < D × bпред = D × %s.", d(p.width), d(p.denominator), d(p.widthLimit)))
	default:
		out = append(out, fmt.Sprintf("b = min(2h; 16); b = %s м.", d(p.width)))
	}
	out = append(out, fmt.Sprintf("Предел по длине снегопереноса = %s. В принятой трактовке Б.13(в) специальный предел 3h/Sg = %s заменяет общий предел 2h/Sg. μmax = min(%s; %s; %s) = %s.", d(limit), d(3*h/sg), d(p.raw), d(3*h/sg), d(limit), d(p.peak)))
	switch {
	case p.width >= l:
		out = append(out, fmt.Sprintf("b ≥ L: μ1 = 1 − 2m2 = %s; линейная эпюра усечена краем покрытия, если b > L.", d(p.background)))
	case p.raw <= ref:
		out = append(out, fmt.Sprintf("b < L, μ по (Б.5) ≤ 2h/Sg: μ1 = 1 − m2 × L/(L − h) = %s.", d(p.background)))
	default:
		out = append(out, fmt.Sprintf("b < L, μ по (Б.5) > 2h/Sg: μ1 = max(0,2; (L − 0,5μmax b)/(L − 0,5b)) = %s.", d(p.background)))
	}
	out = append(out, fmt.Sprintf("В пределах мешка μ(x) = %s + (%s − %s) × x/%s; за его пределами μ = %s.", d(p.peak), d(p.background), d(p.peak), d(p.width), d(p.background)))
	return out
}

func snowParapetWordAppend(s SnowCalc, imageCount *int, rel *strings.Builder, entries map[string]string, mode wordReportMode) (string, error) {
	if len(s.Cases) == 0 {
		return "", fmt.Errorf("отсутствуют снеговые загружения")
	}
	var b strings.Builder
	brief := mode == wordReportBrief
	heading := func(t string) { b.WriteString(snowWordHeading(t)) }
	para := func(t string) { b.WriteString(snowWordParagraph(t)) }
	if warning := snowLargeRoofWarning(s); warning != "" {
		para(warning)
	}
	table := func(headers []string, rows [][]string, widths []int) {
		b.WriteString(snowWordTable("", headers, rows, widths))
	}
	picture := func(data []byte, geometry, keepNext bool) {
		*imageCount++
		id := *imageCount
		entries[fmt.Sprintf("word/media/snow_%d.png", id)] = string(data)
		fmt.Fprintf(rel, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/snow_%d.png"/>`, id, id)
		if geometry {
			b.WriteString(snowWordGeometryPicture(id, data))
			return
		}
		xml := tempWordImageInline(id, 1400, 470)
		if keepNext {
			xml = strings.Replace(xml, "<w:p>", `<w:p><w:pPr><w:keepNext/><w:keepLines/></w:pPr>`, 1)
		}
		b.WriteString(xml)
	}
	heading("1. Общие положения")
	para("Плоское покрытие с парапетом")
	heading("2. Исходные данные")
	rows := [][]string{
		{"Размер вдоль снегопереноса L, м", decimalInput(s.Span, 3)},
		{"Размер поперёк снегопереноса B, м", decimalInput(s.Width, 3)},
		{"Высота парапета h, м", decimalInput(s.H, 3)},
		{"Снеговой район", s.SiteLabel()},
		{"Sg, кПа", snowWordLoad(s.Ground)},
		{"ce / ct / γf", decimalInput(s.CE, 3) + " / " + decimalInput(s.CT, 3) + " / " + decimalInput(s.Gamma, 3)},
	}
	if s.JanuarySet {
		rows = append(rows, []string{"Средняя температура января, °C", decimalInput(s.JanuaryTemp, 2)})
	}
	if !s.ReducedApplicable() {
		rows = append(rows, []string{"Пониженная нормативная нагрузка", "Не определяется"})
	}
	table([]string{"Параметр", "Значение"}, rows, []int{5750, 3750})
	heading("2.1. Геометрия покрытия")
	roof, err := snowWordInputGeometrySingle(s)
	if err != nil {
		return "", err
	}
	picture(roof, true, false)
	views := snowDisplayViews(s)
	if !brief {
		heading("3. Методика расчёта")
		para("СП 20.13330.2016, раздел 10, приложение Б. Sg — нормативный вес снегового покрова (таблица 10.1); в приложении Б S0 = Sg (примечание 2 к п. 10.4).")
		para(fmt.Sprintf("ce = %s: уменьшение за счёт сноса в принятой модели парапета не учитывается (пп. 10.6–10.9). ct = %s: плоское покрытие, условия снижения по п. 10.10 не выполнены. γf = %s (п. 10.12).", decimalInput(s.CE, 3), decimalInput(s.CT, 3), decimalInput(s.Gamma, 3)))
		if s.JanuarySet {
			para("Источник температуры января: " + snowClimateOrigin(s) + ".")
		}
		para(fmt.Sprintf("Sн = μ × ce × ct × Sg = μ × %s × %s × %s кПа (п. 10.1); Sр = γf × Sн = %s × Sн.", decimalInput(s.CE, 3), decimalInput(s.CT, 3), snowWordLoad(s.Ground), decimalInput(s.Gamma, 3)))
		if s.ReducedApplicable() {
			para(fmt.Sprintf("Sпониж = 0,5 × μ × Sg = 0,5 × μ × %s кПа (п. 10.11).", snowWordLoad(s.Ground)))
		} else {
			para(snowJanuaryReductionReason(s))
		}
		for _, line := range snowParapetApplicabilityTrace(s) {
			para(line)
		}
		for _, line := range snowParapetMethodNotes() {
			para(line)
		}
	}
	resultSection := snowWordResultSection0673(mode)
	heading(resultSection + ". Результаты расчёта")
	para(fmt.Sprintf("Число вариантов снегового загружения: %d.", len(views)))
	para("Нагрузки отнесены к горизонтальной проекции. Варианты независимые; между собой не суммируются. Определяющий вариант устанавливается по результатам расчёта конструкций.")
	if status := snowParapetStatus(s); status != "" {
		para(status)
	}
	for _, section := range snowWordViews0673(s, views, resultSection) {
		view := section.View
		c := view.Cases[0]
		heading(section.Number + ". " + view.Title)
		if !brief {
			para("Нормативное основание: " + snowNormReference(c.Source) + ".")
			for _, line := range snowParapetWordTrace(s, c) {
				para(line)
			}
			mu := s.MaxMu(c)
			para(fmt.Sprintf("Максимум на покрытии: μ = %s; Sн = %s кПа; Sр = %s кПа.", decimalInput(mu, 4), snowWordLoad(s.Q(mu)), snowWordLoad(s.QDesign(mu))))
		} else if !snowParapetWordCurrent(s, c) {
			para("Сохранённый расчёт; для актуализации методики требуется повторный расчёт.")
		}
		img, e := snowImage(s, c)
		if e != nil {
			return "", e
		}
		picture(img, false, true)
		values, headers, widths := snowWordParapetRows(s, c)
		table(headers, values, widths)
	}
	para("x отсчитывается от парапета; два значения через стрелку — линейное изменение от x1 до x2.")
	return b.String(), nil
}

func snowParapetApplicabilityTrace(s SnowCalc) []string {
	d := func(v float64) string { return decimalInput(v, 8) }
	h, sg, l := s.H, s.Ground, s.Span
	cmp := "≤"
	reason := "не учитывается"
	if h > sg/2 {
		cmp = ">"
		reason = "учитывается"
	}
	out := []string{fmt.Sprintf("Б.13(б): h = %s м %s Sg/2 = %s/2 = %s м; обычный снеговой мешок %s.", d(h), cmp, d(sg), d(sg/2), reason)}
	lc, hc := "≤", "≤"
	if l > 24 {
		lc = ">"
	}
	if h > 1.2 {
		hc = ">"
	}
	out = append(out, fmt.Sprintf("Б.13(в): L = %s м %s 24 м; h = %s м %s 1,2 м; hкр = Sg/3 = %s/3 = %s м.", d(l), lc, d(h), hc, d(sg), d(sg/3)))
	if !snowParapetExtraApplicable(s) {
		if s.Angle >= 15 {
			out = append(out, "Дополнительная схема не применяется: α ≥ 15°.")
		} else {
			out = append(out, "Дополнительная схема не применяется: не выполнено ни одно из условий L > 24 м или h > 1,2 м.")
		}
		return out
	}
	p := snowParapetB8(s)
	if num(p.raw) && num(p.peak) && p.raw > 0 {
		limit := 4 + 2*math.Min(1, math.Max(0, (l-48)/24))
		out = append(out, fmt.Sprintf("μ* = 1 + %s × %s/min(%s; 8) = %s; μmax = min(μ*; 3h/Sg; M) = min(%s; %s; %s) = %s.", d(p.m2), d(l), d(h), d(p.raw), d(p.raw), d(3*(h/sg)), d(limit), d(p.peak)))
	}
	if p.issue != "" {
		out = append(out, "Дополнительный мешок не учитывается по согласованной инженерной трактовке: "+p.issue+" Формулы не дают допустимой эпюры.")
	} else if p.noDrift {
		out = append(out, "Максимальный коэффициент формы по Б.13, в), не превышает 1,0. Местная повышенная снеговая нагрузка у парапета относительно равномерного загружения отсутствует. Дополнительный мешок не учитывается.")
	} else {
		out = append(out, "Максимальный коэффициент формы превышает 1,0; дополнительный снеговой мешок учитывается.")
	}
	return out
}
