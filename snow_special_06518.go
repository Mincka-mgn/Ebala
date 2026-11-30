package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type SnowB14Input struct {
	A, B, H, H1, S0, Beta float64
	AdjacentParapet       bool
}
type SnowSlideInput struct {
	S0, Alpha, Length, Friction float64
	Material                    int
	FrictionSource              string
}
type SnowPlanPoint struct{ X, Y float64 }

func snowSpecialShape(shape string) bool { return shape == "superstructure" || shape == "snow_slide" }
func snowB14Evaluate(g SnowB14Input) (SnowB14Local, error) {
	if !num(g.H1) || g.H1 < 0 || !num(g.Beta) || g.H <= 0 {
		return SnowB14Local{}, fmt.Errorf("Б.14: проверьте h, h₁ и β")
	}
	v, e := snowB14Local(g.A, g.B, g.H+g.H1/2, g.S0, g.AdjacentParapet)
	if e != nil {
		return v, e
	}
	// The top of the actual structure governs the permission to omit it.
	v.MayOmit = v.Diagonal <= 5 && g.H+g.H1 <= .4
	v.AdditionalStep = g.AdjacentParapet && v.Diagonal > 5 && g.H+g.H1 > 2
	return v, nil
}
func snowSlideEvaluate(g SnowSlideInput) (SnowSlideResult, error) {
	if g.Material < 0 || g.Material > len(snowSlideMaterials) {
		return SnowSlideResult{}, fmt.Errorf("Выберите материал покрытия")
	}
	if g.Material < len(snowSlideMaterials) {
		g.Friction = snowSlideMaterials[g.Material].Friction
	} else if strings.TrimSpace(g.FrictionSource) == "" {
		return SnowSlideResult{}, fmt.Errorf("Для другого материала укажите источник опубликованного коэффициента трения")
	}
	return snowSlide104(g.S0, g.Alpha, g.Friction, g.Length)
}
func snowSpecialCompute(s SnowCalc) (SnowCalc, error) {
	s.Cases = nil
	s.B14Result = nil
	s.SlideResult = nil
	s.RightRoof = nil
	s.DoubleStep = nil
	s.LeftTransport = nil
	s.CE, s.CT = 1, 1
	s.Angle, s.Rise = 0, 0
	s.WarmRoof = false
	if s.Shape == "superstructure" {
		s.Slide = nil
		if s.B14 == nil {
			return s, fmt.Errorf("Не заданы параметры надстройки")
		}
		if !num(s.Ground) || s.Ground <= 0 || !num(s.Gamma) || s.Gamma <= 0 {
			return s, fmt.Errorf("Укажите положительные Sg и γf")
		}
		g := *s.B14
		v, e := snowB14Evaluate(g)
		if e != nil {
			return s, e
		}
		g.Beta = math.Mod(math.Mod(g.Beta, 180)+180, 180)
		s.B14 = &g
		s.B14Result = &v
		s.Span = g.A
		s.Width = g.B
		s.Cases = []SnowCase{{Title: "Местная зона повышенной нагрузки (Б.14)", Source: snowNormSource + ", Б.14, рисунок Б.17", PeakMu: v.Mu}}
	} else {
		s.B14 = nil
		if s.Slide == nil {
			return s, fmt.Errorf("Не заданы параметры сползания снега")
		}
		g := *s.Slide
		if g.Material >= 0 && g.Material < len(snowSlideMaterials) {
			g.Friction = snowSlideMaterials[g.Material].Friction
			g.FrictionSource = "Таблица 10.3 СП 20.13330.2016"
		}
		v, e := snowSlideEvaluate(g)
		if e != nil {
			return s, e
		}
		s.Slide = &g
		s.SlideResult = &v
		s.Span = g.Length
		s.Width = 0
		s.Gamma = 1.4
		s.Cases = []SnowCase{{Title: "Горизонтальная нагрузка от сползания снега", Source: snowNormSource + ", п. 10.13, формула (10.4)"}}
	}
	return s, nil
}
func snowSlideMaterialName(g SnowSlideInput) string {
	if g.Material >= 0 && g.Material < len(snowSlideMaterials) {
		return snowSlideMaterials[g.Material].Name
	}
	return "Другой материал (по опубликованным данным)"
}
func snowB14Plan(g SnowB14Input, v SnowB14Local) []SnowPlanPoint {
	a, b := g.A/2, g.B/2
	u := g.Beta * math.Pi / 180
	dx, dy := v.Width*math.Cos(u), v.Width*math.Sin(u)
	points := []SnowPlanPoint{}
	for _, x := range []float64{-a, a} {
		for _, y := range []float64{-b, b} {
			for _, k := range []float64{-1, 1} {
				points = append(points, SnowPlanPoint{x + k*dx, y + k*dy})
			}
		}
	}
	sort.Slice(points, func(i, j int) bool {
		if points[i].X == points[j].X {
			return points[i].Y < points[j].Y
		}
		return points[i].X < points[j].X
	})
	cross := func(a, b, c SnowPlanPoint) float64 { return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X) }
	half := func(p []SnowPlanPoint) []SnowPlanPoint {
		h := []SnowPlanPoint{}
		for _, x := range p {
			for len(h) > 1 && cross(h[len(h)-2], h[len(h)-1], x) <= 1e-12 {
				h = h[:len(h)-1]
			}
			h = append(h, x)
		}
		return h
	}
	low := half(points)
	for i, j := 0, len(points)-1; i < j; i, j = i+1, j-1 {
		points[i], points[j] = points[j], points[i]
	}
	high := half(points)
	return append(low[:len(low)-1], high[:len(high)-1]...)
}
func snowSpecialNotes(s SnowCalc) []string {
	if s.Shape == "superstructure" && s.B14 != nil && s.B14Result != nil {
		g, v := *s.B14, *s.B14Result
		lines := []string{fmt.Sprintf("d=%s м; hэфф=%s м; b₁=%s м; β=%s°.", decimalInput(v.Diagonal, 4), decimalInput(g.H+g.H1/2, 4), decimalInput(v.Width, 4), decimalInput(g.Beta, 2)),
			fmt.Sprintf("μ=%s; Sн=%s кПа; Sр=%s кПа (ce=ct=1).", decimalInput(v.Mu, 4), decimalInput(s.Q(v.Mu), 4), decimalInput(s.QDesign(v.Mu), 4)),
			"Локальная схема, не добавка к основной эпюре. За пределами полосы действует соответствующая основная схема покрытия. Основание надстройки исключено. Направление β выбирается по наиболее неблагоприятному эффекту для проверяемой конструкции.",
			"S₀ в знаменателе задан пользователем по 10.1; Sg — нормативный вес снега на земле. Снижения ce и ct для этого локального расчёта не вводятся."}
		if v.MayOmit {
			lines = append(lines, "При данных размерах Б.14 допускает не учитывать надстройку; расчёт сохранён для консервативной проверки.")
		}
		if v.AdditionalStep {
			lines = append(lines, "ОБЯЗАТЕЛЬНО: дополнительно выполнить отдельный расчёт по Б.8 для надстройки у парапета. Геометрия зоны снегопереноса в данном режиме не задаётся; Б.8 автоматически не сформирована.")
		}
		return lines
	}
	if s.Shape == "snow_slide" && s.Slide != nil && s.SlideResult != nil {
		g, v := *s.Slide, *s.SlideResult
		return []string{fmt.Sprintf("Материал: %s; ν=%s; %s.", snowSlideMaterialName(g), decimalInput(g.Friction, 4), g.FrictionSource), fmt.Sprintf("α фактический=%s°; α в формуле=%s°; L=%s м (горизонтальная проекция).", decimalInput(g.Alpha, 3), decimalInput(v.UsedAngle, 3), decimalInput(g.Length, 3)), fmt.Sprintf("Tн=%s кН/м; Tр=%s кН/м; γf=1,4.", decimalInput(v.Normative, 4), decimalInput(v.Design, 4)), "S₀ — уже определённая нормативная нагрузка на покрытие по 10.1, не Sg. Усилие горизонтальное, на единицу длины преграды; не вертикальное давление."}
	}
	return []string{"Введите исходные данные и выполните расчёт."}
}
func snowSpecialFigure(s SnowCalc) ([]byte, error) {
	f := newSnowFigure()
	if s.Shape == "superstructure" {
		g := SnowB14Input{A: 3, B: 4, H: 2, S0: 2, Beta: 35}
		if s.B14 != nil {
			g = *s.B14
		}
		v, e := snowB14Evaluate(g)
		if e != nil {
			return nil, e
		}
		poly := snowB14Plan(g, v)
		mx, my := 0., 0.
		for _, p := range poly {
			mx = math.Max(mx, math.Abs(p.X))
			my = math.Max(my, math.Abs(p.Y))
		}
		scale := math.Min(420/mx, 145/my)
		x := func(z float64) int { return 850 + int(z*scale) }
		y := func(z float64) int { return 250 - int(z*scale) }
		// Hatch the exact swept polygon except the footprint.
		for i := 0; i < 180; i++ {
			xx := -mx + 2*mx*float64(i)/179
			active := false
			last := 0
			for j := 0; j <= 160; j++ {
				yy := -my + 2*my*float64(j)/160
				inside := snowB14ZoneContains(g.A, g.B, v.Width, g.Beta, xx, yy)
				if inside && !active {
					last = y(yy)
				}
				if !inside && active {
					f.line(x(xx), last, x(xx), y(yy), snowDim)
				}
				if j == 160 && inside {
					f.line(x(xx), last, x(xx), y(yy), snowDim)
				}
				active = inside
			}
		}
		for i, p := range poly {
			n := poly[(i+1)%len(poly)]
			f.line(x(p.X), y(p.Y), x(n.X), y(n.Y), snowInk)
		}
		a, b := g.A/2, g.B/2
		f.whiteRect(x(-a)+1, y(b)+1, x(a), y(-b))
		f.line(x(-a), y(b), x(a), y(b), snowInk)
		f.line(x(a), y(b), x(a), y(-b), snowInk)
		f.line(x(a), y(-b), x(-a), y(-b), snowInk)
		f.line(x(-a), y(-b), x(-a), y(b), snowInk)
		f.text(50, 20, 5, "Б.14. Надстройка на кровле", snowInk)
		f.text(50, 78, 4, "a="+decimalInput(g.A, 3)+" м; b="+decimalInput(g.B, 3)+" м", snowInk)
		f.text(50, 120, 4, "h="+decimalInput(g.H, 3)+" м; h₁="+decimalInput(g.H1, 3)+" м", snowInk)
		f.text(50, 165, 4, "d="+decimalInput(v.Diagonal, 3)+" м", snowInk)
		f.text(50, 210, 4, "b₁="+decimalInput(v.Width, 3)+" м", snowInk)
		f.text(50, 255, 4, "β="+decimalInput(g.Beta, 2)+"°; μ="+decimalInput(v.Mu, 3), snowInk)
		f.text(50, 300, 4, "Sн="+decimalInput(s.Q(v.Mu), 3)+" кПа", snowInk)
		f.text(50, 345, 4, "Sр="+decimalInput(s.QDesign(v.Mu), 3)+" кПа", snowInk)
		f.text(400, 420, 4, "План зоны. Основание надстройки исключено.", snowInk)
	} else {
		g := SnowSlideInput{S0: 2, Alpha: 25, Length: 6, Material: 0}
		if s.Slide != nil {
			g = *s.Slide
		}
		v, e := snowSlideEvaluate(g)
		if e != nil {
			return nil, e
		}
		f.text(65, 20, 5, "10.13. Горизонтальная нагрузка от сползания", snowInk)
		x1, x2, y1, y2 := 100, 1000, 120, 330
		f.line(x1, y1, x2, y2, snowInk)
		f.line(x2, y2, x2, y2-125, snowInk)
		f.line(x1, y2, x2, y2, snowDim)
		for i := 0; i < 8; i++ {
			x := x1 + 40 + i*100
			y := y1 + (x-x1)*(y2-y1)/(x2-x1)
			f.arrow(x, y-50, y-3)
		}
		f.line(x2-220, y2-85, x2, y2-85, snowLoad)
		f.line(x2-15, y2-96, x2, y2-85, snowLoad)
		f.line(x2-15, y2-74, x2, y2-85, snowLoad)
		f.text(x2-225, y2-135, 5, "T, кН/м", snowInk)
		f.dim(x1, x2, 390, "L="+decimalInput(g.Length, 3)+" м")
		f.text(65, 423, 4, "α="+decimalInput(g.Alpha, 3)+"°; в формуле "+decimalInput(v.UsedAngle, 3)+"°; схема условная", snowInk)
		f.text(1050, 123, 5, "Tн="+decimalInput(v.Normative, 3), snowInk)
		f.text(1050, 173, 5, "Tр="+decimalInput(v.Design, 3), snowInk)
		f.text(1050, 223, 4, "кН/м", snowInk)
	}
	return f.png()
}

