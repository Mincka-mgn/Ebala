//go:build windows

package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
)

// Geometry imported from the user's Фонарь.dxf model space, including
// the anonymous dimension blocks. Coordinates have one uniform transform.
// No calculation-dependent geometry is generated here.
var snowLanternCADOutline = [][4]int{
	{298, 564, 550, 452}, {540, 437, 540, 397}, {540, 397, 540, 353}, {540, 353, 624, 307}, {624, 307, 708, 353}, {708, 353, 708, 437}, {550, 452, 802, 564}, {689, 247, 773, 202}, {773, 202, 857, 247}, {857, 247, 857, 331}, {298, 672, 298, 564}, {802, 672, 802, 564}, {298, 672, 802, 672}, {802, 672, 1055, 492}, {1055, 492, 1055, 384}, {298, 564, 540, 392}, {540, 353, 689, 247}, {624, 307, 689, 261}, {689, 261, 773, 202}, {708, 353, 857, 247}, {708, 437, 857, 331}, {802, 564, 1055, 384}, {372, 531, 550, 452}, {624, 400, 708, 437}, {624, 400, 540, 437}, {550, 452, 624, 400}, {857, 296, 1055, 384},
}
var snowLanternCADDimensions = [][4]int{
	{544, 452, 128, 452}, {292, 672, 128, 672}, {140, 476, 140, 544}, {140, 648, 140, 580}, {298, 564, 513, 564}, {497, 549, 497, 546}, {497, 546, 497, 542}, {497, 542, 496, 539}, {496, 539, 496, 536}, {496, 536, 495, 532}, {495, 532, 495, 529}, {495, 529, 494, 526}, {494, 526, 494, 523}, {494, 523, 493, 519}, {493, 519, 492, 516}, {492, 516, 491, 513}, {491, 513, 490, 510}, {490, 510, 489, 506}, {489, 506, 488, 503}, {488, 503, 487, 500}, {487, 500, 486, 497}, {802, 680, 802, 761}, {298, 680, 298, 761}, {772, 746, 328, 746}, {1060, 498, 1116, 578}, {806, 678, 862, 758}, {1083, 583, 878, 728}, {864, 331, 1145, 331}, {864, 247, 1145, 247}, {1130, 301, 1130, 277}, {864, 247, 1145, 247}, {780, 202, 1145, 202}, {1130, 277, 1130, 307}, {1130, 172, 1130, 142}, {1130, 247, 1130, 202}, {857, 240, 857, 92}, {689, 240, 689, 92}, {827, 107, 719, 107}, {542, 452, 245, 452}, {290, 564, 245, 564}, {260, 482, 260, 534}, {116, 403, 260, 403}, {260, 403, 260, 452},
}
var snowLanternCADArrows = [][6]int{
	{136, 476, 144, 476, 140, 452}, {136, 648, 144, 648, 140, 672}, {500, 549, 495, 549, 498, 564}, {484, 498, 489, 496, 481, 483}, {772, 741, 772, 751, 802, 746}, {328, 741, 328, 751, 298, 746}, {1080, 579, 1086, 587, 1108, 565}, {875, 724, 881, 732, 854, 746}, {1125, 301, 1135, 301, 1130, 331}, {1125, 277, 1135, 277, 1130, 247}, {1125, 277, 1135, 277, 1130, 247}, {1125, 172, 1135, 172, 1130, 202}, {827, 102, 827, 112, 857, 107}, {719, 102, 719, 112, 689, 107}, {255, 482, 265, 482, 260, 452}, {255, 534, 265, 534, 260, 564},
}

func snowLanternCADLabels(v snowInputSketch) []struct {
	x, y int
	text string
} {
	alpha, rise := "", ""
	if v.angle {
		alpha = v.slope
	} else {
		rise = v.slope
	}
	span, e1 := parseNumber(v.span)
	a, e2 := parseNumber(v.a)
	slope, e3 := parseNumber(v.slope)
	run := snowSlopeRun("skylight", span, a)
	if e1 == nil && e2 == nil && e3 == nil && run > 0 && a >= 0 && slope >= 0 {
		if v.angle && slope < 90 {
			rise = decimalInput(run*math.Tan(slope*math.Pi/180), 3)
		}
		if !v.angle {
			alpha = decimalInput(math.Atan2(slope, run)*180/math.Pi, 3)
		}
	}
	if v.report {
		alpha, rise = v.reportAlpha, v.reportRise
	}
	label := func(k, s, u string) string { return snowInputLabel(k+v.suffix, s, u) }
	return []struct {
		x, y int
		text string
	}{
		{140, 562, label("H", v.height, " м")},
		{546, 523, label("α", alpha, "°")},
		{550, 723, label("L", v.span, " м")},
		{1055, 687, label("B", v.width, " м")},
		{1221, 294, label("hф", v.hf, " м")},
		{1227, 224, label("fф", v.ff, " м")},
		{773, 85, label("lф", v.a, " м")},
		{173, 381, label("f", rise, " м")},
	}
}

func snowLanternCADImage(v snowInputSketch) ([]byte, error) {
	f := newSnowFigure()
	f.img = image.NewRGBA(image.Rect(0, 0, 1400, 865))
	draw.Draw(f.img, f.img.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	for _, l := range snowLanternCADOutline {
		// Respect the heavier CAD outline layer.
		for i := -1; i <= 1; i++ {
			f.line(l[0]+i, l[1], l[2]+i, l[3], snowInk)
			f.line(l[0], l[1]+i, l[2], l[3]+i, snowInk)
		}
	}
	for _, l := range snowLanternCADDimensions {
		f.line(l[0], l[1], l[2], l[3], snowDim)
	}
	for _, p := range snowLanternCADArrows {
		for i := 0; i <= 30; i++ {
			x := p[0] + (p[2]-p[0])*i/30
			y := p[1] + (p[3]-p[1])*i/30
			f.line(x, y, p[4], p[5], snowInk)
		}
	}
	layout := snowCADNewLabelLayout0673(f)
	for _, l := range snowLanternCADLabels(v) {
		if !layout.place(l.x-snowCaptionWidth(l.text, 4)/2, l.y-22, 4, l.text) {
			return nil, fmt.Errorf("нет свободного места для подписи %s", l.text)
		}
	}
	f.text(298, 800, 3, "Схема не в масштабе", snowInk)
	return f.png()
}
