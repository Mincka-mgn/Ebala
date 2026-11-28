package main

import (
	"fmt"
	"math"
)

// B.10, fig. B.13. b is the actual width of the central part where the
// local inclination does not exceed 20 degrees. The geometry of a cable
// roof is not assumed to be a circular arc.
// Three normative variants. Reflections are not separate load cases.
func snowHangingBaseCases(l, b float64) ([]SnowCase, error) {
	if !num(l) || !num(b) || l <= 0 || b <= 0 || b > l {
		return nil, fmt.Errorf("Б.10: требуется 0 < b ≤ l")
	}
	m := l / b
	if !num(m) || !num(1.25*m) {
		return nil, fmt.Errorf("Б.10: некорректный коэффициент l/b")
	}
	x := (l - b) / 2
	end := x + b
	profile := func(left, right float64, split bool) []SnowInterval {
		a := []SnowInterval{}
		if x > 0 {
			a = append(a, snowMuInterval(0, x, 0))
		}
		if split {
			a = append(a, snowMuInterval(x, l/2, left), snowMuInterval(l/2, end, right))
		} else {
			a = append(a, snowMuInterval(x, end, left))
		}
		if end < l {
			a = append(a, snowMuInterval(end, l, 0))
		}
		return a
	}
	src := snowNormSource + ", Б.10, рисунок Б.13"
	note := fmt.Sprintf("l=%.6g м; b=%.6g м; μ₂=l/b=%.6g. b — фактическая центральная зона между точками с местным уклоном 20°; при пологом профиле b=l.", l, b, m)
	return []SnowCase{
		snowCase("Вариант 1. Равномерное загружение", src, "μ₁=1 по всему пролёту.", snowMuInterval(0, l, 1)),
		snowCase("Вариант 2. Центральная зона", src, note, profile(m, m, false)...),
		snowCase("Вариант 3. Неравномерное загружение", src, note+" На половинах зоны 1,25μ₂ и 0,75μ₂. При необходимости схема применяется зеркально; отдельная эпюра не формируется.", profile(1.25*m, .75*m, true)...),
	}, nil
}

// B.14, fig. B.17: s0 is the normative reference snow load used by the
// clause (kPa), h is the effective height indicated by the figure.
// For the sloped top shown in the figure this is h+h1/2.
// The result describes the local zone, not an increment to be added
// to an unrelated base loading. The caller must choose the adverse beta.
type SnowB14Local struct {
	Diagonal       float64
	Mu             float64
	Width          float64
	MayOmit        bool
	AdditionalStep bool
}

func snowB14Local(a, b, h, s0 float64, adjacentParapet bool) (SnowB14Local, error) {
	v := SnowB14Local{}
	for _, x := range []float64{a, b, h, s0} {
		if !num(x) || x <= 0 {
			return v, fmt.Errorf("Б.14: размеры, высота и S₀ должны быть положительными")
		}
	}
	d := math.Hypot(a, b)
	if d > 15 {
		return v, fmt.Errorf("Б.14: диагональ основания превышает 15 м; схема неприменима")
	}
	v.Diagonal = d
	v.Mu = 1
	if d > 1.5 {
		cap := 1.5
		if d > 5 {
			cap = 2
		}
		if d > 10 {
			cap = 2.5
		}
		v.Mu = math.Max(1, math.Min(cap, 2*h/s0))
	}
	v.Width = math.Min(16, math.Min(2*h, 2*d))
	v.MayOmit = d <= 5 && h <= .4
	v.AdditionalStep = adjacentParapet && d > 5 && h > 2
	return v, nil
}

// Membership in the plan strip of B.17 for a rectangular superstructure:
// centre at origin, a along X, b along Y. Sweep the rectangle a distance
// b1 along both directions beta. The superstructure's own footprint is
// excluded. No envelope of different beta directions is summed.
func snowB14ZoneContains(a, b, b1, beta, x, y float64) bool {
	if a <= 0 || b <= 0 || b1 <= 0 {
		return false
	}
	for _, v := range []float64{a, b, b1, beta, x, y} {
		if !num(v) {
			return false
		}
	}
	if math.Abs(x) <= a/2 && math.Abs(y) <= b/2 {
		return false
	}
	lo, hi := -b1, b1
	clip := func(p, u, half float64) bool {
		if math.Abs(u) < 1e-14 {
			return math.Abs(p) <= half
		}
		t1, t2 := (p-half)/u, (p+half)/u
		if t1 > t2 {
			t1, t2 = t2, t1
		}
		lo = math.Max(lo, t1)
		hi = math.Min(hi, t2)
		return hi >= lo
	}
	angle := math.Mod(beta, 360) * math.Pi / 180
	return clip(x, math.Cos(angle), a/2) && clip(y, math.Sin(angle), b/2)
}

// Table 10.3. Use explicit material names; the calculation does not
// silently substitute the coefficient for a different surface.
type snowSlideMaterial struct {
	Name     string
	Friction float64
}

var snowSlideMaterials = []snowSlideMaterial{
	{"Сталь листовая", .02}, {"Сталь, фальцевая кровля", .03}, {"Алюминий", .04}, {"Стекло", .012},
	{"Полимерное покрытие из поливинилхлорида", .014}, {"Дерево, сухой снег", .035},
	{"Дерево, влажный снег", .1}, {"Лёд", .028}, {"Металлочерепица", .1}, {"Керамическая черепица", .2},
}

type SnowSlideResult struct {
	ActualAngle, UsedAngle, Normative, Design float64
}

func snowSlide104(s0, alpha, friction, length float64) (SnowSlideResult, error) {
	v := SnowSlideResult{}
	for _, x := range []float64{s0, alpha, friction, length} {
		if !num(x) {
			return v, fmt.Errorf("10.13: нечисловой параметр")
		}
	}
	if s0 < 0 || alpha < 0 || alpha >= 90 || friction < 0 || length <= 0 {
		return v, fmt.Errorf("10.13: недопустимые исходные данные")
	}
	v.ActualAngle = alpha
	v.UsedAngle = math.Max(12, alpha)
	a := v.UsedAngle * math.Pi / 180
	v.Normative = .9 * s0 * (math.Sin(a) - friction*math.Cos(a)) * length
	// The table entries are all below tan(12°). An independently specified
	// friction coefficient can make the literal formula negative; do not
	// silently choose a new engineering interpretation of that case.
	if v.Normative < 0 {
		return v, fmt.Errorf("10.13: формула (10.4) даёт отрицательную нагрузку при заданном трении; требуется инженерное решение")
	}
	v.Design = 1.4 * v.Normative
	if !num(v.Normative) || !num(v.Design) {
		return v, fmt.Errorf("10.13: расчётное значение не является конечным")
	}
	return v, nil
}
