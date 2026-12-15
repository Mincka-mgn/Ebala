package main

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"
)

const snow692Rounding = "Расчёт ведём без промежуточного округления. Численные подстановки, результаты и таблицы приведены до трёх знаков после запятой, углы — до 0,1°."

func snow692GroundRows(s SnowCalc) [][]string {
	values := map[string]float64{"I": .5, "II": 1, "III": 1.5, "IV": 2, "V": 2.5, "VI": 3, "VII": 3.5, "VIII": 4}
	reg := strings.ToUpper(strings.TrimSpace(s.Region))
	v, ok := values[reg]
	var rows [][]string
	if ok {
		rows = append(rows, []string{"Районное значение Sg по таблице 10.1 СП, кПа", snowWordLoad(v)})
	}
	source := "Источник фактического значения в сохранённых данных не указан."
	if s.GroundLocal {
		source = "Фактическое значение Sg принято для расчёта."
	} else if ok && v == s.Ground {
		source = "Соответствует районному значению по таблице 10.1 СП."
	} else if ok {
		source = "Фактическое значение отличается от районного; конкретное основание переопределения не сохранено."
	}
	if !s.GroundLocal {
		rows = append(rows, []string{"Основание значения Sg", source})
	}
	return rows
}

func snow692StepRow(steps []float64) [][]string {
	if len(steps) == 0 {
		return nil
	}
	a := []string{}
	total := 0.
	for _, x := range steps {
		a = append(a, word68Number(x, 3))
		total += x
	}
	return [][]string{{"Продольные шаги, м", strings.Join(a, "; ")}, {"Сумма продольных шагов, м", word68Number(total, 3)}}
}

// All groups of equal input coefficients share one load conversion table.
// Values are selected from the actual stored cases, not recalculated shapes.
type snow692Factors struct {
	ground, ce, ct, gamma float64
	reduced               bool
}
type snow692Group struct {
	key   snow692Factors
	calc  SnowCalc
	mus   []float64
	sides int
}

