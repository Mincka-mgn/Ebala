package main

import (
	"fmt"
	"image/color"
	"math"
)

type snowAssemblyPoint struct{ x, z float64 }
type snowAssemblySection struct {
	start, end float64
	profile    []snowAssemblyPoint
}

func snowAssemblySections(a SnowRoofAssembly) ([]snowAssemblySection, error) {
	if err := a.validateTopology(); err != nil {
		return nil, err
	}
	out := make([]snowAssemblySection, 0, len(a.Spans))
	offset := 0.
	for i, span := range a.Spans {
		span = span.resolved()
		p := span.Roof
		if !num(p.Span) || p.Span <= 0 || !num(p.RoofHeight) || p.RoofHeight <= 0 || !num(p.Rise) {
			return nil, fmt.Errorf("Кровля %d: для схемы нужны размеры и отметка", i+1)
		}
		mid := p.Span / 2
		edge := p.RoofHeight - math.Abs(p.Rise)
		section := snowAssemblySection{start: offset, end: offset + p.Span}
		add := func(x, z float64) {
			section.profile = append(section.profile, snowAssemblyPoint{x + offset, z})
		}
		vaultZ := func(x float64) float64 {
			radius := (mid*mid + p.Rise*p.Rise) / (2 * p.Rise)
			d := math.Sqrt(math.Max(0, radius*radius-(x-mid)*(x-mid)))
			return p.RoofHeight - (x-mid)*(x-mid)/(radius+d)
		}
		arc := func(left, right float64, nodes int) {
			for j := 0; j <= nodes; j++ {
				x := left + (right-left)*float64(j)/float64(nodes)
				add(x, vaultZ(x))
			}
		}
		switch p.Shape {
		case "flat", "mono":
			add(0, snowEdgeAtAbutment(p, false))
			add(p.Span, snowEdgeAtAbutment(p, true))
		case "gable":
			add(0, edge)
			add(mid, p.RoofHeight)
			add(p.Span, edge)
		case "vault":
			if p.Rise <= 0 || p.Rise > mid {
				return nil, fmt.Errorf("Кровля %d: неверная стрела свода", i+1)
			}
			arc(0, p.Span, 48)
		case "skylight":
			if p.SkylightWidth <= 0 || p.SkylightWidth >= p.Span || p.LanternHeight <= 0 || p.LanternRise < 0 ||
				!num(p.SkylightWidth) || !num(p.LanternHeight) || !num(p.LanternRise) {
				return nil, fmt.Errorf("Кровля %d: неверные размеры фонаря", i+1)
			}
			u, v := (p.Span-p.SkylightWidth)/2, (p.Span+p.SkylightWidth)/2
			z := p.RoofHeight
			if span.LanternBase == "vault" {
				if p.Rise <= 0 || p.Rise > mid {
					return nil, fmt.Errorf("Кровля %d: неверная стрела свода под фонарём", i+1)
				}
				arc(0, u, 24)
				z = vaultZ(u)
			} else {
				z = p.RoofHeight - math.Abs(p.Rise)*p.SkylightWidth/p.Span
				add(0, edge)
				add(u, z)
			}
			top := z + p.LanternHeight
			add(u, top)
			add(mid, top+p.LanternRise)
			add(v, top)
			if span.LanternBase == "vault" {
				arc(v, p.Span, 24)
			} else {
				add(v, z)
				add(p.Span, edge)
			}
		}
		out = append(out, section)
		offset += p.Span
		if i < len(a.Joins) {
			offset += a.Joins[i].Gap
		}
	}
	return out, nil
}

func snowAssemblyDrawSections(f *snowFigure, a SnowRoofAssembly, px func(float64) int, top, bottom, pair int) error {
	sections, err := snowAssemblySections(a)
	if err != nil {
		return err
	}
	low, high := math.Inf(1), math.Inf(-1)
	for _, section := range sections {
		for _, p := range section.profile {
			low = math.Min(low, p.z)
			high = math.Max(high, p.z)
		}
	}
	scaleZ := math.Min(float64(bottom-top)/math.Max(1, high-low), math.Max(1, float64(px(sections[len(sections)-1].end)-px(0))/sections[len(sections)-1].end))
	py := func(z float64) int { return bottom - int((z-low)*scaleZ) }
	for i, section := range sections {
		ink := snowInk
		if pair >= 0 && (i == pair || i == pair+1) {
			ink = color.RGBA{0, 80, 155, 255}
		}
		for j := 1; j < len(section.profile); j++ {
			u, v := section.profile[j-1], section.profile[j]
			f.line(px(u.x), py(u.z), px(v.x), py(v.z), ink)
			f.line(px(u.x), py(u.z)+1, px(v.x), py(v.z)+1, ink)
		}
		if i > 0 && a.Joins[i-1].Gap == 0 {
			previous := sections[i-1].profile
			z0, z1 := previous[len(previous)-1].z, section.profile[0].z
			f.line(px(section.start), py(z0), px(section.start), py(z1), snowDim)
		}
		label := fmt.Sprintf("%d · %s м", i+1, decimalInput(section.end-section.start, 2))
		if px(section.end)-px(section.start) < 120 {
			label = fmt.Sprint(i + 1)
		}
		f.text(px((section.start+section.end)/2)-snowCaptionWidth(label, 2)/2, bottom+18, 2, label, ink)
	}
	return nil
}

