package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"reflect"
	"sort"
	"strings"
)

// Only presentation is deduplicated. The existing snowPresentations is also
// used inside the calculation core to assemble B.3 groups; do not change it.
func snowDisplayViews(s SnowCalc) []SnowLoadView { return snowDisplayViewsMode(s, false) }
func snowReportViews(s SnowCalc) []SnowLoadView {
	return snowDisplayViewsMode(s, s.RightRoof != nil && s.RightRoof.Shape != "none" && s.RoofAssembly == nil)
}
func snowDisplayViewsMode(s SnowCalc, keepDirections bool) []SnowLoadView {
	raw := snowPresentations(s)
	out := make([]SnowLoadView, 0, len(raw))
	for _, v := range raw {
		if strings.Contains(v.Note, "может применяться также в зеркальном отображении") {
			v.Note = strings.ReplaceAll(v.Note, "может применяться также", "должна быть проверена также")
		}
		found := false
		for i := range out {
			if keepDirections {
				break
			}
			if note := snowDisplayEquivalent(s, out[i], v); note != "" {
				snowAppendViewNote(&out[i], note)
				found = true
				break
			}
		}
		if found {
			continue
		}
		if len(v.Cases) == 1 {
			c := v.Cases[0]
			if s.Shape == "cone" || s.Shape == "dome" || s.Shape == "sphere_cone" {
				if lo, hi, ok := snowPartialSectorBounds(c); ok {
					if math.Abs(hi-lo-90) < 1e-8 {
						snowAppendViewNote(&v, "Проверить данное распределение во всех четырёх квадрантах, поворачивая схему вместе с её нагрузкой.")
					}
					if math.Abs(hi-lo-180) < 1e-8 {
						snowAppendViewNote(&v, "Проверить загружение обеих половин покрытия поворотом на 180°.")
					}
				} else if (s.Shape == "cone" || s.Shape == "dome") && len(c.Polar) > 0 {
					snowAppendViewNote(&v, "При неосесимметричном распределении проверить все неблагоприятные направления заноса поворотом схемы.")
				}
			}
			if c.PlanMask != nil {
				snowAppendViewNote(&v, "Предусмотреть также зеркальные положения нагруженной области относительно соответствующих осей покрытия.")
			}
		}
		out = append(out, v)
	}
	// The 0.9/1.1 review case must retain its actual B.1 reference even
	// in the short report and after merging mirror-equivalent views.
	for i := range out {
		for _, c := range out[i].Cases {
			if strings.Contains(c.Source, "Б.1, примечание 1") {
				snowAppendViewNote(&out[i], "Основание: Б.1, примечание 1 СП 20.13330.2016.")
			} else if strings.Contains(c.Source, "Б.1, примечание 2") {
				snowAppendViewNote(&out[i], "Основание: Б.1, примечание 2 СП 20.13330.2016.")
			}
		}
	}
	if s.RoofAssembly == nil {
		var counts [3]int
		for i := range out {
			t := out[i].Title
			if strings.HasPrefix(t, "Загружение ") {
				if p := strings.Index(t, ". "); p >= 0 {
					t = t[p+2:]
				}
			}
			group := 0
			if len(out[i].Cases) > 0 && (s.RightRoof != nil || s.Shape == "step") {
				group = snowContextActive(s, out[i].Cases[0])
			}
			if group > 0 && group < 3 {
				counts[group]++
				name := []string{"", "Левое покрытие", "Правое покрытие"}[group]
				if out[i].RoofGroup != "" {
					physical := out[i].RoofGroup
					if strings.Contains(physical, "Верхнее") || strings.Contains(physical, "Нижнее") {
						out[i].RoofGroup = name + " (" + physical + ")"
					} else {
						out[i].RoofGroup = name
					}
				}
				t = strings.ReplaceAll(t, "Левый пролёт:", "Левое покрытие:")
				t = strings.ReplaceAll(t, "Правый пролёт:", "Правое покрытие:")
				t = strings.ReplaceAll(t, "Верхнее покрытие", name)
				t = strings.ReplaceAll(t, "Нижнее покрытие", name)
				prefix := []string{"", "L", "R"}[group]
				out[i].Title = fmt.Sprintf("Загружение %s%d. %s", prefix, counts[group], snowCleanLoadName0664(t))
			} else {
				out[i].Title = fmt.Sprintf("Загружение %d. %s", i+1, snowCleanLoadName0664(t))
			}
		}
	}
	for i := range out {
		if snowPairInfluence0673(s, out[i]) {
			out[i].MultiSpan = true
			out[i].Title += " (обусловлено многопролётностью)"
			if math.Abs(s.Width-s.RightRoof.Width) > 1e-6 && s.Width > 0 && s.RightRoof.Width > 0 {
				out[i].JointNote = snowJointNote0673
			}
		}
	}
	return out
}