func snow692LoadValues(c SnowCase) []float64 {
	var vals []float64
	add := func(v float64) {
		for _, a := range vals {
			if a == v {
				return
			}
		}
		vals = append(vals, v)
	}
	if len(c.Polar) > 0 {
		max := 0.
		min := math.Inf(1)
		for _, q := range c.Polar {
			max = math.Max(max, q.Mu)
			min = math.Min(min, q.Mu)
		}
		add(max)
		if !math.IsInf(min, 1) {
			add(min)
		}
		for _, q := range c.Polar {
			if q.Mu == 0 {
				add(0)
				break
			}
		}
	} else if len(c.PlanRegions) > 0 {
		max := 0.
		for _, q := range c.PlanRegions {
			add(q.Mu)
			add(q.MuEnd)
			max = math.Max(max, math.Max(q.Mu, q.MuEnd))
		}
		add(max)
	} else {
		max := 0.
		for i, q := range c.Intervals {
			if q.Mu == q.endMu() {
				add(q.Mu)
			} else {
				// Characteristic ends, discontinuities and local extrema, not every interpolation node.
				if i == 0 || c.Intervals[i-1].endMu() != q.Mu || c.Intervals[i-1].Mu == c.Intervals[i-1].endMu() || (c.Intervals[i-1].endMu()-c.Intervals[i-1].Mu)*(q.endMu()-q.Mu) <= 0 {
					add(q.Mu)
				}
				if i+1 == len(c.Intervals) || c.Intervals[i+1].Mu != q.endMu() || c.Intervals[i+1].Mu == c.Intervals[i+1].endMu() || (c.Intervals[i+1].endMu()-c.Intervals[i+1].Mu)*(q.endMu()-q.Mu) <= 0 {
					add(q.endMu())
				}
			}
			max = math.Max(max, q.maxMu())
		}
		add(max)
	}
	return vals
}
func snow692LoadMethod(s SnowCalc, views []SnowLoadView) string {
	var groups []snow692Group
	for _, v := range views {
		for _, c := range v.Cases {
			local := snowCaseCalc(s, c)
			k := snow692Factors{local.Ground, local.CE, local.CT, local.Gamma, local.ReducedApplicable()}
			i := -1
			for j, g := range groups {
				if g.key == k {
					i = j
					break
				}
			}
			if i < 0 {
				i = len(groups)
				groups = append(groups, snow692Group{key: k, calc: local})
			}
			if s.RightRoof != nil && s.RightRoof.Shape != "none" {
				side := snowContextActive(s, c)
				if side == 1 {
					groups[i].sides |= 1
				} else if side == 2 {
					groups[i].sides |= 2
				} else {
					groups[i].sides |= 3
				}
			}
			for _, mu := range snow692LoadValues(c) {
				has := false
				for _, p := range groups[i].mus {
					if p == mu {
						has = true
						break
					}
				}
				if !has {
					groups[i].mus = append(groups[i].mus, mu)
				}
			}
		}
	}
	if len(groups) == 0 {
		return ""
	}
	var b strings.Builder
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(word68Math(t)) }
	n := func(v float64) string { return word68Number(v, 3) }
	t := func(v float64) string { return word68Number(v, 3) }
	b.WriteString(snowWordHeading("Переход от коэффициентов формы к нагрузкам"))

	p("По приведённым выше формулам определяем значения снеговых нагрузок.")
	exampleShown := false
	for _, g := range groups {
		z := g.calc
		sort.Float64s(g.mus)
		heads := []string{"μ (расчёт нагрузок)", "Sн, кПа", "Sр, кПа"}
		widths := []int{3300, 3100, 3100}
		if z.ReducedApplicable() {
			heads = append(heads, "Sпониж, кПа")
			widths = []int{2800, 2200, 2200, 2300}
		}
		rows := [][]string{}
		for _, mu := range g.mus {
			if mu != 0 && !exampleShown {
				exampleShown = true
				p("Пример определения нагрузок:")
				f(fmt.Sprintf("@s{S}{н}=%s·%s·%s·%s=%s кПа", n(mu), n(z.CE), n(z.CT), n(z.Ground), t(z.Q(mu))))
				f(fmt.Sprintf("@s{S}{р}=%s·%s=%s кПа", n(z.Gamma), n(z.Q(mu)), t(z.QDesign(mu))))
				if z.ReducedApplicable() {
					f(fmt.Sprintf("@s{S}{пониж}=0,5·%s·%s=%s кПа", n(mu), n(z.Ground), t(z.QReduced(mu))))
				}
			}
			row := []string{t(mu), t(z.Q(mu)), t(z.QDesign(mu))}
			if z.ReducedApplicable() {
				row = append(row, t(z.QReduced(mu)))
			}
			rows = append(rows, row)
		}
		if len(rows) > 0 {
			title := "Значения снеговых нагрузок"
			if len(groups) > 1 {
				switch g.sides {
				case 1:
					title += " для левого пролёта"
				case 2:
					title += " для правого пролёта"
				default:
					if s.Shape == "dome" || s.Shape == "cone" {
						title += fmt.Sprintf(" (ce=%s и ct=%s)", t(z.CE), t(z.CT))
						if z.CE != 1 {
							title += ", полное симметричное загружение"
						} else {
							title += ", без снижения от сноса"
						}
					} else {
						title += fmt.Sprintf(" (ce=%s и ct=%s)", t(z.CE), t(z.CT))
					}
				}
			}
			b.WriteString(snow68Table(title, heads, rows, widths))
		}
	}
	return b.String()
}

