package main

import (
	"fmt"
	"math"
	"strings"
)

// Match a saved profile to the current B.8 calculation before explaining it.
// This does not change the stored inputs, ordinates or calculation engine.
func snow691StepDerivation(s SnowCalc, c SnowCase) (string, bool) {
	if !c.StepDrift {
		return "", false
	}
	w := s
	if s.RightRoof != nil && s.RightRoof.Shape != "none" {
		l, r := snowPairParts(s)
		w.RightRoof = nil
		w.Shape = "step"
		w.StepWallAtRight = !(l.EdgeLevel > r.EdgeLevel)
		w.UpperRoof, w.LowerRoof = l, r
		if w.StepWallAtRight {
			w.UpperRoof, w.LowerRoof = r, l
		}
		w.H = w.UpperRoof.EdgeLevel - w.LowerRoof.EdgeLevel
		if g := w.UpperRoof.Transport; g != nil {
			w.H += g.SolidParapetHeight
		}
		if w.StepWallAtRight && w.LowerRoof.Shape == "mono" && w.LowerRoof.Transport == nil {
			g := snowTransportDefault(w.LowerRoof)
			g.ReverseBeta = !g.ReverseBeta
			w.LowerRoof.Transport = &g
		}
		w.Upper, w.Lower = w.UpperRoof.Span, w.LowerRoof.Span
		w.LowerShape = w.LowerRoof.Shape
		if w.LowerRoof.Width > 0 {
			w.Width = w.LowerRoof.Width
		}
		w.Span = l.Span + r.Span
		w.Angle, w.Rise = w.LowerRoof.resolvedAngle(), w.LowerRoof.Rise
		w.SlopeMode = "angle"
	}
	_, d := w.stepRoofs()
	variants, e := snowB8Variants(w)
	if e == nil {
		for _, item := range variants {
			v := item.result
			a := snowB8DriftProfile(d.Span, w.StepGap, v)
			if w.StepWallAtRight {
				a = snowMirrorIntervals(a, d.Span)
			}
			if snowNormSameProfile(a, c.Intervals) && (item.zone == "" || strings.Contains(c.Title, item.zone)) {
				return snow691B8Text(w, v, item.zone), true
			}
		}
	}
	return snowWordParagraph("Нормативное основание: "+snowNormReference(c.Source)+".") + snowWordParagraph("Сохранённые ординаты не совпадают с проверяемой схемой Б.8; для воспроизводимого обоснования требуется повторный расчёт."), true
}
func snow691B8Text(s SnowCalc, v snowB8Result, zone string) string {
	var b strings.Builder
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(word68Math(t)) }
	eq := func(a, t string) { b.WriteString(snow68MainMath(a)); f(t) }
	n := func(x float64) string { return word68Number(x, 6) }
	u, d := s.stepRoofs()
	gu, gd := snowTransportDefault(u), snowTransportDefault(d)
	p("Нормативное основание: Б.8 СП 20.13330.2016, рисунок Б.11, формулы (Б.5), (Б.6). Снеговой мешок является самостоятельным загружением нижнего покрытия.")
	if zone != "" {
		p(zone)
	}
	p("В формулах приложения Б обозначение S0 соответствует весу снега на земле Sg (примечание 2 к п. 10.4). Проверяем перепад h и разрыв δ между покрытиями.")
	f(fmt.Sprintf("h=%s м≥@f{@s{S}{g}}{2}=@f{%s}{2}=%s м; δ=%s м≤1,5 м", n(v.h), n(s.Ground), n(s.Ground/2), n(s.StepGap)))
	p("Определяем длины снегопереноса l′₁ и l′₂ от стены по верхнему и нижнему покрытиям, с учётом препятствий и ограничения 3B для нижней кровли без парапета.")
	for i, x := range []struct {
		roof      SnowRoofPart
		g         SnowTransportGeometry
		l, m, sum float64
	}{{u, gu, v.l1, v.m1, v.contrib1}, {d, gd, v.l2, v.m2, v.contrib2}} {
		k := fmt.Sprint(i + 1)
		p(fmt.Sprintf("Покрытие %s: %s, размер вдоль переноса %s м, уклон %s°.", k, snowShapeTitle(x.roof.Shape), n(x.roof.Span), word68Number(x.roof.resolvedAngle(), 2)))
		if x.g.HasObstacle {
			p(fmt.Sprintf("Расстояние до препятствия %s м, его высота %s м. Учитываем сокращение длины переноса по Б.8 и расположение продольного участка.", n(x.g.ObstacleDistance), n(x.g.ObstacleHeight)))
		}
		length := snowTransportLength(x.roof, x.g)
		if i == 0 && s.Shape == "wall" {
			p("Верхнее покрытие отсутствует, поэтому длина переноса равна нулю.")
		} else {
			if x.g.HasObstacle && !(x.g.EndDistance > 12 && x.g.EndStrip) {
				f(fmt.Sprintf("l′=min@d{%s;max@d{0;%s−2·%s}}=%s м", n(x.roof.Span), n(x.g.ObstacleDistance), n(x.g.ObstacleHeight), n(length)))
			}
			if i == 1 && !gd.Parapet && gd.SolidParapetHeight == 0 {
				width := d.Width
				if width <= 0 {
					width = s.Width
				}
				f(fmt.Sprintf("@s{l′}{2}=min@d{%s;3·%s}=%s м", n(length), n(width), n(x.l)))
			}
		}
		f("@s{l′}{" + k + "}=" + n(x.l) + " м")
		if i == 0 && x.sum == 0 {
			p("Вклад снегопереноса с верхнего покрытия равен нулю с учётом длины участка и препятствий.")
		} else if i == 1 && d.Width > 0 && d.Width < 21 {
			k2 := 1 - gd.Beta/35
			if gd.ReverseBeta {
				k2 = 1
				p("При обратном уклоне принимаем множитель по уклону равным единице.")
			}
			p("По Б.8(в), рисунок Б.11б, a — ширина нижнего покрытия поперёк направления снегопереноса, β — продольный уклон по направлению от перепада, φ — уклон в поперечном сечении 1–1. Для кровли с постоянным профилем вдоль здания поперечный уклон равен нулю, даже при ненулевом уклоне ската в направлении переноса.")
			p(fmt.Sprintf("a=%s м; β=%s°; φ=%s°.", n(d.Width), n(gd.Beta), n(gd.Phi)))
			f(fmt.Sprintf("@s{k}{1}=@r{@f{%s}{21}}=%s", n(d.Width), n(math.Sqrt(d.Width/21))))
			f(fmt.Sprintf("@s{k}{2}= %s", n(k2)))
			f(fmt.Sprintf("@s{k}{3}=max@d{0,3;1−@f{%s}{30}}=%s", n(gd.Phi), n(math.Max(.3, 1-gd.Phi/30))))
			eq("@s{m}{2}=max@d{0,1;0,5·@r{@f{B}{21}}·@s{k}{2}·max@d{0,3;1−@f{φ}{30}}}", fmt.Sprintf("@s{m}{2}=max@d{0,1;0,5·@r{@f{%s}{21}}·%s·max@d{0,3;1−@f{%s}{30}}}=%s", n(d.Width), n(k2), n(gd.Phi), n(x.m)))
		} else if len(x.g.Profiles) > 0 {
			p("При неоднородном профиле складываем вклады отдельных участков с их коэффициентами переноса.")
			f("@s{m}{" + k + "}·@s{l′}{" + k + "}=" + strings.ReplaceAll(snowTransportTrace(x.g, x.l), ".", ",") + "=" + n(x.sum) + " м")
		} else {
			span := x.roof.Span
			if (x.roof.Shape == "multi_vault" || x.roof.Shape == "multi_gable") && x.roof.Count > 1 {
				span /= float64(x.roof.Count)
			}
			switch {
			case x.g.TransverseLantern:
				p("При поперечном фонаре по Б.8 принимаем коэффициент переноса 0,3.")
			case x.roof.Shape == "vault" || x.roof.Shape == "multi_vault":
				if span > 0 {
					f(fmt.Sprintf("@f{f}{l}=@f{%s}{%s}=%s", n(x.roof.Rise), n(span), n(x.roof.Rise/span)))
				}
				p("Для сводчатого покрытия при f/l>1/8 принимаем 0,3, иначе 0,4.")
			default:
				p("Для скатного или плоского покрытия при |α|>20° принимаем 0,3, иначе 0,4.")
			}
			f("@s{m}{" + k + "}=" + n(x.m))
		}
		if len(x.g.Profiles) == 0 || x.sum == 0 || i == 1 && d.Width < 21 {
			f("@s{m}{" + k + "}·@s{l′}{" + k + "}=" + n(x.m) + "·" + n(x.l) + "=" + n(x.sum) + " м")
		}
	}
	p("Высоту для предварительного коэффициента ограничиваем 8 м. По (Б.5) получаем коэффициент формы до ограничения максимума.")
	eq("@s{h}{5}=min@d{h;8}", fmt.Sprintf("@s{h}{5}=min@d{%s;8}=%s м", n(v.h), n(v.h5)))
	eq("@s{μ}{0}=1+@f{@s{m}{1}·@s{l′}{1}+@s{m}{2}·@s{l′}{2}}{@s{h}{5}}", fmt.Sprintf("@s{μ}{0}=1+@f{%s+%s}{%s}=%s", n(v.contrib1), n(v.contrib2), n(v.h5), n(v.raw)))
	ref := 2 * v.h / s.Ground
	f(fmt.Sprintf("@f{2h}{@s{S}{g}}=@f{2·%s}{%s}=%s", n(v.h), n(s.Ground), n(ref)))
	p("Ширину мешка определяем по Б.8, г), по предварительному коэффициенту, до ограничения максимальной ординаты.")
	if v.raw <= ref {
		eq("b=min@d{2h;16}", fmt.Sprintf("b=min@d{2·%s;16}=%s м", n(v.h), n(v.b)))
	} else {
		eq("b=min@d{@f{2h·@d{@s{μ}{0}−1+2@s{m}{2}}}{@f{2h}{@s{S}{g}}−1+2@s{m}{2}};5h;16}", fmt.Sprintf("b=min@d{@f{2·%s·@d{%s−1+2·%s}}{%s−1+2·%s};5·%s;16}=%s м", n(v.h), n(v.raw), n(v.m2), n(ref), n(v.m2), n(v.h), n(v.b)))
	}
	p("По Б.8, д), ограничиваем максимум по высоте перепада и предельному коэффициенту M по длинам переноса (4–6).")
	if s.LowerCanopy {
		p("Для навеса принимаем M=6.")
		f("M=6")
	} else {
		eq("M=4+2·min@d{1;max@d{0;@f{max@d{@s{l′}{1};@s{l′}{2}}−48}{24}}}", fmt.Sprintf("M=4+2·min@d{1;max@d{0;@f{%s−48}{24}}}=%s", n(math.Max(v.l1, v.l2)), n(v.capMu)))
	}
	eq("@s{μ}{max}=min@d{@s{μ}{0};@f{2h}{@s{S}{g}};M}", fmt.Sprintf("@s{μ}{max}=min@d{%s;%s;%s}=%s", n(v.raw), n(ref), n(v.capMu), n(v.peak)))
	p("Определяем фоновый коэффициент μ₁ по Б.8, е), с учётом длины нижнего покрытия и ширины мешка.")
	parapet := gd.Parapet || gd.SolidParapetHeight > 0
	switch {
	case v.b >= v.l2 || !parapet && v.raw <= ref:
		eq("@s{μ}{1}=1−2@s{m}{2}", fmt.Sprintf("@s{μ}{1}=1−2·%s=%s", n(v.m2), n(v.bg)))
	case parapet && v.raw <= ref:
		eq("@s{μ}{1}=max@d{0;1−@f{@s{m}{2}·@s{l′}{2}}{@s{l′}{2}−h}}", fmt.Sprintf("@s{μ}{1}=max@d{0;1−@f{%s·%s}{%s−%s}}=%s", n(v.m2), n(v.l2), n(v.l2), n(v.h), n(v.bg)))
	default:
		eq("@s{μ}{1}=max@d{0,2;@f{@s{l′}{2}−0,5@s{μ}{max}b}{@s{l′}{2}−0,5b}}", fmt.Sprintf("@s{μ}{1}=max@d{0,2;@f{%s−0,5·%s·%s}{%s−0,5·%s}}=%s", n(v.l2), n(v.peak), n(v.b), n(v.l2), n(v.b), n(v.bg)))
	}
	p("Координата t отсчитывается от ближнего края нижнего покрытия от стены. На участке мешка закон линейный; далее принимаем фоновую нагрузку. Разрыв не входит в площадь нижнего покрытия.")
	eq("μ@d{t}=@s{μ}{max}+@d{@s{μ}{1}−@s{μ}{max}}·@f{δ+t}{b}", fmt.Sprintf("μ@d{t}=%s+@d{%s−%s}·@f{%s+t}{%s}", n(v.peak), n(v.bg), n(v.peak), n(s.StepGap), n(v.b)))
	f(fmt.Sprintf("@s{t}{кон}=min@d{%s;%s−%s}=%s м", n(d.Span), n(v.b), n(s.StepGap), n(math.Min(d.Span, v.b-s.StepGap))))
	if s.StepWallAtRight {
		p("На эпюре стена справа; координата t направлена влево, в отличие от координаты x на рисунке.")
	}
	return b.String()
}

