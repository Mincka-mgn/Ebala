package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// A plan region has a rectangular horizontal footprint. Mu varies only
// along x (linearly between Mu and MuEnd); along y it is constant.
// For two roofs y is measured from the end of each named roof separately.
type SnowPlanRegion struct {
	X1       float64 `json:"x1_m"`
	X2       float64 `json:"x2_m"`
	Y1       float64 `json:"y1_m"`
	Y2       float64 `json:"y2_m"`
	Mu       float64 `json:"mu1"`
	MuEnd    float64 `json:"mu2"`
	RoofSide string  `json:"roof_side,omitempty"`
}

func snowUsesLongitudinalSteps(shape string) bool { return shape == "flat" || shape == "mono" }

// The list of actual steps is the single source of longitudinal length.
func snowLongitudinalWidth(steps []float64) (float64, error) {
	total := 0.
	for i, d := range steps {
		if !num(d) || d <= 0 {
			return 0, fmt.Errorf("Продольный шаг %d должен быть положительным числом", i+1)
		}
		next := total + d
		if !num(next) || next <= total {
			return 0, fmt.Errorf("Недопустимая сумма продольных шагов")
		}
		total = next
	}
	return total, nil
}
func snowDeriveLongitudinalWidths(s *SnowCalc) error {
	part := func(p *SnowRoofPart) error {
		if !snowUsesLongitudinalSteps(p.Shape) || len(p.LongitudinalSteps) == 0 {
			return nil
		}
		b, e := snowLongitudinalWidth(p.LongitudinalSteps)
		if e != nil {
			return e
		}
		p.Width = b
		return nil
	}
	if snowUsesLongitudinalSteps(s.Shape) && len(s.LongitudinalSteps) > 0 {
		b, e := snowLongitudinalWidth(s.LongitudinalSteps)
		if e != nil {
			return e
		}
		s.Width = b
	}
	if s.RightRoof != nil {
		p := *s.RightRoof
		if e := part(&p); e != nil {
			return fmt.Errorf("Правая кровля: %w", e)
		}
		s.RightRoof = &p
	}
	if s.Shape == "step" || s.Shape == "wall" {
		if e := part(&s.UpperRoof); e != nil {
			return e
		}
		if e := part(&s.LowerRoof); e != nil {
			return e
		}
		if s.UpperRoof.Width > 0 && s.Shape == "step" {
			s.Width = s.UpperRoof.Width
		} else if s.LowerRoof.Width > 0 && s.Shape == "wall" {
			s.Width = s.LowerRoof.Width
		}
	}
	if s.Shape == "double_step" && s.DoubleStep != nil {
		g := *s.DoubleStep
		for _, p := range []*SnowRoofPart{&g.Left, &g.Middle, &g.Right} {
			if e := part(p); e != nil {
				return e
			}
		}
		s.DoubleStep = &g
	}
	return nil
}
func snowValidateLongitudinalSteps(shape string, width float64, steps []float64) error {
	if !snowUsesLongitudinalSteps(shape) || len(steps) == 0 {
		return nil
	}
	total := 0.
	for i, d := range steps {
		if !num(d) || d <= 0 {
			return fmt.Errorf("Продольный шаг %d должен быть положительным числом", i+1)
		}
		total += d
	}
	if !num(total) || !num(width) || width <= 0 || math.Abs(total-width) > math.Max(1e-6, 1e-9*width) {
		return fmt.Errorf("Сумма продольных шагов (%s м) должна равняться длине B (%s м)", decimalInput(total, 6), decimalInput(width, 6))
	}
	if len(steps) > 0 && total-steps[len(steps)-1] >= width {
		return fmt.Errorf("Последний продольный пролёт должен иметь положительную длину")
	}
	return nil
}
func snowParseLongitudinalSteps(raw string) ([]float64, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var a []float64
	for i, s := range strings.Split(raw, ";") {
		v, e := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(s), ",", "."), 64)
		if e != nil || !num(v) || v <= 0 {
			return nil, fmt.Errorf("Продольный шаг %d: укажите положительное число; разделитель шагов — точка с запятой", i+1)
		}
		a = append(a, v)
	}
	return a, nil
}
func snowLongitudinalStepsText(steps []float64) string {
	a := make([]string, 0, len(steps))
	for _, v := range steps {
		a = append(a, strings.ReplaceAll(strconv.FormatFloat(v, 'f', -1, 64), ".", ","))
	}
	return strings.Join(a, "; ")
}