func snow692VariablePoint(s SnowCalc, c SnowCase) string {
	if s.Shape == "dome" || s.Shape == "vault" || len(c.Polar) > 0 || len(c.PlanRegions) > 0 || len(c.Intervals) == 0 {
		return ""
	}
	var b strings.Builder
	count := 0
	// Describe the stored profile, not a second derivation of the same law.
	for i := 0; i < len(c.Intervals); {
		q := c.Intervals[i]
		if q.Mu == q.endMu() {
			i++
			continue
		}
		start, end, first, last := q.X1, q.X2, q.Mu, q.endMu()
		slope := (last - first) / (end - start)
		j := i + 1
		for j < len(c.Intervals) {
			r := c.Intervals[j]
			if r.X2 <= r.X1 || math.Abs(r.X1-end) > 1e-8 || math.Abs(r.Mu-last) > 1e-8 || math.Abs((r.endMu()-r.Mu)/(r.X2-r.X1)-slope) > 1e-8 {
				break
			}
			end, last = r.X2, r.endMu()
			j++
		}
		// A smooth profile may contain many approximation segments; describe the whole monotone part.
		if len(c.Intervals) > 24 && s.Shape == "vault" {
			for j < len(c.Intervals) {
				r := c.Intervals[j]
				if math.Abs(r.X1-end) > 1e-8 || math.Abs(r.Mu-last) > 1e-8 || (r.endMu()-r.Mu)*slope <= 0 {
					break
				}
				end, last = r.X2, r.endMu()
				j++
			}
		}
		kind := "линейно"
		if len(c.Intervals) > 24 && s.Shape == "vault" && math.Abs((last-first)/(end-start)-slope) > 1e-8 {
			kind = "по криволинейной зависимости"
		}
		count++
		if count > 3 {
			return snowWordParagraph("Распределение коэффициента формы по участкам приведено на эпюре и в таблице числовых значений.")
		}
		b.WriteString(snowWordParagraph(fmt.Sprintf("На участке от %s до %s м коэффициент μ изменяется %s от %s до %s.", word68Number(start, 3), word68Number(end, 3), kind, word68Number(first, 3), word68Number(last, 3))))
		i = j
	}
	return b.String()
}

// Only combine A/B when every numerical and application condition agrees.
func snow692ZoneViews(s SnowCalc, v SnowLoadView) SnowLoadView {
	if len(v.Zones) != len(v.Cases) || len(v.Cases) < 2 {
		return v
	}
	ia, ib := -1, -1
	for i, z := range v.Zones {
		if z == "A" {
			ia = i
		}
		if z == "B" {
			ib = i
		}
	}
	if ia < 0 || ib < 0 {
		return v
	}
	a, b := v.Cases[ia], v.Cases[ib]
	if a.StepDrift != b.StepDrift || a.RoofGroup != b.RoofGroup || !reflect.DeepEqual(a.LocalRoof, b.LocalRoof) || !snowSameCE(s, a, b) || !snowNormSameProfile(a.Intervals, b.Intervals) || !snowNormSameProfile(a.Cross, b.Cross) || !reflect.DeepEqual(a.PlanRegions, b.PlanRegions) || !reflect.DeepEqual(a.Polar, b.Polar) || !reflect.DeepEqual(a.PlanMask, b.PlanMask) || !reflect.DeepEqual(a.Sector, b.Sector) {
		return v
	}
	v.Cases = append([]SnowCase(nil), v.Cases...)
	v.Zones = append([]string(nil), v.Zones...)
	v.Zones[ia] = "A и B"
	v.Cases = append(v.Cases[:ib], v.Cases[ib+1:]...)
	v.Zones = append(v.Zones[:ib], v.Zones[ib+1:]...)
	return v
}