func snowAppendViewNote(v *SnowLoadView, n string) {
	if !strings.Contains(v.Note, n) {
		v.Note = strings.TrimSpace(v.Note + " " + n)
	}
}
func snowSameCE(s SnowCalc, a, b SnowCase) bool {
	x, y := snowCaseCalc(s, a), snowCaseCalc(s, b)
	return math.Abs(x.CE-y.CE) < 1e-10 && math.Abs(x.CT-y.CT) < 1e-10 && math.Abs(x.Gamma-y.Gamma) < 1e-10 && math.Abs(x.Ground-y.Ground) < 1e-10
}
func snowPolarRotation(a, b []SnowPolarPoint, shift float64) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	type key struct {
		r, b int64
		z    int
	}
	makeKey := func(p SnowPolarPoint, delta float64) key {
		angle := math.Mod(p.Beta+delta+720, 360)
		if math.Abs(angle-360) < 1e-7 {
			angle = 0
		}
		return key{int64(math.Round(p.Radius * 1e7)), int64(math.Round(angle * 1e7)), p.Zone}
	}
	m := map[key]float64{}
	for _, p := range a {
		k := makeKey(p, shift)
		if v, ok := m[k]; ok && math.Abs(v-p.Mu) > 1e-9 {
			return false
		}
		m[k] = p.Mu
	}
	seen := map[key]bool{}
	for _, p := range b {
		k := makeKey(p, 0)
		v, ok := m[k]
		if !ok || math.Abs(v-p.Mu) > 1e-9 {
			return false
		}
		seen[k] = true
	}
	return len(seen) == len(m)
}
func snowDisplayEquivalent(s SnowCalc, a, b SnowLoadView) string {
	if s.RoofAssembly != nil || len(a.Cases) == 0 || len(a.Cases) != len(b.Cases) || a.RoofGroup != b.RoofGroup || !reflect.DeepEqual(a.Zones, b.Zones) {
		return ""
	}
	// Rotation of an entire sector is equivalent only when both the radial
	// cut and every polar value (including zone) agree after rotation.
	if (s.Shape == "cone" || s.Shape == "dome" || s.Shape == "sphere_cone") && len(a.Cases) == 1 {
		p, q := a.Cases[0], b.Cases[0]
		lo, hi, ok := snowPartialSectorBounds(p)
		lo2, hi2, ok2 := snowPartialSectorBounds(q)
		if ok && ok2 && p.Source == q.Source && snowSameCE(s, p, q) && math.Abs((hi-lo)-(hi2-lo2)) < 1e-8 && math.Abs(lo-lo2) > 1e-8 && snowNormSameProfile(p.Intervals, q.Intervals) && snowNormSameProfile(p.Cross, q.Cross) && snowPolarRotation(p.Polar, q.Polar, lo2-lo) {
			if math.Abs(hi-lo-90) < 1e-8 {
				return "Проверить данное распределение во всех четырёх квадрантах, поворачивая схему вместе с её нагрузкой."
			}
			if math.Abs(hi-lo-180) < 1e-8 {
				return "Проверить загружение обеих половин покрытия поворотом на 180°."
			}
		}
		return ""
	}
	// A local transverse reflection is valid only on a symmetric roof.
	// In a paired calculation, never interchange different roofs. Reflect
	// the active span alone; its neighbour must be numerically unchanged.
	local := snowCaseCalc(s, a.Cases[0])
	shape := local.Shape
	pair := s.RightRoof != nil && s.RightRoof.Shape != "none" && a.Cases[0].LocalRoof == nil
	side := 0
	if pair {
		side = snowContextActive(s, a.Cases[0])
		if side == 0 || side != snowContextActive(s, b.Cases[0]) || s.StepGap != 0 {
			return ""
		}
		if side == 2 {
			shape = s.RightRoof.Shape
		}
	}
	if shape == "skylight" && len(a.Zones) == 0 {
		return ""
	}
	switch shape {
	case "flat", "gable", "vault", "skylight", "multi_gable", "multi_vault", "hanging":
	default:
		return ""
	}
	// A high wall breaks global symmetry. Ordinary local roof cases may
	// still be reflected; drift cases must never be reflected away from it.
	different := false
	for i, p := range a.Cases {
		q := b.Cases[i]
		if p.Source != q.Source || p.RoofGroup != q.RoofGroup || p.StepDrift || q.StepDrift ||
			p.Sector != nil || q.Sector != nil || p.PlanMask != nil || q.PlanMask != nil || len(p.PlanRegions) > 0 || len(q.PlanRegions) > 0 || len(p.Polar) > 0 || len(q.Polar) > 0 ||
			len(p.Cross) > 0 || len(q.Cross) > 0 || !reflect.DeepEqual(p.LocalRoof, q.LocalRoof) || !snowSameCE(s, p, q) {
			return ""
		}
		if len(p.Intervals) == 0 || len(q.Intervals) == 0 {
			return ""
		}
		if !snowNormSameProfile(p.Intervals, q.Intervals) {
			different = true
		}
		if pair {
			split := s.Span
			pl, pr := snowSplitDisplayIntervals(p.Intervals, split)
			ql, qr := snowSplitDisplayIntervals(q.Intervals, split)
			if len(pl) == 0 || len(pr) == 0 || len(ql) == 0 || len(qr) == 0 {
				return ""
			}
			if side == 1 {
				if !snowNormSameProfile(snowMirrorIntervals(pl, split), ql) || !snowNormSameProfile(pr, qr) {
					return ""
				}
			} else {
				if !snowNormSameProfile(pl, ql) || !snowNormSameProfile(snowMirrorIntervals(pr, 2*split+s.RightRoof.Span), qr) {
					return ""
				}
			}
		} else {
			l := p.Intervals[0].X1 + p.Intervals[len(p.Intervals)-1].X2
			if !snowNormSameProfile(snowMirrorIntervals(p.Intervals, l), q.Intervals) {
				return ""
			}
		}
	}
	if !different {
		return ""
	}
	if shape == "skylight" && len(a.Zones) == 0 {
		return ""
	}
	switch shape {
	case "gable", "skylight":
		return "Данное загружение следует также приложить зеркально относительно конька соответствующей кровли."
	case "vault":
		return "Данное загружение следует также приложить зеркально относительно оси свода."
	default:
		return "Данное загружение следует также приложить зеркально относительно поперечной оси симметрии соответствующего покрытия."
	}
}
func snowSplitDisplayIntervals(p []SnowInterval, x float64) (l, r []SnowInterval) {
	for _, v := range p {
		if v.X2 <= x {
			l = append(l, v)
		} else if v.X1 >= x {
			r = append(r, v)
		} else {
			l = append(l, snowLinearInterval(v.X1, x, v.Mu, v.muAt(x)))
			r = append(r, snowLinearInterval(x, v.X2, v.muAt(x), v.endMu()))
		}
	}
	return
}

