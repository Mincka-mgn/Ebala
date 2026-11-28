package main

import (
	"fmt"
	"math"
	"strings"
)

// Б.9: three separate roofs. EdgeLevel is the elevation of the edge at
// the respective wall; the middle profile is symmetric about its centre.
type SnowDoubleStep struct {
	Left         SnowRoofPart `json:"left_upper"`
	Middle       SnowRoofPart `json:"middle_lower"`
	Right        SnowRoofPart `json:"right_upper"`
	MiddleCanopy bool         `json:"middle_canopy,omitempty"`
}

const snowDoubleStepRule = "Каждое загружение левого и правого верхнего покрытия рассматривается совместно с каждым загружением пониженного покрытия. Эпюра Б.9 заменяет обычную эпюру пониженного покрытия; снеговые мешки не складываются."

func snowDoubleStepParts(s SnowCalc) (SnowDoubleStep, error) {
	if s.DoubleStep == nil {
		return SnowDoubleStep{}, fmt.Errorf("Укажите три покрытия для расчёта Б.9")
	}
	g := *s.DoubleStep
	for i, p := range []SnowRoofPart{g.Left, g.Middle, g.Right} {
		if !num(p.Span) || p.Span <= 0 || !num(p.Width) || p.Width <= 0 || !num(p.EdgeLevel) || p.EdgeLevel <= 0 {
			return g, fmt.Errorf("Покрытие %d: укажите положительные L, B, Z", i+1)
		}
		switch p.Shape {
		case "flat", "mono", "gable", "vault", "skylight", "multi_gable", "multi_vault", "shed":
		default:
			return g, fmt.Errorf("Покрытие %d: профиль не поддерживается", i+1)
		}
		if i == 1 && p.Shape == "mono" {
			return g, fmt.Errorf("Для несимметричного пониженного покрытия с разными отметками кромок требуется отдельная геометрия двух перепадов")
		}
	}
	if g.Left.EdgeLevel <= g.Middle.EdgeLevel || g.Right.EdgeLevel <= g.Middle.EdgeLevel {
		return g, fmt.Errorf("Обе верхние кромки должны быть выше кромок пониженного покрытия")
	}
	return g, nil
}
func snowDoubleStepCompute(s SnowCalc) ([]SnowCase, error) {
	g, e := snowDoubleStepParts(s)
	if e != nil {
		return nil, e
	}
	out := []SnowCase{}
	for i, p := range []SnowRoofPart{g.Left, g.Right, g.Middle} {
		group := []string{"Левое верхнее покрытие", "Правое верхнее покрытие", "Пониженное покрытие"}[i]
		x := snowPartCalc(s, p)
		x.DoubleStep = nil
		cases, e := snowCases(x)
		if e != nil {
			return nil, fmt.Errorf("%s: %w", group, e)
		}
		if p.Shape == "skylight" {
			x.Cases = cases
			for _, v := range snowPresentations(x) {
				for j, c := range v.Cases {
					c.LocalRoof = &p
					c.RoofGroup = group
					if j < len(v.Zones) {
						c.LanternGroup = group + " · " + v.Title
						c.LanternZone = v.Zones[j]
					}
					out = append(out, c)
				}
			}
		} else {
			for _, c := range cases {
				c.LocalRoof = &p
				c.RoofGroup = group
				out = append(out, c)
			}
		}
	}
	step := func(upper SnowRoofPart) (snowB8Result, error) {
		x := s
		x.Shape = "step"
		x.DoubleStep = nil
		x.RightRoof = nil
		x.StepGap = 0
		x.H = upper.EdgeLevel - g.Middle.EdgeLevel
		if q := upper.Transport; q != nil {
			x.H += q.SolidParapetHeight
		}
		x.UpperRoof = upper
		x.LowerRoof = g.Middle
		x.Upper = upper.Span
		x.Lower = g.Middle.Span
		x.LowerCanopy = g.MiddleCanopy
		return snowB8Compute(x)
	}
	l, e := step(g.Left)
	if e != nil {
		return nil, e
	}
	r, e := step(g.Right)
	if e != nil {
		return nil, e
	}
	if !l.applicable && !r.applicable {
		return out, nil
	}
	m3 := l.m2
	if !l.applicable {
		m3 = r.m2
	}
	if l.applicable && r.applicable && math.Abs(l.m2-r.m2) > 1e-9 {
		return nil, fmt.Errorf("Для Б.9 необходим единый m₃ пониженного покрытия; различные значения требуют согласования")
	}
	v, e := snowB9Merge(g.Middle.Span, m3, l, r)
	if e != nil {
		return nil, e
	}
	if len(v.intervals) == 0 {
		return out, nil
	}
	explain := func(name string, p snowB8Result) string {
		if !p.applicable {
			return fmt.Sprintf("%s: h=%.3f м < S₀/2, местный мешок не учитывается.", name, p.h)
		}
		return fmt.Sprintf("%s: h=%.3f м; h₅=%.3f м; l′ верхнего=%.3f м; l′ нижнего=%.3f м; вклад верхнего=%.4f; вклад нижнего=%.4f; μ₀=%.4f; b=%.4f м; ограниченный пик μ=%.4f.", name, p.h, p.h5, p.l1, p.l2, p.contrib1, p.contrib2, p.raw, p.b, p.peak)
	}
	note := explain("Левый перепад (Б.8)", l) + " " + explain("Правый перепад (Б.8)", r) + fmt.Sprintf(" Б.9: m₃=%.4f; фон 1−2m₃=%.4f; b₁=%.4f м; b₂=%.4f м; l₃=%.4f м.", m3, 1-2*m3, l.b, r.b, g.Middle.Span)
	if v.overlap > 0 {
		note += fmt.Sprintf(" b₃=b₁+b₂−l₃=%.4f м; μ′₁=%.4f; μ′₂=%.4f по (Б.7)–(Б.9).", v.overlap, v.leftAtOverlap, v.rightAtOverlap)
		if v.envelope {
			note += " b₃ превышает ширину одного из мешков: принята огибающая двух эпюр."
		} else {
			note += " Зоны перекрываются; вариант 2 рисунка Б.12."
		}
	} else {
		note += " Зоны не перекрываются; вариант 1 рисунка Б.12."
	}
	c := snowCase("Местная нагрузка двух перепадов (Б.9)", "СП 20.13330.2016, Б.9, рисунок Б.12", note, v.intervals...)
	c.LocalRoof = &g.Middle
	c.RoofGroup = "Пониженное покрытие"
	c.StepDrift = true
	out = append(out, c)
	return out, nil
}