// Two alternative phases. No inferred bay layout. Intervals is only the
// transverse envelope for legacy internal peak calculations; PlanRegions
// is the actual load. API deliberately omits the envelope from loads.intervals.
func snowLongitudinalCases(s SnowCalc) []SnowCase {
	if len(s.LongitudinalSteps) < 2 {
		return nil
	}
	title, source, note := snowUnevenSource(s)
	var out []SnowCase
	for phase := 0; phase < 2; phase++ {
		c := snowCase(fmt.Sprintf("%s (фаза %d)", title, phase+1), snowNormSource+", "+source, note+". Коэффициенты 0,9 и 1,1 в фактических смежных продольных пролётах; x — поперёк кровли, y — вдоль здания. Распределение задано плановыми областями, поперечная огибающая не является самостоятельным загружением.", snowMuInterval(0, s.Span, 1.1))
		y := 0.
		for i, d := range s.LongitudinalSteps {
			end := y + d
			if i == len(s.LongitudinalSteps)-1 {
				end = s.Width
			}
			mu := .9
			if (i+phase)%2 == 1 {
				mu = 1.1
			}
			c.PlanRegions = append(c.PlanRegions, SnowPlanRegion{0, s.Span, y, end, mu, mu, ""})
			y = end
		}
		c.IntervalsRole = "transverse_envelope_only"
		out = append(out, c)
	}
	return out
}

func snowPlanRegionsForRoof(c SnowCase, p SnowRoofPart, dx float64, side string) []SnowPlanRegion {
	var out []SnowPlanRegion
	if len(c.PlanRegions) > 0 {
		for _, v := range c.PlanRegions {
			v.X1 += dx
			v.X2 += dx
			v.RoofSide = side
			out = append(out, v)
		}
	} else {
		for _, v := range c.Intervals {
			out = append(out, SnowPlanRegion{v.X1 + dx, v.X2 + dx, 0, p.Width, v.Mu, v.endMu(), side})
		}
	}
	return out
}

func snowLongitudinalNotice(s SnowCalc) string {
	if s.RoofAssembly != nil {
		return ""
	}
	type roof struct {
		name, shape string
		span, width float64
		steps       []float64
	}
	var roofs []roof
	add := func(name string, p SnowRoofPart) {
		roofs = append(roofs, roof{name, p.Shape, p.Span, p.Width, p.LongitudinalSteps})
	}
	if s.Shape == "double_step" && s.DoubleStep != nil {
		add("Левое верхнее покрытие", s.DoubleStep.Left)
		add("Пониженное покрытие", s.DoubleStep.Middle)
		add("Правое верхнее покрытие", s.DoubleStep.Right)
	} else if s.Shape == "step" || s.Shape == "wall" {
		u, l := s.stepRoofs()
		if s.Shape == "step" {
			add("Верхнее покрытие", u)
		}
		add("Нижнее покрытие", l)
	} else {
		name := "Покрытие"
		if s.RightRoof != nil && s.RightRoof.Shape != "none" {
			name = "Левое покрытие"
		}
		roofs = append(roofs, roof{name, s.Shape, s.Span, s.Width, s.LongitudinalSteps})
		if s.RightRoof != nil && s.RightRoof.Shape != "none" {
			p := *s.RightRoof
			if p.Width <= 0 {
				p.Width = s.Width
			}
			add("Правое покрытие", p)
		}
	}
	var notes []string
	for _, p := range roofs {
		if !snowUsesLongitudinalSteps(p.shape) || len(p.steps) >= 2 {
			continue
		}
		required := p.span > 100 && p.width > 100
		lead := "Дополнительная проверка Б.1, примечание 1"
		if required {
			lead = "ВНИМАНИЕ: обязательная схема Б.1, примечание 2 не сформирована; расчёт неполон"
		}
		why := "не заданы фактические продольные шаги"
		if len(p.steps) == 1 {
			why = "задан только один продольный пролёт, смежных пролётов нет"
		}
		notes = append(notes, fmt.Sprintf("%s: %s (%s). Схему 0,9/1,1 не формируем без двух или более смежных пролётов; необходимость и размещение проверки определяет инженер.", p.name, lead, why))
	}
	for _, c := range s.Cases {
		if len(c.PlanRegions) > 0 {
			continue
		}
		if !strings.Contains(c.Source, "Б.1, примечание") {
			continue
		}
		local := snowCaseCalc(s, c)
		// Older saved flat/mono cases falsely used transverse halves.
		shape := local.Shape
		if c.LocalRoof == nil && s.RightRoof != nil && strings.Contains(c.Title, "Правый пролёт:") {
			shape = s.RightRoof.Shape
		}
		if snowUsesLongitudinalSteps(shape) {
			notes = append(notes, "ВНИМАНИЕ: сохранена старая поперечная схема 0,9/1,1. Не использовать её для плоского/односкатного покрытия; выполните повторный расчёт с фактическими продольными шагами.")
			break
		}
	}
	return strings.Join(notes, " ")
}