// Characteristic limits for drawings: remove redundant boundaries of a
// constant/linear interval; retain actual jumps, not the sampling grid.
func snowDisplayDimensions(s SnowCalc, c SnowCase) []float64 {
	if len(c.Intervals) == 0 {
		return nil
	}
	mn, mx, _ := snowCaseBounds(c)
	d := []float64{mn, mx}
	if p, ok := snowParapetProfile(s, c); ok {
		for _, v := range snowVaultLabelPoints(s, c, p) {
			d = append(d, v.X)
		}
	} else {
		a := c.Intervals
		for i := 1; i < len(a); i++ {
			p, q := a[i-1], a[i]
			jump := math.Abs(p.endMu() - q.Mu)
			if len(a) > 24 && p.MuEnd == nil && q.MuEnd == nil {
				// Dense sampled smooth profiles: keep genuine load cut-offs
				// and large steps; use the established characteristic points.
				if jump > .12*math.Max(1, math.Max(math.Abs(p.Mu), math.Abs(q.Mu))) || (p.Mu == 0) != (q.Mu == 0) {
					d = append(d, q.X1)
				}
				continue
			}
			k1, k2 := 0., 0.
			if p.X2 > p.X1 {
				k1 = (p.endMu() - p.Mu) / (p.X2 - p.X1)
			}
			if q.X2 > q.X1 {
				k2 = (q.endMu() - q.Mu) / (q.X2 - q.X1)
			}
			if jump > 1e-9 || math.Abs(k1-k2) > 1e-8 || math.Abs(p.X2-q.X1) > 1e-8 {
				d = append(d, p.X2, q.X1)
			}
		}
		if len(a) > 24 {
			d = append(d, snowDiagramPoints(c)...)
		}
	}
	if (s.Shape == "multi_gable" || s.Shape == "multi_vault" || s.Shape == "shed") && s.Count > 1 {
		for i := 1; i < s.Count; i++ {
			d = append(d, mn+(mx-mn)*float64(i)/float64(s.Count))
		}
	}
	if s.RightRoof != nil && c.LocalRoof == nil {
		d = append(d, s.Span)
		if s.Shape == "gable" || s.Shape == "vault" {
			d = append(d, s.Span/2)
		}
		if s.RightRoof.Shape == "gable" || s.RightRoof.Shape == "vault" {
			d = append(d, s.Span+s.RightRoof.Span/2)
		}
	} else if s.Shape == "gable" || s.Shape == "vault" {
		d = append(d, (mn+mx)/2)
	}
	if mn < 0 && mx > 0 {
		d = append(d, 0)
	}
	sort.Float64s(d)
	out := []float64{}
	for _, v := range d {
		if v >= mn-1e-8 && v <= mx+1e-8 && (len(out) == 0 || v-out[len(out)-1] > 1e-6) {
			out = append(out, v)
		}
	}
	return out
}
func snowDimensionNote(s SnowCalc, c SnowCase) string {
	if len(c.PlanRegions) > 0 {
		return "Координаты областей: x — поперёк, y — вдоль каждого покрытия."
	}
	d := snowDisplayDimensions(s, c)
	if len(d) < 2 || len(d) > 20 {
		return ""
	}
	v := []string{}
	l := []string{}
	for i, x := range d {
		v = append(v, decimalInput(x, 3))
		if i > 0 {
			l = append(l, decimalInput(x-d[i-1], 3))
		}
	}
	return "Границы x, м: " + strings.Join(v, "; ") + ". Длины участков, м: " + strings.Join(l, "; ") + "."
}