// Human-facing text only. Keep the saved case, source and numeric arrays.
func snow692Text(s string) string {
	for _, r := range [][2]string{{"Реализация А", "Вариант А"}, {"Реализация Б", "Вариант Б"}, {"реализация А", "вариант А"}, {"реализация Б", "вариант Б"}, {"реализации А", "варианта А"}, {"реализации Б", "варианта Б"}, {"согласованное решение Н-01.2", "дополнительный инженерный вариант при μ₃ по (Б.2) меньше единицы"}, {"Н-01.2", "дополнительный инженерный вариант"}, {"Н-01.3", "принятая схема переноса снега со стороны смежного пролёта"}, {"Б.7а; Б.7а;", "Б.7а;"}, {"Схему 0,9/1,1 не формируем без двух или более смежных пролётов", "Неравномерное загружение 0,9/1,1 не определено: необходимо не менее двух смежных продольных участков"}, {"Не формируем схему", "Неравномерное загружение не определено"}, {"не формируем схему", "неравномерное загружение не определено"}, {"Н-02.3", "условие продольного сопряжения"}} {
		s = strings.ReplaceAll(s, r[0], r[1])
	}
	return s
}
func snow692Title(s string) string {
	s = snow692Text(s)
	s = strings.ReplaceAll(s, "Вариант 2. Вариант А", "Вариант 2А")
	s = strings.ReplaceAll(s, "Вариант 2. Вариант Б", "Вариант 2Б")
	if i := strings.Index(s, "Б.7а: "); i >= 0 {
		if plain, lan, ok := strings.Cut(s[i+len("Б.7а: "):], " / "); ok {
			name := "Основное снеговое загружение двухпролётного покрытия"
			if strings.Contains(lan, "Вариант 2") {
				name = "Скопление снега у стенок фонаря"
			}
			if strings.Contains(plain, "рисунка Б.9") {
				name += " и треугольное распределение снега на пролёте без фонаря"
			} else if strings.Contains(plain, "Вариант 2") {
				name += " и неравномерное загружение пролёта без фонаря"
			}
			if strings.Contains(lan, "Вариант Б") {
				name += " (без повышения μ₃)"
			}
			if strings.Contains(strings.ToLower(plain+" "+lan), "частичн") {
				name = "Частичное загружение: " + plain + " / " + lan
			}
			s = s[:i] + name
		}
	}
	s = strings.ReplaceAll(s, ". Совместное загружение зон A, B, C", "")
	s = strings.ReplaceAll(s, ", совместное загружение зон A, B, C", "")
	return s
}