func snowPlanRegionMuText(v SnowPlanRegion, format func(float64) string) string {
	if math.Abs(v.Mu-v.MuEnd) < 1e-10 {
		return format(v.Mu)
	}
	return format(v.Mu) + " → " + format(v.MuEnd)
}
func snowPlanSideTitle(side string) string {
	switch side {
	case "left":
		return "Левое"
	case "right":
		return "Правое"
	default:
		return "Покрытие"
	}
}
func snowPlanDetails(s SnowCalc, c SnowCase, load func(float64) string) string {
	var b strings.Builder
	for _, v := range c.PlanRegions {
		fmt.Fprintf(&b, "%s: x=%s–%s м; y=%s–%s м; длина %s м; μ=%s; Sн=%s; Sр=%s", snowPlanSideTitle(v.RoofSide), decimalInput(v.X1, 3), decimalInput(v.X2, 3), decimalInput(v.Y1, 3), decimalInput(v.Y2, 3), decimalInput(v.Y2-v.Y1, 3), snowPlanRegionMuText(v, func(m float64) string { return decimalInput(m, 3) }), snowPlanRegionMuText(v, func(m float64) string { return load(s.Q(m)) }), snowPlanRegionMuText(v, func(m float64) string { return load(s.QDesign(m)) }))
		if s.ReducedApplicable() {
			b.WriteString("; Sпониж=" + snowPlanRegionMuText(v, func(m float64) string { return load(s.QReduced(m)) }))
		}
		b.WriteString("\r\n")
	}
	return b.String()
}

func snowPlanWordRows(s SnowCalc, c SnowCase) ([][]string, []string, []int) {
	headers := []string{"Покрытие", "x, м", "y, м", "μ", "Sн, кПа", "Sр, кПа"}
	widths := []int{1350, 1450, 1450, 1000, 1900, 1900}
	if s.ReducedApplicable() {
		headers = append(headers, "Sпониж, кПа")
		widths = []int{1100, 1200, 1200, 850, 1600, 1600, 1850}
	}
	var rows [][]string
	n := func(v float64) string { return word68Number(v, 3) }
	for _, v := range c.PlanRegions {
		row := []string{snowPlanSideTitle(v.RoofSide), n(v.X1) + "–" + n(v.X2), n(v.Y1) + "–" + n(v.Y2), snowPlanRegionMuText(v, n), snowPlanRegionMuText(v, func(m float64) string { return n(s.Q(m)) }), snowPlanRegionMuText(v, func(m float64) string { return n(s.QDesign(m)) })}
		if s.ReducedApplicable() {
			row = append(row, snowPlanRegionMuText(v, func(m float64) string { return n(s.QReduced(m)) }))
		}
		rows = append(rows, row)
	}
	return rows, headers, widths
}

