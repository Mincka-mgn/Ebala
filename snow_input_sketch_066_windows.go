//go:build windows

package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
)

// Fixed teaching geometry. Only labels depend on the values in the edit fields.
type snowInputSketch struct {
	shape, suffix                                string
	height, span, width, slope, a, hf, ff, count string
	angle                                        bool
	report                                       bool
	reportAlpha, reportRise                      string
}

func snowInputLabel(name, value, unit string) string {
	value = strings.TrimSpace(value)
	if _, e := parseNumber(value); e != nil {
		return name
	}
	return name + " = " + value + unit
}

func snowInputRoofData(shape string, right, pair bool) snowInputSketch {
	v := snowInputSketch{shape: shape}
	h, l, b, sm, sv, a, hf, ff := snowRoofHeight, snowSpan, snowWidth, snowSlopeMode, snowSlopeValue, snowSkylightA, snowStep, snowLanternRise
	if right {
		h, l, b, sm, sv, a, hf, ff = snowRoofLLevel, snowRoofLSpan, snowUpper, snowRoofLMode, snowRoofLValue, snowRightA, snowRightHF, snowRightLanternRise
	}
	if pair {
		v.suffix = "₁"
		if right {
			v.suffix = "₂"
		}
	}
	v.height, v.span, v.width, v.slope = get(h), get(l), get(b), get(sv)
	v.a, v.hf, v.ff, v.count = get(a), get(hf), get(ff), get(snowCount)
	if shape == "skylight" {
		mode := snowLanternMode
		if right {
			mode = snowRightLanternMode
		}
		if n, e := snowLanternRiseValue(a, ff, mode); e == nil {
			v.ff = decimalInput(n, 3)
		} else if snowSel(mode) == 1 {
			v.ff = ""
		}
	}
	v.angle = snowSel(sm) == 0 && shape != "vault" && shape != "multi_vault" && shape != "dome"
	return v
}