// Prove a single common binary mask on the union of actual interval
// boundaries, for all simultaneous longitudinal zones. A nonzero target
// must equal its base at both ends of each atomic interval.
func snow692Mask(s SnowCalc, base, v SnowLoadView) ([]SnowInterval, bool) {
	if len(base.Cases) == 0 || len(base.Cases) != len(v.Cases) || base.RoofGroup != v.RoofGroup || !reflect.DeepEqual(base.Zones, v.Zones) || base.JointNote != v.JointNote {
		return nil, false
	}
	var xs []float64
	for i, a := range base.Cases {
		b := v.Cases[i]
		if a.StepDrift || b.StepDrift || !snowSameCE(s, a, b) || !reflect.DeepEqual(a.LocalRoof, b.LocalRoof) || len(a.Intervals) == 0 || len(b.Intervals) == 0 || len(a.Polar)+len(b.Polar)+len(a.PlanRegions)+len(b.PlanRegions)+len(a.Cross)+len(b.Cross) > 0 || a.PlanMask != nil || b.PlanMask != nil || a.Sector != nil || b.Sector != nil {
			return nil, false
		}
		for _, q := range append(append([]SnowInterval(nil), a.Intervals...), b.Intervals...) {
			xs = append(xs, q.X1, q.X2)
		}
	}
	sort.Float64s(xs)
	unique := xs[:0]
	for _, x := range xs {
		if len(unique) == 0 || x != unique[len(unique)-1] {
			unique = append(unique, x)
		}
	}
	if len(unique) < 2 {
		return nil, false
	}
	locate := func(a []SnowInterval, x, y float64) (SnowInterval, bool) {
		for _, q := range a {
			if q.X1 <= x+1e-10 && q.X2 >= y-1e-10 {
				return q, true
			}
		}
		return SnowInterval{}, false
	}
	var m []SnowInterval
	off, on := false, false
	for i := 1; i < len(unique); i++ {
		x, y := unique[i-1], unique[i]
		if y-x <= 1e-10 {
			continue
		}
		keep, zero := true, true
		for j, a := range base.Cases {
			p, ok := locate(a.Intervals, x, y)
			q, ok2 := locate(v.Cases[j].Intervals, x, y)
			if !ok || !ok2 {
				return nil, false
			}
			q1, q2 := q.muAt(x), q.muAt(y)
			keep = keep && math.Abs(p.muAt(x)-q1) <= 1e-9 && math.Abs(p.muAt(y)-q2) <= 1e-9
			zero = zero && math.Abs(q1) <= 1e-9 && math.Abs(q2) <= 1e-9
		}
		if !keep && !zero {
			return nil, false
		}
		mu := 1.
		if !keep {
			mu = 0
			off = true
		} else {
			on = true
		}
		if len(m) > 0 && m[len(m)-1].Mu == mu {
			m[len(m)-1].X2 = y
		} else {
			m = append(m, snowMuInterval(x, y, mu))
		}
	}
	if !off || !on {
		return nil, false
	}
	for i, c := range v.Cases {
		if !snowNormSameProfile(c.Intervals, snowNormMaskedProfile(base.Cases[i].Intervals, m)) {
			return nil, false
		}
	}
	return m, true
}
func snow692CompactSingle(s SnowCalc, views []SnowLoadView) ([]SnowLoadView, string) {
	if s.RoofAssembly != nil {
		return views, ""
	}
	partial := func(v SnowLoadView) bool { return strings.Contains(strings.ToLower(v.Title), "частичн") }
	var rows [][]string
	var out []SnowLoadView
	mirrorRules := map[string][]string{}
	var ruleOrder []string
	for _, v := range views {
		found := false
		if partial(v) && (len(v.Cases) == 0 || len(v.Cases[0].Boundary) == 0) {
			for _, base := range views {
				if partial(base) {
					continue
				}
				m, ok := snow692Mask(s, base, v)
				if !ok {
					continue
				}
				var loaded, unloaded []string
				for _, q := range m {
					a := word68Number(q.X1, 3) + "–" + word68Number(q.X2, 3)
					if q.Mu == 0 {
						unloaded = append(unloaded, a)
					} else {
						loaded = append(loaded, a)
					}
				}
				note := snow06911Note(s, snow692Text(v.Note))
				for _, rule := range snow06911MirrorRules {
					if strings.Contains(note, rule) {
						if _, ok := mirrorRules[rule]; !ok {
							ruleOrder = append(ruleOrder, rule)
						}
						mirrorRules[rule] = append(mirrorRules[rule], snow693LoadNumber(v.Title))
						note = strings.ReplaceAll(note, rule, "")
					}
				}
				name := snow692Title(v.Title)
				if short, _, ok := strings.Cut(name, " — исходный вариант "); ok {
					name = short
				}
				row := []string{name, snow692Title(base.Title), strings.Join(loaded, "; "), strings.Join(unloaded, "; ")}
				if strings.TrimSpace(note) != "" {
					row[0] += " " + strings.TrimSpace(note)
				}
				rows = append(rows, row)
				found = true
				break
			}
		}
		if !found {
			out = append(out, v)
		}
	}
	if len(rows) == 0 {
		return out, ""
	}
	note := snowWordParagraph("На нагруженных участках сохраняются ординаты исходной эпюры, на остальных μ=0.")
	for _, rule := range ruleOrder {
		if s.Shape == "vault" && rule == snow06911VaultMirrorPhrase {
			// The common rule for nonuniform and half-vault loading is before the group.
			continue
		}
		labels := mirrorRules[rule]
		ids := make([]string, len(labels))
		for k, label := range labels {
			ids[k] = strings.TrimPrefix(label, "Загружение ")
		}
		note += snowWordParagraph("Загружения " + strings.Join(ids, ", ") + ": " + rule)
	}
	return out, note + snow68Table("Частичные загружения по исходным эпюрам", []string{"Загружение", "Исходная эпюра", "Нагружено, м", "Не нагружено, м"}, rows, []int{3000, 3000, 1750, 1750})
}

