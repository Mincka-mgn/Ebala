package main

import (
	"fmt"
	"math"
	"strings"
)

// Report-only notation. No calculation values or saved geometry are changed.
func wind06910AeroSymbol(i WindInput) string {
	if i.AeroTable == "manual" {
		return "c"
	}
	if i.Geometry == "free_wall" || i.AeroTable == "В.1" {
		return "cₓ"
	}
	if i.Geometry == "building" {
		return "cₑ"
	}
	return "c"
}
func wind06910AeroExplanation(i WindInput) string {
	switch wind06910AeroSymbol(i) {
	case "cₓ":
		return "В формуле (11.2) c = cₓ — аэродинамический коэффициент лобового сопротивления отдельно стоящей стены по В.1.1 СП 20.13330.2016."
	case "cₑ":
		return "В формуле (11.2) c = cₑ — коэффициент внешнего давления на стены и покрытие здания по В.1.2 СП 20.13330.2016."
	default:
		return "В формуле (11.2) используется аэродинамический коэффициент c, указанный для расчётной поверхности."
	}
}

// Dimension diagram is explicitly schematic. Only the numbers are scaled
// to the actual input; an existing normative zoning plan is not replaced.
func wind06910GeometryFigure(i WindInput) ([]byte, error) {
	f := newSnowFigure()
	ink, dim := snowInk, snowDim
	n := wind696Number
	center := func(x, y int, s string) { f.text(x-snowCaptionWidth(s, 4)/2, y, 4, s, ink) }
	line := func(x1, y1, x2, y2 int) {
		for j := -1; j <= 1; j++ {
			f.line(x1, y1+j, x2, y2+j, ink)
		}
	}
	tick := func(x, y int) { f.line(x-6, y+6, x+6, y-6, dim) }
	horiz := func(x1, x2, y, from int, s string) {
		f.line(x1, from, x1, y, dim)
		f.line(x2, from, x2, y, dim)
		f.line(x1, y, x2, y, dim)
		tick(x1, y)
		tick(x2, y)
		center((x1+x2)/2, y+12, s)
	}
	vertical := func(x, y1, y2, from int, s string, at int) {
		f.line(from, y1, x, y1, dim)
		f.line(from, y2, x, y2, dim)
		f.line(x, y1, x, y2, dim)
		tick(x, y1)
		tick(x, y2)
		f.text(x+12, at, 4, s, ink)
	}
	center(310, 10, "План")
	x1, x2, y1, y2 := 150, 545, 115, 300
	line(x1, y1, x2, y1)
	line(x2, y1, x2, y2)
	line(x2, y2, x1, y2)
	line(x1, y2, x1, y1)
	if i.RoofRise > 0 {
		line(x1, (y1+y2)/2, x2, (y1+y2)/2)
		center(310, (y1+y2)/2-36, "Конёк")
	}
	horiz(x1, x2, 350, y2, "B = "+n(i.Depth)+" м")
	vertical(130, y1, y2, x1, "", y1)
	f.text(12, 185, 3, "L = "+n(i.Rho)+" м", ink)
	center(980, 10, "Поперечный разрез")
	left, right, ground, top := 815, 1050, 365, 90
	eave := top
	if i.RoofRise > 0 {
		eave = top + 95
	}
	line(left, ground, right, ground)
	line(left, ground, left, eave)
	line(right, ground, right, eave)
	if i.RoofRise > 0 {
		line(left, eave, (left+right)/2, top)
		line((left+right)/2, top, right, eave)
	} else {
		line(left, top, right, top)
	}
	horiz(left, right, 397, ground, "L = "+n(i.Rho)+" м")
	// Overall height at left of section, the two component heights at right.
	f.line((left+right)/2, top, 755, top, dim)
	f.line(left, ground, 755, ground, dim)
	f.line(755, top, 755, ground, dim)
	tick(755, top)
	tick(755, ground)
	f.text(590, 200, 3, "h = "+n(i.Height)+" м", ink)
	if i.RoofRise > 0 {
		vertical(1090, eave, ground, right, "h−f = "+n(i.Height-i.RoofRise)+" м", 245)
		vertical(1090, top, eave, right, "f = "+n(i.RoofRise)+" м", 105)
	} else if i.RoofRise == 0 {
		f.text(1065, 130, 4, "f = 0 м", ink)
		f.text(1065, 175, 4, "h−f = "+n(i.Height)+" м", ink)
	}
	return f.png()
}