func snow691Loads(s SnowCalc, c SnowCase) string {
	s = snowCaseCalc(s, c)
	var b strings.Builder
	n := func(v float64) string { return word68Number(v, 6) }
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(word68Math(t)) }
	values := []float64{}
	add := func(v float64) {
		for _, a := range values {
			if a == v {
				return
			}
		}
		values = append(values, v)
	}
	variable := false
	var ex SnowInterval
	if len(c.Polar) > 0 {
		for _, q := range c.Polar {
			add(q.Mu)
		}
		variable = len(values) > 2
	} else if len(c.PlanRegions) > 0 {
		for _, q := range c.PlanRegions {
			add(q.Mu)
			add(q.MuEnd)
			if q.Mu != q.MuEnd {
				variable = true
			}
		}
	} else {
		for _, q := range c.Intervals {
			add(q.Mu)
			add(q.endMu())
			if q.Mu != q.endMu() && !variable {
				variable = true
				ex = q
			}
		}
	}
	if len(values) == 0 {
		return ""
	}
	if variable {
		mu := values[0]
		for _, v := range values {
			mu = math.Max(mu, v)
		}
		if len(c.Polar) > 0 {
			for _, q := range c.Polar {
				if q.Mu == mu {
					p(fmt.Sprintf("В характерной точке полярной сетки z=%s м, β=%s° получаем коэффициент формы μ=%s. Остальные ординаты приведены в таблицах.", n(q.Radius), n(q.Beta), n(mu)))
					break
				}
			}
		} else {
			p("Для линейных участков эпюры коэффициент формы между характерными сечениями определяем интерполяцией. Границы и значения на концах каждого участка приведены в таблице.")
			if ex.X2 > ex.X1 {
				f("μ@d{x}=@s{μ}{a}+@f{@s{μ}{b}−@s{μ}{a}}{b−a}·@d{x−a}")
				f(fmt.Sprintf("μ@d{x}=%s+@f{%s−%s}{%s−%s}·@d{x−%s}", n(ex.Mu), n(ex.endMu()), n(ex.Mu), n(ex.X2), n(ex.X1), n(ex.X1)))
			}
			p("Вычисляем нагрузку при максимальном коэффициенте формы данного загружения.")
		}
		values = []float64{mu}
		if len(c.Polar) == 0 && len(c.PlanRegions) == 0 {
			for _, q := range c.Intervals {
				if q.Mu == q.endMu() {
					add(q.Mu)
				}
			}
		}
		if len(values) > 1 {
			p("Дополнительно определяем нагрузки на участках с постоянными коэффициентами формы.")
		}
	} else if len(values) == 1 {
		p("Определяем нагрузку при постоянном коэффициенте формы.")
	} else {
		p("Определяем нагрузку для каждого различного коэффициента формы. Границы участков показаны на эпюре и в таблице.")
	}
	for _, mu := range values {
		f(fmt.Sprintf("@s{S}{н}=%s·%s·%s·%s=%s кПа", n(mu), n(s.CE), n(s.CT), n(s.Ground), n(s.Q(mu))))
		f(fmt.Sprintf("@s{S}{р}=%s·%s=%s кПа", n(s.Gamma), n(s.Q(mu)), n(s.QDesign(mu))))
		if s.ReducedApplicable() {
			f(fmt.Sprintf("@s{S}{пониж}=0,5·%s·%s=%s кПа", n(mu), n(s.Ground), n(s.QReduced(mu))))
		}
	}
	return b.String()
}