type snowContextPart struct {
	Roof   SnowRoofPart
	Active bool
}
type snowContextPoint struct{ X, Z float64 }

func snowContextParts(s SnowCalc, c SnowCase) []snowContextPart {
	if s.RoofAssembly != nil {
		return nil
	}
	left := SnowRoofPart{Shape: s.Shape, Span: s.Span, Width: s.Width, Angle: s.Angle, Rise: s.Rise, SlopeMode: s.SlopeMode, RoofHeight: s.RoofHeight, SkylightWidth: s.SkylightWidth, LanternHeight: s.H, LanternRise: s.LanternRise}
	if s.Shape == "step" {
		u, l := s.stepRoofs()
		if s.StepWallAtRight {
			left = l
			return []snowContextPart{{left, snowContextActive(s, c) != 2}, {u, snowContextActive(s, c) != 1}}
		}
		return []snowContextPart{{u, snowContextActive(s, c) != 2}, {l, snowContextActive(s, c) != 1}}
	}
	if s.RightRoof != nil && s.RightRoof.Shape != "none" {
		a := snowContextActive(s, c)
		return []snowContextPart{{left, a != 2}, {*s.RightRoof, a != 1}}
	}
	if s.Shape == "skylight" {
		return []snowContextPart{{left, true}}
	}
	return nil
}
func snowContextActive(s SnowCalc, c SnowCase) int {
	t := strings.ToLower(c.RoofGroup + " " + c.Title + " " + c.LanternGroup)
	if strings.Contains(t, "левое покрытие") || strings.Contains(t, "левый пролёт:") {
		return 1
	}
	if strings.Contains(t, "правое покрытие") || strings.Contains(t, "правый пролёт:") {
		return 2
	}
	highLeft := true
	if s.Shape == "step" {
		highLeft = !s.StepWallAtRight
	} else if s.RightRoof != nil {
		l, r := snowPairParts(s)
		highLeft = l.EdgeLevel >= r.EdgeLevel
	}
	if strings.Contains(t, "верхнее покрытие") {
		if highLeft {
			return 1
		}
		return 2
	}
	if strings.Contains(t, "нижнее покрытие") || c.StepDrift {
		if highLeft {
			return 2
		}
		return 1
	}
	return 0
}
func snowContextProfile(p SnowRoofPart) []snowContextPoint {
	h := p.RoofHeight
	if h == 0 {
		h = p.EdgeLevel + math.Abs(p.Rise)
	}
	l := p.Span
	r := math.Abs(p.Rise)
	base := h - r
	switch p.Shape {
	case "flat":
		return []snowContextPoint{{0, h}, {l, h}}
	case "mono":
		if p.resolvedAngle() < 0 {
			return []snowContextPoint{{0, h}, {l, base}}
		}
		return []snowContextPoint{{0, base}, {l, h}}
	case "gable":
		return []snowContextPoint{{0, base}, {l / 2, h}, {l, base}}
	case "vault":
		out := []snowContextPoint{}
		for i := 0; i <= 32; i++ {
			u := float64(i) / 32
			out = append(out, snowContextPoint{l * u, base + r*math.Sin(math.Pi*u)})
		}
		return out
	case "skylight":
		a := math.Min(l, math.Max(0, p.SkylightWidth))
		x1, x2 := (l-a)/2, (l+a)/2
		z := h
		if l > 0 {
			z -= r * a / l
		}
		top := z + p.LanternHeight
		return []snowContextPoint{{0, base}, {x1, z}, {x1, top}, {l / 2, top + p.LanternRise}, {x2, top}, {x2, z}, {l, base}}
	}
	return []snowContextPoint{{0, h}, {l, h}}
}