func wind06910ZoneGeometry(i WindInput, v WindVariant) string {
	n := wind696Number
	var b strings.Builder
	p := func(s string) { b.WriteString(snowWordParagraph(s)) }
	f := func(s string) { b.WriteString(word68Math(s)) }
	d, bb, e := v.AlongM, v.AcrossM, v.E
	p("Для геометрии зон на рисунках В.3 и В.4 СП 20.13330.2016 используем другие обозначения: b — поперечный размер (d из п. 11.1.5), d — продольный размер вдоль ветра, h — полная высота. Размеры всех участков ограничены фактическими габаритами.")
	f("b=" + n(bb) + " м; d=" + n(d) + " м")
	f("e=min@d{b;2h}=min@d{" + n(bb) + ";" + n(2*i.Height) + "}=" + n(e) + " м")
	p("Для стен l с индексом зоны — длина одного участка. Зоны нулевой длины в схеме и таблицах отсутствуют.")
	for _, z := range v.Zones {
		if z.Surface == "roof" {
			continue
		}
		length := z.To - z.From
		var expr string
		switch z.Code {
		case "D", "E":
			expr = "b"
		case "A":
			expr = "min@d{d;@f{e}{5}}=min@d{" + n(d) + ";" + n(e/5) + "}"
		case "B":
			expr = "min@d{d;e}−@s{l}{A}"
		case "C":
			expr = "d−@s{l}{A}−@s{l}{B}"
		default:
			continue
		}
		f("@s{l}{" + z.Code + "}=" + expr + "=" + n(length) + " м")
	}
	alt := ""
	for _, z := range v.Zones {
		if z.Surface == "roof" {
			alt = z.Alternative
			break
		}
	}
	if alt == "" { // A legacy case may use an empty alternative label.
		found := false
		for _, z := range v.Zones {
			if z.Surface == "roof" {
				found = true
				break
			}
		}
		if !found {
			return b.String()
		}
	}
	p("Для кровли b с индексом зоны — ширина одного участка поперёк ветра, d с индексом зоны — его протяжённость вдоль ветра в горизонтальной проекции. Размеры относятся к плану ниже; участки с нулевой площадью не образуются.")
	u, w, t := math.Min(e/10, d), math.Min(e/4, bb/2), math.Min(e/2, d)
	if v.ID == "CROSS" {
		u = math.Min(e/10, d/2)
		p("Рисунок В.4а. Вспомогательные размеры u и v:")
		f("u=min@d{@f{e}{10};@f{d}{2}}=min@d{" + n(e/10) + ";" + n(d/2) + "}=" + n(u) + " м")
	} else {
		p("Рисунок В.4б. Вспомогательные размеры u, v и t:")
		f("u=min@d{@f{e}{10};d}=min@d{" + n(e/10) + ";" + n(d) + "}=" + n(u) + " м")
		f("t=min@d{@f{e}{2};d}=" + n(t) + " м")
	}
	f("v=min@d{@f{e}{4};@f{b}{2}}=min@d{" + n(e/4) + ";" + n(bb/2) + "}=" + n(w) + " м")
	for _, z := range v.Zones {
		if z.Surface != "roof" || z.Alternative != alt || len(z.Rectangles) == 0 {
			continue
		}
		r := z.Rectangles[0]
		var width, depth string
		if v.ID == "CROSS" {
			switch z.Code {
			case "F":
				width, depth = "v", "u"
			case "G":
				width, depth = "b−2v", "u"
			case "H", "I":
				width, depth = "b", "@f{d}{2}−u"
			case "J":
				width, depth = "b", "u"
			}
		} else {
			switch z.Code {
			case "F":
				width, depth = "v", "u"
			case "G":
				width, depth = "@f{b}{2}−v", "u"
			case "H":
				width, depth = "@f{b}{2}", "t−u"
			case "I":
				width, depth = "@f{b}{2}", "d−t"
			}
		}
		if width == "" {
			continue
		}
		p(fmt.Sprintf("Зона %s. Число участков: %d.", z.Code, len(z.Rectangles)))
		f("@s{b}{" + z.Code + "}=" + width + "=" + n(r.Y1-r.Y0) + " м")
		f("@s{d}{" + z.Code + "}=" + depth + "=" + n(r.X1-r.X0) + " м")
	}
	return b.String()
}

func snow06910HeightLabel(shape, symbol string) string {
	var name string
	switch shape {
	case "flat":
		name = "Высота от земли до плоского покрытия"
	case "mono":
		name = "Высота от земли до верхней кромки односкатного покрытия"
	case "vault", "multi_vault", "cone", "dome", "sphere_cone":
		name = "Высота от земли до вершины покрытия"
	case "step":
		name = "Высота верхнего покрытия"
	case "skylight":
		name = "Высота верхней точки основного покрытия"
	case "shed":
		name = "Высота до верхней кромки шеда"
	default:
		name = "Высота до конька"
	}
	return name + " " + symbol + ", м"
}
