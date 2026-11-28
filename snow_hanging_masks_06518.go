package main

import "fmt"

// Rectangular plan masks: one representative of each reflection class.
type SnowPlanMask struct {
	X1, X2, Y1, Y2 float64
	Variant        int
}

func snowHangingCases(s SnowCalc) ([]SnowCase, error) {
	base, e := snowHangingBaseCases(s.Span, s.HangingWidth)
	if e != nil {
		return nil, e
	}
	if s.HangingWidth >= s.Span {
		return base, nil
	}
	l, w := s.Span, s.Width
	out := append([]SnowCase(nil), base...)
	add := func(i int, x1, x2, y1, y2 float64, angle int, label string) {
		c := base[i]
		c.PlanMask = &SnowPlanMask{X1: x1, X2: x2, Y1: y1, Y2: y2, Variant: i + 1}
		c.Title = fmt.Sprintf("Вариант %d. Частичное загружение %d° — %s", i+1, angle, label)
		c.Source += "; п. 10.4"
		c.Note += fmt.Sprintf(" Частичное загружение: x=%.4g–%.4g м, y=%.4g–%.4g м. В пределах выбранной площади исходные μ сохранены, за её пределами μ=0. Эпюра по x в пределах нагруженного участка по y. Зеркальные положения рассматриваются при необходимости без отдельной эпюры.", x1, x2, y1, y2)
		if x1 > 0 || x2 < l {
			c.Intervals = snowLanternStrip(c.Intervals, l, x1, x2)
		}
		out = append(out, c)
	}
	for i := 0; i < 2; i++ {
		add(i, 0, l/2, 0, w, 180, "половина пролёта")
		add(i, 0, l, 0, w/2, 180, "половина длины")
		add(i, 0, l/2, 0, w/2, 90, "четверть плана")
	}
	add(2, 0, l/2, 0, w, 180, "половина со стороны 1,25μ₂")
	add(2, 0, l/2, 0, w/2, 90, "четверть со стороны 1,25μ₂")
	return out, nil
}

func snowHangingPlanMu(c SnowCase, x, y float64) float64 {
	if p := c.PlanMask; p != nil && (x < p.X1 || x > p.X2 || y < p.Y1 || y > p.Y2) {
		return 0
	}
	return snowMuAt(c, x)
}