func snowInputGeometryImage(v snowInputSketch) ([]byte, error) {
	if snowCADTemplate(v.shape) != nil {
		return snowCADImage(v)
	}
	if v.shape == "skylight" {
		return snowLanternCADImage(v)
	}
	f := newSnowFigure()
	// Reserve a separate bottom band for the note and the dimension chain.
	f.img = image.NewRGBA(image.Rect(0, 0, 1400, 540))
	draw.Draw(f.img, f.img.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	label := func(name, value, unit string) string { return snowInputLabel(name+v.suffix, value, unit) }
	center := func(x, y int, t string) { snowParapetCentered(f, x, y, 4, t) }
	hDim := func(x1, x2, y, from int, t string) {
		f.line(x1, from, x1, y+10, snowDim)
		f.line(x2, from, x2, y+10, snowDim)
		f.line(x1, y, x2, y, snowDim)
		snowParapetTick(f, x1, y)
		snowParapetTick(f, x2, y)
		center((x1+x2)/2, y-53, t)
	}
	vDim := func(x, y1, y2, from int, t string, left bool) {
		f.line(from, y1, x, y1, snowDim)
		f.line(from, y2, x, y2, snowDim)
		f.line(x, y1, x, y2, snowDim)
		snowParapetTick(f, x, y1)
		snowParapetTick(f, x, y2)
		tx := x + 10
		if left {
			tx = x - 10 - snowCaptionWidth(t, 4)
		}
		if tx < 5 {
			tx = 5
		}
		f.text(tx, (y1+y2)/2-22, 4, t, snowInk)
	}
	const x0, x1, eave, crest, ground = 260, 1050, 270, 175, 365
	const dx, dy = 100, -55
	round := v.shape == "cone" || v.shape == "dome"
	type pt struct{ x, y int }
	roof := []pt{{x0, eave}, {x1, eave}}
	mid := (x0 + x1) / 2
	spanEnd := x1
	peak := crest
	switch v.shape {
	case "flat":
		peak = eave
	case "mono":
		roof = []pt{{x0, eave}, {x1, crest}}
	case "gable", "cone":
		roof = []pt{{x0, eave}, {mid, crest}, {x1, eave}}
	case "vault", "dome":
		roof = nil
		for j := 0; j <= 40; j++ {
			t := float64(j) / 40
			roof = append(roof, pt{x0 + int(t*(x1-x0)), eave - int(float64(eave-crest)*math.Sin(math.Pi*t))})
		}
	case "skylight":
		a, b := mid-135, mid+135
		roof = []pt{{x0, eave}, {a, crest}, {a, crest - 65}, {mid, crest - 100}, {b, crest - 65}, {b, crest}, {x1, eave}}
	case "multi_gable", "multi_vault", "shed":
		roof = nil
		spanEnd = x0 + (x1-x0)/3
		for i := 0; i < 3; i++ {
			a := x0 + (x1-x0)*i/3
			b := x0 + (x1-x0)*(i+1)/3
			switch v.shape {
			case "multi_gable":
				roof = append(roof, pt{a, eave}, pt{(a + b) / 2, crest}, pt{b, eave})
			case "multi_vault":
				for j := 0; j <= 24; j++ {
					t := float64(j) / 24
					roof = append(roof, pt{a + int(t*float64(b-a)), eave - int(float64(eave-crest)*math.Sin(math.Pi*t))})
				}
			case "shed":
				roof = append(roof, pt{a, eave}, pt{b, crest}, pt{b, eave})
			}
		}
	}
	drawRoof := func(ox, oy int) {
		for i := 1; i < len(roof); i++ {
			a, b := roof[i-1], roof[i]
			f.line(a.x+ox, a.y+oy, b.x+ox, b.y+oy, snowInk)
			f.line(a.x+ox, a.y+oy+1, b.x+ox, b.y+oy+1, snowInk)
		}
	}
	if !round {
		drawRoof(dx, dy)
		for _, i := range []int{0, len(roof) - 1} {
			p := roof[i]
			f.line(p.x, p.y, p.x+dx, p.y+dy, snowInk)
		}
	} else {
		// Elevation of the reservoir, including its cylindrical wall.
		f.line(x0, eave, x0, ground, snowInk)
		f.line(x1, eave, x1, ground, snowInk)
	}
	drawRoof(0, 0)
	f.line(x0, eave, x0, ground, snowInk)
	f.line(x1, roof[len(roof)-1].y, x1, ground, snowInk)
	f.line(x0-15, ground, x1+15, ground, snowInk)
	if !round {
		f.line(x1+dx, roof[len(roof)-1].y+dy, x1+dx, ground+dy, snowInk)
		f.line(x1, ground, x1+dx, ground+dy, snowInk)
		// Longitudinal B dimension in the oblique projection.
		b0x, b0y, b1x, b1y := x1+43, ground+25, x1+dx+43, ground+dy+25
		f.line(x1, ground, b0x, b0y, snowDim)
		f.line(x1+dx, ground+dy, b1x, b1y, snowDim)
		f.line(b0x, b0y, b1x, b1y, snowDim)
		snowParapetTick(f, b0x, b0y)
		snowParapetTick(f, b1x, b1y)
		center(1215, 340, label("B", v.width, " м"))
	}
	spanName := "L"
	if round {
		spanName = "D"
	}
	if v.shape == "shed" {
		spanName = "l"
	}
	hDim(x0, spanEnd, 430, ground, label(spanName, v.span, " м"))
	// H is the highest point of the main roof, excluding the lantern.
	href := mid
	if v.shape == "flat" {
		href = x0
	}
	if v.shape == "mono" {
		href = x1
	}
	if v.shape == "skylight" {
		href = mid - 135
	}
	if strings.HasPrefix(v.shape, "multi_") || v.shape == "shed" {
		href = (x0 + spanEnd) / 2
		if v.shape == "shed" {
			href = spanEnd
		}
	}
	vDim(220, peak, ground, href, label("H", v.height, " м"), true)
	if v.shape != "flat" && v.shape != "shed" {
		if v.angle {
			f.line(x0, eave, x0+108, eave, snowDim)
			for j := 0; j < 20; j++ {
				a := float64(j) / 20 * .45
				b := float64(j+1) / 20 * .45
				f.line(x0+int(80*math.Cos(a)), eave-int(80*math.Sin(a)), x0+int(80*math.Cos(b)), eave-int(80*math.Sin(b)), snowDim)
			}
			value := v.slope
			if v.report {
				value = v.reportAlpha
			}
			f.text(x0+105, eave-15, 4, label("α", value, "°"), snowInk)
		} else {
			value := v.slope
			if v.report {
				value = v.reportRise
			}
			vDim(1120, crest, eave, mid, label("f", value, " м"), false)
		}
	}
	if v.shape == "skylight" {
		a, b := mid-135, mid+135
		hDim(a, b, 65, crest-65, label("lф", v.a, " м"))
		vDim(a-75, crest-65, crest, a, label("hф", v.hf, " м"), true)
		vDim(b+55, crest-100, crest-65, b, label("fф", v.ff, " м"), false)
	}
	if strings.HasPrefix(v.shape, "multi_") || v.shape == "shed" {
		center(mid, 35, snowInputLabel("n", v.count, ""))
	}
	if v.shape == "mono" {
		center(mid, 25, "При отрицательном уклоне направление обратное")
	}

	return f.png()
}

func snowInputGapImage(value string) ([]byte, error) {
	f := newSnowFigure()
	f.line(300, 170, 550, 170, snowInk)
	f.line(550, 170, 550, 340, snowInk)
	f.line(850, 250, 1100, 250, snowInk)
	f.line(850, 250, 850, 340, snowInk)
	f.line(550, 340, 550, 390, snowDim)
	f.line(850, 340, 850, 390, snowDim)
	f.line(550, 380, 850, 380, snowDim)
	snowParapetTick(f, 550, 380)
	snowParapetTick(f, 850, 380)
	snowParapetCentered(f, 700, 330, 5, snowInputLabel("δ", value, " м"))
	snowParapetCentered(f, 700, 70, 5, "Разрыв между покрытиями")
	return f.png()
}

func snowPaintInputGeometry(dc uintptr, x, y, w, h int, shape string) bool {
	pair := false
	right := ""
	if i := snowSel(snowRoofLShape); i > 0 && i <= 5 && (shape == "flat" || shape == "mono" || shape == "gable" || shape == "vault" || shape == "skylight") {
		right = []string{"", "flat", "mono", "gable", "vault", "skylight"}[i]
		pair = true
	}
	l, e := snowPreviewGeometry(snowInputRoofData(shape, false, pair))
	if e != nil {
		return false
	}
	if !pair {
		return snowPaintPNG(dc, x, y, w, h, l)
	}
	r, e := snowPreviewGeometry(snowInputRoofData(right, true, true))
	if e != nil {
		return false
	}
	g, e := snowPreviewPair(snowInputRoofData(shape, false, true), snowInputRoofData(right, true, true), get(snowRightGap))
	if e != nil {
		return false
	}
	topH := h / 7
	remain := h - topH
	c := snowPaintPNG(dc, x, y, w, topH, g)
	a := snowPaintPNG(dc, x, y+topH, w, remain/2, l)
	b := snowPaintPNG(dc, x, y+topH+remain/2, w, remain-remain/2, r)
	return a && b && c
}

func snowInputPairLabel(name string, i int) string {
	if name == "Уклон фонаря" {
		return "Уклон покрытия фонаря"
	}
	t := map[string]string{"lф": " (ширина фонаря)", "hф": " (высота стенки фонаря)"}[name]
	return fmt.Sprintf("%s%s, м%s", name, []string{"", "₁", "₂"}[i], t)
}