// A scheme of the common transverse profile and the longitudinal zone
// boundary near a lantern end. Actual positions of the lantern ends are
// not stored by the 2-D model, so the y dimension is deliberately symbolic.
func snow692B7Plan(s SnowCalc) ([]byte, string, error) {
	l, r := snowPairParts(s)
	total := l.Span + r.Span
	if total <= 0 {
		return nil, "", fmt.Errorf("Не заданы пролёты")
	}
	f := newSnowFigure()
	const x0, x1, y0, y1 = 105, 1000, 90, 340
	split := x0 + int(float64(x1-x0)*l.Span/total)
	f.line(x0, y0, x1, y0, snowInk)
	f.line(x1, y0, x1, y1, snowInk)
	f.line(x1, y1, x0, y1, snowInk)
	f.line(x0, y1, x0, y0, snowInk)
	f.line(split, y0, split, y1, snowInk)
	f.text(x0, 20, 4, "Левый пролёт", snowInk)
	f.text(split+12, 20, 4, "Правый пролёт", snowInk)
	f.line(x0, 173, x1, 173, snowDim)
	f.line(x0, 223, x1, 223, snowDim)
	for i, p := range []SnowRoofPart{l, r} {
		if p.Shape != "skylight" {
			continue
		}
		start := 0.
		if i == 1 {
			start = l.Span
		}
		xa := x0 + int(float64(x1-x0)*(start+(p.Span-p.SkylightWidth)/2)/total)
		xb := x0 + int(float64(x1-x0)*(start+(p.Span+p.SkylightWidth)/2)/total)
		f.line(xa, y0, xa, 173, snowInk)
		f.line(xb, y0, xb, 173, snowInk)
		f.line(xa, 173, xb, 173, snowInk)
		f.text(xa+4, y0+12, 3, "Фонарь", snowInk)
	}
	f.text(1030, 110, 3, "C: вдоль фонаря", snowInk)
	f.text(1030, 178, 3, "A: 1,5 м", snowInk)
	f.text(1030, 254, 3, "B: вне фонаря", snowInk)
	f.dim(x0, split, 380, "L1="+word68Number(l.Span, 3))
	f.dim(split, x1, 380, "L2="+word68Number(r.Span, 3))
	f.text(x0, 420, 4, "x: слева направо; y: вдоль здания. Не в масштабе.", snowInk)
	data, e := f.png()
	return data, "Расположение зон A, B и C принимается по Б.7 и рисунку Б.4 СП 20.13330.2016. Ширина зоны A составляет 1,5 м. Все зоны одного загружения действуют одновременно.", e
}

func snow692RoundRows(s SnowCalc, c SnowCase) [][]string {
	if s.Shape != "dome" || len(c.Polar) > 0 || len(c.Intervals) == 0 {
		return snowWordReservoirRows(s, c)
	}
	s = snowCaseCalc(s, c)
	n := func(v float64) string { return word68Number(v, 3) }
	if len(c.Intervals) == 1 {
		return snowWordReservoirRows(s, c)
	}
	_, diameter, _ := snowCaseBounds(c)
	R := diameter / 2
	// The axisymmetric diametral profile is stored piecewise. Each interval
	// of its right half gives the actual endpoints, including clipped edges.
	out := [][]string{}
	var radial []SnowInterval
	for _, q := range c.Intervals {
		if q.X2 <= R {
			continue
		}
		if len(radial) > 0 {
			p := &radial[len(radial)-1]
			if p.X2 == q.X1 && p.Mu == p.endMu() && q.Mu == q.endMu() && p.Mu == q.Mu {
				p.X2 = q.X2
				continue
			}
		}
		radial = append(radial, q)
	}
	for _, q := range radial {
		if q.X2 <= R {
			continue
		}
		a := math.Max(R, q.X1)
		b := q.X2
		if b <= a {
			continue
		}
		mu1, mu2 := q.muAt(a), q.muAt(b)
		fmtPair := func(v, w float64) string {
			if v == w {
				return n(v)
			}
			return n(v) + " → " + n(w)
		}
		out = append(out, []string{n(a-R) + "–" + n(b-R), "0…360", fmtPair(mu1, mu2), fmtPair(s.Q(mu1), s.Q(mu2)), fmtPair(s.QDesign(mu1), s.QDesign(mu2)), fmtPair(s.QReduced(mu1), s.QReduced(mu2))})
		if !s.ReducedApplicable() {
			out[len(out)-1][5] = "—"
		}
	}
	if len(out) == 0 {
		return snowWordReservoirRows(s, c)
	}
	return out
}