func snowAssemblyReportRows(a SnowRoofAssembly) [][]string {
	rows := make([][]string, 0, len(a.Spans)*4)
	offset := 0.
	for i, sp := range a.Spans {
		p := sp.Roof
		if i > 0 {
			j := a.Joins[i-1]
			l := a.Spans[i-1].Roof
			h := snowEdgeAtAbutment(p, false) - snowEdgeAtAbutment(l, true)
			rows = append(rows, []string{fmt.Sprintf("Сопряжение %d–%d", i, i+1), fmt.Sprintf("Разрыв %s м; изменение отметки кромки %+g м", decimalInput(j.Gap, 3), h)})
			offset += j.Gap
		}
		shape := snowShapeTitle(p.Shape)
		if p.Shape == "skylight" {
			base := sp.LanternBase
			if base == "" {
				base = "gable"
			}
			shape += " / " + snowShapeTitle(base)
		}
		rows = append(rows, []string{fmt.Sprintf("Кровля %d", i+1), shape},
			[]string{"Геометрия", fmt.Sprintf("x = %s…%s м; L = %s м; B = %s м; H = %s м", decimalInput(offset, 3), decimalInput(offset+p.Span, 3), decimalInput(p.Span, 3), decimalInput(p.Width, 3), decimalInput(p.RoofHeight, 3))},
			[]string{"Профиль", fmt.Sprintf("α = %s°; подъём %s м; условия п. 10.10: %s", decimalInput(p.Angle, 3), decimalInput(p.Rise, 3), yesSnow(p.WarmRoof))})
		if p.Shape == "skylight" {
			rows = append(rows, []string{"Продольный фонарь", fmt.Sprintf("a = %s м; hф = %s м; fф = %s м", decimalInput(p.SkylightWidth, 3), decimalInput(p.LanternHeight, 3), decimalInput(p.LanternRise, 3))})
		}
		offset += p.Span
	}
	return rows
}

func snowAssemblyReportCoefficients(s SnowCalc) []string {
	var out []string
	for i, sp := range s.RoofAssembly.Spans {
		p := sp.Roof
		if p.Shape != "skylight" {
			continue
		}
		x := snowPartCalc(s, p)
		f := snowLanternFactors(x)
		out = append(out, fmt.Sprintf("Кровля %d, Б.3, формула (Б.2): b = %s м, b₁ = %s м, μ₁ = 0,8; μ₂ = 1 + 0,1a/b = %s; μ₃ = min(1 + 0,5a/b₁; 4; 3h₁/Sg) = %s.", i+1,
			decimalInput(f.b, 4), decimalInput(f.b1, 4), decimalInput(f.mu2, 4), decimalInput(f.mu3, 4)))
		if f.mu3 < 1 {
			out = append(out, fmt.Sprintf("Кровля %d, вариант 2: по формуле СП и отдельно с μ₃ = 1 в зонах накопления по Н-01.2.", i+1))
		}
	}
	return out
}

func snowAssemblyGeometryImage(a SnowRoofAssembly, pair int) ([]byte, error) {
	sections, err := snowAssemblySections(a)
	if err != nil {
		return nil, err
	}
	length := sections[len(sections)-1].end
	f := newSnowFigure()
	x := func(v float64) int { return 85 + int(v/length*1225) }
	if err := snowAssemblyDrawSections(f, a, x, 55, 285, pair); err != nil {
		return nil, err
	}
	f.text(85, 385, 3, fmt.Sprintf("Общая ширина %s м; отметки кромок %s / %s м", decimalInput(length, 2),
		decimalInput(sections[0].profile[0].z, 2), decimalInput(sections[len(sections)-1].profile[len(sections[len(sections)-1].profile)-1].z, 2)), snowInk)
	return f.png()
}