// Explicit plan regions are authoritative; do not export an envelope as
// an ordinary transverse load. The complete model retains it for peak use.
func apiSnowPlanRegions(s SnowCalc, regions []SnowPlanRegion) []map[string]any {
	out := make([]map[string]any, 0, len(regions))
	for _, v := range regions {
		r := map[string]any{"x1_m": v.X1, "x2_m": v.X2, "y1_m": v.Y1, "y2_m": v.Y2, "mu1": v.Mu, "mu2": v.MuEnd, "roof_side": v.RoofSide, "norm1_kpa": s.Q(v.Mu), "norm2_kpa": s.Q(v.MuEnd), "design1_kpa": s.QDesign(v.Mu), "design2_kpa": s.QDesign(v.MuEnd)}
		if s.ReducedApplicable() {
			r["reduced1_kpa"] = s.QReduced(v.Mu)
			r["reduced2_kpa"] = s.QReduced(v.MuEnd)
		}
		out = append(out, r)
	}
	return out
}

// Plan view for B.1 longitudinal arrangements, using actual rectangles.
// Each roof has a local longitudinal origin; no unprovided offset is inferred.
func snowPlanRegionImage(s SnowCalc, c SnowCase, factor float64, unit string) ([]byte, error) {
	f := newSnowFigure()
	regions := c.PlanRegions
	if len(regions) == 0 {
		return nil, fmt.Errorf("Нет плановых областей")
	}
	mx, my := 0., 0.
	for _, r := range regions {
		mx = math.Max(mx, r.X2)
		my = math.Max(my, r.Y2)
	}
	if mx <= 0 || my <= 0 {
		return nil, fmt.Errorf("Некорректный план")
	}
	x0, xn, y0, yn := 145, 1300, 85, 385
	px := func(x float64) int { return x0 + int(x/mx*float64(xn-x0)) }
	py := func(y float64) int { return yn - int(y/my*float64(yn-y0)) }
	f.text(85, 12, 4, "План снеговой нагрузки; x — поперёк, y — вдоль, "+unit, snowInk)
	f.text(85, 45, 3, "Sн (Sр); полные координаты, размеры и нагрузки — в числовых значениях", snowInk)
	format := func(mu float64) string {
		p := 3
		if factor > 1 {
			p = 1
		}
		return decimalInput(s.Q(mu)*factor, p) + " (" + decimalInput(s.QDesign(mu)*factor, p) + ")"
	}
	for _, r := range regions {
		a, b, d, e := px(r.X1), px(r.X2), py(r.Y2), py(r.Y1)
		f.line(a, d, b, d, snowInk)
		f.line(b, d, b, e, snowInk)
		f.line(b, e, a, e, snowInk)
		f.line(a, e, a, d, snowInk)
		label := snowPlanRegionMuText(r, format)
		mu := "μ=" + snowPlanRegionMuText(r, func(v float64) string { return decimalInput(v, 3) })
		if b-a > snowCaptionWidth(label, 4)+12 && e-d >= 38 {
			f.text((a+b)/2-snowCaptionWidth(label, 4)/2, (d+e)/2-18, 4, label, snowLoad)
			if e-d >= 65 {
				f.text((a+b)/2-snowCaptionWidth(mu, 3)/2, (d+e)/2+12, 3, mu, snowInk)
			}
		}
		if r.RoofSide != "right" && e-d >= 30 {
			f.text(38, (d+e)/2-10, 3, decimalInput(r.Y2-r.Y1, 3)+" м", snowDim)
		}
	}
	f.text(5, (y0+yn)/2-12, 3, "y", snowInk)
	f.text(85, 406, 3, "x, м: 0 … "+decimalInput(mx, 3)+"; y, м: 0 … "+decimalInput(my, 3), snowInk)
	if regions[0].RoofSide != "" {
		f.text(85, 437, 3, "Для каждого покрытия y отсчитывается от собственного торца.", snowInk)
	}
	return f.png()
}