// Compress separable polar fields only when every stored point is exactly
// reproducible (within floating point tolerance) from the meridian and
// angular rule. Otherwise retain the existing full numerical matrix.
func snow692PolarMeridian(s SnowCalc, c SnowCase) (string, bool) {
	if s.Shape != "dome" || len(c.Polar) == 0 {
		return "", false
	}
	s = snowCaseCalc(s, c)
	type key struct{ r, a float64 }
	grid := map[key]float64{}
	rr, aa := map[float64]bool{}, map[float64]bool{}
	for _, p := range c.Polar {
		k := key{p.Radius, p.Beta}
		if old, ok := grid[k]; ok && math.Abs(old-p.Mu) > 1e-10 {
			return "", false
		}
		grid[k] = p.Mu
		rr[p.Radius] = true
		aa[p.Beta] = true
	}
	if len(grid) != len(rr)*len(aa) || !aa[90] {
		return "", false
	}
	var radii, angles []float64
	for r := range rr {
		radii = append(radii, r)
	}
	for a := range aa {
		angles = append(angles, a)
	}
	sort.Float64s(radii)
	sort.Float64s(angles)
	maskOnly := c.Sector != nil && c.Sector.Variant == 1
	angular := func(a float64) float64 {
		if c.Sector != nil && (a < c.Sector.Start || a > c.Sector.End) && !(a == 360 && c.Sector.Start == 0) {
			return 0
		}
		if maskOnly {
			return 1
		}
		return snowLoadedSine(a)
	}
	for k, v := range grid {
		if math.Abs(v-grid[key{k.r, 90}]*angular(k.a)) > 1e-9 {
			return "", false
		}
	}
	n := func(v float64) string { return word68Number(v, 3) }
	var b strings.Builder
	rule := "На загруженной половине 0°≤β≤180° каждую ординату меридиана β=90° умножаем на sin β; вне этой половины нагрузка равна нулю."
	if c.Sector != nil {
		if maskOnly {
			rule = fmt.Sprintf("В секторе %s°–%s° включительно ординаты не зависят от β; вне сектора нагрузка равна нулю.", snow695Angle(c.Sector.Start), snow695Angle(c.Sector.End))
		} else {
			rule = fmt.Sprintf("В секторе %s°–%s° включительно ординаты меридиана β=90° умножаем на sin β без перенормирования; вне сектора нагрузка равна нулю.", snow695Angle(c.Sector.Start), snow695Angle(c.Sector.End))
		}
	}
	b.WriteString(snowWordParagraph("z — расстояние от центра горизонтальной проекции. " + rule + " Угол 360° соответствует 0°."))
	var angleList []string
	for _, a := range angles {
		angleList = append(angleList, snow695Angle(a)+"°")
	}
	b.WriteString(snowWordParagraph("Узлы по углу β: " + strings.Join(angleList, "; ") + "."))
	heads := []string{"z, м", "μ", "Sн, кПа", "Sр, кПа"}
	widths := []int{2000, 1900, 2800, 2800}
	if s.ReducedApplicable() {
		heads = append(heads, "Sпониж, кПа")
		widths = []int{1500, 1400, 2200, 2200, 2200}
	}
	rows := [][]string{}
	for _, r := range radii {
		mu := grid[key{r, 90}]
		row := []string{n(r), n(mu), n(s.Q(mu)), n(s.QDesign(mu))}
		if s.ReducedApplicable() {
			row = append(row, n(s.QReduced(mu)))
		}
		rows = append(rows, row)
	}
	b.WriteString(snow68Table("Радиальные ординаты при β=90°", heads, rows, widths))
	// One small characteristic matrix makes the angular law transparent.
	matrixHeaders := []string{"z, м"}
	mw := []int{1600}
	selected := []float64{0, 30, 45, 90, 135, 180}
	var used []float64
	for _, a := range selected {
		if aa[a] {
			used = append(used, a)
			matrixHeaders = append(matrixHeaders, snow695Angle(a)+"°")
		}
	}
	if len(used) > 0 {
		for range used {
			mw = append(mw, 7900/len(used))
		}
		best := radii[0]
		for _, r := range radii {
			if grid[key{r, 90}] > grid[key{best, 90}] {
				best = r
			}
		}
		mr := []string{n(best)}
		for _, a := range used {
			mr = append(mr, n(grid[key{best, a}]))
		}
		b.WriteString(snow68Table("Коэффициент μ на радиусе максимальной нагрузки", matrixHeaders, [][]string{mr}, mw))
	}
	return b.String(), true
}