// New B.9 dimensioned geometry schematic; existing approved assets are unchanged.
func snowDoubleStepImage(g SnowDoubleStep) ([]byte, error) {
	f := newSnowFigure()
	parts := []SnowRoofPart{g.Left, g.Middle, g.Right}
	total := g.Left.Span + g.Middle.Span + g.Right.Span
	if total <= 0 {
		return nil, fmt.Errorf("Не заданы длины покрытий")
	}
	const x0, x1, base = 80, 1320, 342
	maxZ := math.Max(g.Left.EdgeLevel+math.Abs(g.Left.Rise), math.Max(g.Right.EdgeLevel+math.Abs(g.Right.Rise), g.Middle.EdgeLevel+math.Abs(g.Middle.Rise)))
	if maxZ <= 0 {
		maxZ = 1
	}
	x := func(v float64) int { return x0 + int(v/total*(x1-x0)) }
	y := func(v float64) int { return base - int(v/maxZ*240) }
	pos := 0.
	for i, p := range parts {
		start, end := pos, pos+p.Span
		z := p.EdgeLevel
		profile := func(t float64) float64 {
			switch p.Shape {
			case "mono":
				if i == 0 {
					return z + math.Tan(p.resolvedAngle()*math.Pi/180)*p.Span*(1-t)
				}
				return z + math.Tan(p.resolvedAngle()*math.Pi/180)*p.Span*t
			case "gable", "multi_gable", "shed":
				n := 1
				if p.Count > 1 {
					n = p.Count
				}
				u := math.Mod(t*float64(n), 1)
				return z + math.Abs(p.Rise)*(1-math.Abs(2*u-1))
			case "vault", "multi_vault":
				n := 1
				if p.Count > 1 {
					n = p.Count
				}
				u := math.Mod(t*float64(n), 1)
				l := p.Span / float64(n)
				if p.Rise <= 0 {
					return z
				}
				R := l*l/(8*p.Rise) + p.Rise/2
				return z + math.Sqrt(math.Max(0, R*R-l*l*(u-.5)*(u-.5))) - (R - p.Rise)
			default:
				return z
			}
		}
		for j := 0; j < 120; j++ {
			a, b := float64(j)/120, float64(j+1)/120
			f.line(x(start+p.Span*a), y(profile(a)), x(start+p.Span*b), y(profile(b)), snowInk)
		}
		f.line(x(start), y(profile(0)), x(start), base, snowInk)
		f.line(x(end), y(profile(1)), x(end), base, snowInk)
		f.dim(x(start), x(end), 407, fmt.Sprintf("l%d=%s", []int{1, 3, 2}[i], decimalInput(p.Span, 2)))
		pos = end
	}
	f.line(x0, base, x1, base, snowInk)
	f.text(80, 24, 5, "Б.9. Два перепада высот", snowInk)
	f.text(80, 72, 4, "h₁="+decimalInput(g.Left.EdgeLevel-g.Middle.EdgeLevel, 3)+" м; h₂="+decimalInput(g.Right.EdgeLevel-g.Middle.EdgeLevel, 3)+" м", snowInk)
	return f.png()
}

func snowDoubleStepGroupRule(s SnowCalc) string {
	if s.Shape == "double_step" {
		return snowDoubleStepRule
	}
	return snowStepConcurrence
}

func snowDoubleStepInputRows(g SnowDoubleStep) [][]string {
	rows := [][]string{}
	for i, p := range []SnowRoofPart{g.Left, g.Middle, g.Right} {
		label := []string{"Левое верхнее", "Пониженное", "Правое верхнее"}[i]
		rows = append(rows, []string{label, snowShapeTitle(p.Shape)}, []string{label + ": L, м", decimalInput(p.Span, 3)}, []string{label + ": B, м", decimalInput(p.Width, 3)}, []string{label + ": отметка кромки Z, м", decimalInput(p.EdgeLevel, 3)})
		if p.Shape != "flat" {
			rows = append(rows, []string{label + ": α, ° / f, м", decimalInput(p.resolvedAngle(), 3) + " / " + decimalInput(p.Rise, 3)})
		}
	}
	return append(rows, []string{"Перепады h₁ / h₂, м", decimalInput(g.Left.EdgeLevel-g.Middle.EdgeLevel, 3) + " / " + decimalInput(g.Right.EdgeLevel-g.Middle.EdgeLevel, 3)}, []string{"Пониженное покрытие — навес", yesSnow(g.MiddleCanopy)})
}

func snowB9IsLocal(c SnowCase) bool { return c.StepDrift && strings.Contains(c.Source, "Б.9") }
