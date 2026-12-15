package main

import (
	"fmt"
	"math"
	"strings"
)

// These are report-only explanations of the existing calculation.
// The stored epures and ordinates remain authoritative.
func snow68ConeMethod(s SnowCalc, c SnowCase, baseRef string) string {
	var b strings.Builder
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(word68Math(t)) }
	eq := func(a, v string) { b.WriteString(snow68MainMath(a)); f(v) }
	n := func(v float64) string { return word68Number(v, 3) }
	p("Расчёт по: " + snowNormReference(c.Source) + ".")
	lo, hi, partial := snowPartialSectorBounds(c)
	if partial {
		if c.Sector != nil {
			p(fmt.Sprintf("Рассматриваем часть пространственного заноса в секторе %s°–%s° включительно. Сохраняем исходный закон распределения; вне сектора μ=0.", snow695Angle(lo), snow695Angle(hi)))
			if baseRef != "" {
				p("Распределение коэффициентов формы определено в подразделе " + baseRef + ".")
			}
		} else {
			p(fmt.Sprintf("Выделяем сектор %s°–%s° из равномерной схемы; внутри сектора сохраняем исходный коэффициент, вне сектора μ=0. Рассматриваем самостоятельные положения нагрузки поворотом схемы.", snow695Angle(lo), snow695Angle(hi)))
		}
		return b.String()
	}
	a := math.Abs(s.Angle)
	r := s.Span / 2
	if len(c.Polar) == 0 {
		p("Определяем постоянный коэффициент формы μ₁ по таблице Б.3 в зависимости от угла наклона образующей.")
		mu := snowRoofMu(a)
		if math.Abs(s.MaxMu(c)-mu) > 1e-9 {
			p("Приведены сохранённые результаты. Для обоснования по действующей методике требуется повторный расчёт.")
			return b.String()
		}
		switch {
		case a <= 30:
			f("α=" + snow695Angle(a) + "°≤30°; @s{μ}{1}=1")
		case a >= 60:
			f("α=" + snow695Angle(a) + "°≥60°; @s{μ}{1}=0")
		default:
			eq("@s{μ}{1}=@f{60°−α}{30°}", fmt.Sprintf("@s{μ}{1}=@f{60−%s}{30}=%s", snow695Angle(a), n(mu)))
		}
		return b.String()
	}
	C := snowConeDriftCoefficient(a)
	// Do not attribute a current analytical law to inconsistent old data.
	for _, q := range c.Polar {
		if math.Abs(q.Mu-C*q.Radius/r*snowLoadedSine(q.Beta)) > 1e-9 {
			p("Приведены сохранённые результаты полярной сетки. Для обоснования по действующей методике требуется повторный расчёт.")
			return b.String()
		}
	}
	p("Определяем радиус горизонтальной проекции покрытия r, где D — диаметр покрытия.")
	eq("r=@f{D}{2}", fmt.Sprintf("r=@f{%s}{2}=%s м", n(s.Span), n(r)))
	if a <= 30 {
		p("Поскольку 7° < α ≤ 30°, определяем максимальный коэффициент пространственного заноса Cr2 по формуле (Б.12). Угол под корнем выражаем в радианах.")
		eq("@s{C}{r2}=2,15·@c{@f{α·π}{180}}", fmt.Sprintf("@s{C}{r2}=2,15·@c{@f{%s·π}{180}}=%s", snow695Angle(a), n(C)))
	} else {
		p("Поскольку 30° < α < 60°, определяем максимальный коэффициент пространственного заноса Cr2 по формуле (Б.13).")
		eq("@s{C}{r2}=1,7·@f{30°}{α}", fmt.Sprintf("@s{C}{r2}=1,7·@f{30}{%s}=%s", snow695Angle(a), n(C)))
	}
	p("Определяем коэффициент формы μ₂ в точке покрытия с радиальной координатой z и полярным углом β. На загруженной половине 0°≤β≤180°; за её пределами μ₂=0.")
	eq("@s{μ}{2}@d{z;β}=@s{C}{r2}·@f{z}{r}·sinβ", fmt.Sprintf("@s{μ}{2}@d{z;β}=%s·@f{z}{%s}·sinβ", n(C), n(r)))
	p("На краю покрытия при z=r и β=90° получаем максимальный коэффициент формы.")
	f(fmt.Sprintf("@s{μ}{max}=%s·@f{%s}{%s}·sin90°=%s", n(C), n(r), n(r), n(C)))
	p("Эпюра соответствует сечению по диаметру через β=90°. Остальные ординаты определяем по этой же зависимости и приводим в таблицах.")
	return b.String()
}

func snow68ConeReuse(s SnowCalc, c SnowCase, ref string) (string, bool) {
	if ref == "" || s.Shape != "cone" || c.Sector == nil || len(c.Polar) == 0 {
		return "", false
	}
	lo, hi := c.Sector.Start, c.Sector.End
	if lo != 45 || hi != 135 {
		return "", false
	}
	type key struct{ r, a float64 }
	for _, base := range s.Cases {
		if base.Sector != nil || len(base.Polar) == 0 {
			continue
		}
		if _, _, ok := snowPartialSectorBounds(base); ok {
			continue
		}
		x, y := snowCaseCalc(s, base), snowCaseCalc(s, c)
		if x.Q(1) != y.Q(1) || x.QDesign(1) != y.QDesign(1) || x.ReducedApplicable() != y.ReducedApplicable() {
			continue
		}
		m := map[key]float64{}
		for _, q := range base.Polar {
			m[key{q.Radius, q.Beta}] = q.Mu
		}
		ok := true
		seen := map[key]bool{}
		for _, q := range c.Polar {
			k := key{q.Radius, q.Beta}
			seen[k] = true
			want := 0.
			if q.Beta >= lo && q.Beta <= hi {
				v, found := m[k]
				if !found {
					ok = false
					break
				}
				want = v
			}
			if math.Abs(q.Mu-want) > 1e-10 {
				ok = false
				break
			}
		}
		for k := range m {
			if k.a >= lo && k.a <= hi && !seen[k] {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		rows := [][]string{{"0° ≤ β < 45°", "0"}, {"45° ≤ β ≤ 90°", "По таблицам исходного пространственного загружения"}, {"90° < β ≤ 135°", "По таблицам исходного пространственного загружения при угле 180° − β"}, {"135° < β < 360°", "0"}}
		return snowWordParagraph("Используем значения таблиц подраздела "+ref+".") + snow68Table("Ординаты частичного пространственного загружения", []string{"Полярный угол β", "Коэффициент формы и нагрузки"}, rows, []int{3800, 5700}), true
	}
	return "", false
}