func snowSpecialWord(s SnowCalc, imageCount *int, rel *strings.Builder, entries map[string]string, mode wordReportMode) (string, error) {
	v, e := snowSpecialCompute(s)
	if e != nil {
		return "", e
	}
	s = v
	var b strings.Builder
	b.WriteString(snowWordHeading("1. Общие положения"))
	b.WriteString(snowWordParagraph(snowShapeTitle(s.Shape)))
	views := snowDisplayViews(s)
	resultSection := snowWordResultSection0673(mode)
	resultHead := func() {
		b.WriteString(snowWordHeading(resultSection + ". Результаты расчёта"))
		b.WriteString(snowWordParagraph(fmt.Sprintf("Число вариантов снегового загружения: %d.", len(views))))
		b.WriteString(snowWordHeading(resultSection + ".1. " + views[0].Title))
	}
	rows := [][]string{}
	add := func(k string, x float64, unit string) {
		rows = append(rows, []string{k, decimalInput(x, 4) + " " + unit})
	}
	if s.Shape == "superstructure" {
		g, r := *s.B14, *s.B14Result
		add("Размер a", g.A, "м")
		add("Размер b", g.B, "м")
		add("Высота h", g.H, "м")
		add("Подъём h₁ (скат ≥45°)", g.H1, "м")
		add("Sg", s.Ground, "кПа")
		add("S₀ по 10.1 (исходное)", g.S0, "кПа")
		add("Угол β", g.Beta, "°")
		add("γf", s.Gamma, "")
		rows = append(rows, []string{"Примыкание к парапету", yesSnow(g.AdjacentParapet)})
		b.WriteString(snowWordTable("2. Исходные данные", []string{"Параметр", "Значение"}, rows, []int{5900, 3100}))
		if mode != wordReportBrief {
			b.WriteString(snowWordHeading("3. Методика расчёта"))
			for _, x := range []string{"d = √(a²+b²); hэфф=h+h₁/2.", "При d≤1,5 м: μ=1. При 1,5<d≤15 м: μ=max(1,min(2hэфф/S₀, μпред)); μпред=1,5 / 2 / 2,5 при d≤5 / 10 / 15 м.", "b₁=min(2hэфф,2d,16 м). Sн=μ·Sg при ce=ct=1; Sр=γf·Sн."} {
				b.WriteString(snowWordParagraph(x))
			}
		}
		resultHead()
		for _, line := range snowSpecialNotes(s) {
			b.WriteString(snowWordParagraph(line))
		}
		coords := [][]string{}
		for i, p := range snowB14Plan(g, r) {
			coords = append(coords, []string{fmt.Sprint(i + 1), decimalInput(p.X, 4), decimalInput(p.Y, 4)})
		}
		b.WriteString(snowWordParagraph("Координаты границы полосы в плане от центра основания. Из полосы исключить прямоугольник |x|≤a/2, |y|≤b/2. При выходе за край кровли учитывать только фактическую площадь покрытия."))
		b.WriteString(snowWordTable("Вершины границы полосы", []string{"№", "x, м", "y, м"}, coords, []int{1500, 3750, 3750}))
	} else {
		g := *s.Slide
		add("S₀ по 10.1", g.S0, "кПа")
		add("Уклон α", g.Alpha, "°")
		add("L (горизонтальная проекция)", g.Length, "м")
		rows = append(rows, []string{"Материал", snowSlideMaterialName(g)}, []string{"Источник ν", g.FrictionSource})
		add("ν", g.Friction, "")
		b.WriteString(snowWordTable("2. Исходные данные", []string{"Параметр", "Значение"}, rows, []int{5900, 3100}))
		if mode != wordReportBrief {
			b.WriteString(snowWordHeading("3. Методика расчёта"))
			b.WriteString(snowWordFormula("T = 0,9·S₀·(sin α − ν·cos α)·L (10.4)"))
			b.WriteString(snowWordFormula("α = max(12°, αфакт); Tр = 1,4·T"))
		}
		resultHead()
		for _, line := range snowSpecialNotes(s) {
			b.WriteString(snowWordParagraph(line))
		}
	}
	img, e := snowSpecialFigure(s)
	if e != nil {
		return "", e
	}
	*imageCount++
	id := *imageCount
	entries[fmt.Sprintf("word/media/snow_%d.png", id)] = string(img)
	fmt.Fprintf(rel, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/snow_%d.png"/>`, id, id)
	b.WriteString(snowWordGeometryPicture(id, img))
	return b.String(), nil
}