// drawContext is a deliberately schematic side elevation; actual horizontal
// proportions, relative roof elevations and the labelled step are retained.
func snowDrawContext(s SnowCalc, c SnowCase, x0, y0, w, h int, labels bool, line func(int, int, int, int, uint32), text func(int, int, string, uint32)) bool {
	parts := snowContextParts(s, c)
	if len(parts) == 0 || w < 80 || h < 35 {
		return false
	}
	gap := 0.
	if len(parts) > 1 {
		gap = math.Max(0, s.StepGap)
	}
	total := gap
	zmin, zmax := math.Inf(1), math.Inf(-1)
	profiles := [][]snowContextPoint{}
	for _, p := range parts {
		if p.Roof.Span <= 0 {
			return false
		}
		total += p.Roof.Span
		v := snowContextProfile(p.Roof)
		profiles = append(profiles, v)
		for _, q := range v {
			zmin = math.Min(zmin, q.Z)
			zmax = math.Max(zmax, q.Z)
		}
	}
	if !num(zmin) || !num(zmax) || total <= 0 {
		return false
	}
	yBottom := y0 + h - 16
	available := float64(h - 27)
	zRange := math.Max(zmax-zmin, 0.2)
	scale := math.Min(available/zRange, float64(w)/total)
	px := func(x float64) int { return x0 + int(x/total*float64(w)) }
	py := func(z float64) int { return yBottom - int((z-zmin)*scale) }
	dx := 0.
	for i, p := range parts {
		col := uint32(0x222222)
		if !p.Active {
			col = 0xb8b8b8
		}
		v := profiles[i]
		for j := 1; j < len(v); j++ {
			line(px(dx+v[j-1].X), py(v[j-1].Z), px(dx+v[j].X), py(v[j].Z), col)
		}
		if labels {
			l := fmt.Sprintf("L%d=%s м; B=%s м", i+1, decimalInput(p.Roof.Span, 2), decimalInput(p.Roof.Width, 2))
			if len(parts) == 1 {
				l = fmt.Sprintf("L=%s м; B=%s м", decimalInput(p.Roof.Span, 2), decimalInput(p.Roof.Width, 2))
			}
			text(px(dx)+2, yBottom+2, l, col)
		}
		dx += p.Roof.Span + gap
	}
	if len(parts) == 2 {
		a := profiles[0][len(profiles[0])-1]
		b := profiles[1][0]
		dh := math.Abs(a.Z - b.Z)
		if dh > 1e-6 {
			x1, x2 := px(parts[0].Roof.Span), px(parts[0].Roof.Span+gap)
			if gap <= 1e-8 {
				line(x1, py(a.Z), x1, py(b.Z), 0x777777)
			}
			if labels {
				text((x1+x2)/2+4, (py(a.Z)+py(b.Z))/2-12, "h="+decimalInput(dh, 2)+" м", 0x555555)
			}
		}
	}
	return true
}
func snowWordContextImage(s SnowCalc, c SnowCase, data []byte) ([]byte, int, error) {
	if len(c.PlanRegions) > 0 {
		return data, 470, nil
	}
	if len(snowContextParts(s, c)) == 0 {
		return data, 470, nil
	}
	old, e := png.Decode(bytes.NewReader(data))
	if e != nil {
		return nil, 0, e
	}
	w := old.Bounds().Dx()
	height := old.Bounds().Dy()
	f := newSnowFigure()
	f.img = image.NewRGBA(image.Rect(0, 0, w, height+145))
	draw.Draw(f.img, f.img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)
	draw.Draw(f.img, image.Rect(0, 145, w, height+145), old, old.Bounds().Min, draw.Src)
	col := func(c uint32) color.RGBA { return color.RGBA{uint8(c), uint8(c >> 8), uint8(c >> 16), 255} }
	snowDrawActiveProfile(s, c, 85, 13, w-175, 125, func(x1, y1, x2, y2 int, c uint32) { f.line(x1, y1, x2, y2, col(c)) }, func(x, y int, t string, c uint32) { f.text(x, y, 3, t, col(c)) })
	b, e := f.png()
	return b, height + 145, e
}

func snowDrawActiveProfile(s SnowCalc, c SnowCase, x0, y0, w, h int, line func(int, int, int, int, uint32), text func(int, int, string, uint32)) bool {
	if c.LocalRoof == nil {
		s.StepGap = 0 // Combined epures use the contiguous calculation axis.
		return snowDrawContext(s, c, x0, y0, w, h, false, line, text)
	}
	p := *c.LocalRoof
	if p.Span <= 0 || w < 80 || h < 35 {
		return false
	}
	v := snowContextProfile(p)
	zmin, zmax := math.Inf(1), math.Inf(-1)
	for _, q := range v {
		zmin = math.Min(zmin, q.Z)
		zmax = math.Max(zmax, q.Z)
	}
	scale := math.Min(float64(h-24)/math.Max(zmax-zmin, .2), float64(w)/p.Span)
	px := func(x float64) int { return x0 + int(x/p.Span*float64(w)) }
	py := func(z float64) int { return y0 + h - 12 - int((z-zmin)*scale) }
	for i := 1; i < len(v); i++ {
		line(px(v[i-1].X), py(v[i-1].Z), px(v[i].X), py(v[i].Z), 0x222222)
	}
	return true
}
