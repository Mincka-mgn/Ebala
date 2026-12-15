package main

import (
	"fmt"
	"math"
	"strings"
)

// All calculations here describe the existing snowParapetB8 result; the
// stored case is authoritative for the result table and epure.
func snowParapetFullMethod068(s SnowCalc) string {
	var b strings.Builder
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(word68Math(t)) }
	n := func(v float64) string { return word68Number(v, 3) }
	eq := func(g, v string) { b.WriteString(snow68MainMath(g)); f(v) }
	h, l, sg := s.H, s.Span, s.Ground
	p(fmt.Sprintf("СП 20.13330.2016, раздел 10 и приложение Б. Согласно примечанию 2 к п. 10.4 принимаем S₀=Sg=%s кПа.", n(s.Ground)))

	p(fmt.Sprintf("ce — коэффициент сноса снега (пп. 10.6–10.9), ct — термический коэффициент (п. 10.10), γf — коэффициент надёжности по нагрузке (п. 10.12). Принятые значения: ce = %s; ct = %s; γf = %s.", n(s.CE), n(s.CT), n(s.Gamma)))
	p("Проверяем необходимость местного загружения по Б.13, перечисление б). Определяем предельную высоту парапета, при превышении которой учитываем местное снегоотложение.")
	a, z := word68Boundary(h, sg/2, 3)
	eq("@s{h}{кр}= @f{@s{S}{0}}{2}", fmt.Sprintf("@s{h}{кр}=@f{%s}{2}=%s м; h=%s м %s %s м", n(sg), z, a, word68Sign(h, sg/2), z))
	if h > sg/2 {
		p("Обычный снеговой мешок учитывается.")
	} else {
		p("Обычный снеговой мешок не учитывается.")
	}
	p("Проверяем необходимость дополнительного загружения по Б.13, перечисление в). L — размер вдоль снегопереноса, B — поперечный размер покрытия, α — угол наклона. В принятой трактовке достаточно одного из условий L > 24 м или h > 1,2 м при α < 15°. Примечание 3 к Б.8 относится к двум смежным покрытиям и к парапету не применяется.")
	ll, l24 := word68Boundary(l, 24, 3)
	hh, h12 := word68Boundary(h, 1.2, 3)
	aa, a15 := snow695Angle(s.Angle), snow695Angle(15)
	f(fmt.Sprintf("L=%s м %s %s м; h=%s м %s %s м", ll, word68Sign(l, 24), l24, hh, word68Sign(h, 1.2), h12))
	f(fmt.Sprintf("α=%s° %s %s°", aa, word68Sign(s.Angle, 15), a15))
	if snowParapetExtraApplicable(s) {
		q := snowParapetB8(s)
		p("Условия дополнительной проверки выполнены.")
		if snowParapetWarning(s) == "" && (q.issue != "" || q.noDrift) {
			b.WriteString(snowParapetB8Derivation068(s))
		}
	} else {
		if s.Angle >= 15 {
			p("Дополнительная схема не применяется: α ≥ 15°.")
		} else {
			p("Дополнительная схема не применяется: не выполнено ни одно из условий L > 24 м или h > 1,2 м.")
		}
	}
	p("Нагрузки на горизонтальную проекцию покрытия: μ — коэффициент формы, Sн — нормативная нагрузка на покрытие, обозначенная S0 в формуле (10.1), Sр — расчётная нагрузка (п. 10.12). Коэффициент формы каждого варианта определён ниже.")
	b.WriteString(snow68MainMath("@s{S}{0}=@s{c}{e}@s{c}{t}μ@s{S}{g}"))
	b.WriteString(snow68MainMath("@s{S}{р}=@s{γ}{f}·@s{S}{н}"))
	if s.ReducedApplicable() {
		p("Пониженная нормативная нагрузка по п. 10.11:")
		b.WriteString(snow68MainMath("@s{S}{пониж}=0,5·μ·@s{S}{g}"))
	} else {
		p(snowJanuaryReductionReason(s))
	}
	return b.String()
}

func snowParapetB8Derivation068(s SnowCalc) string {
	var b strings.Builder
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(word68Math(t)) }
	n := func(v float64) string { return word68Number(v, 3) }
	eq := func(g, v string) { b.WriteString(snow68MainMath(g)); f(v) }
	q := snowParapetB8(s)
	h, l, sg := s.H, s.Span, s.Ground
	p("Б.13(в) предусматривает дополнительную самостоятельную схему по Б.8. Верхнего покрытия нет, m1 = 0; длина снегопереноса l2′ = L. Ограничение 3B для кровли без парапета здесь не применяется (принятая методика).")
	p("Коэффициент переноса снега m2 определяется по Б.8(б, в).")
	if s.Width < 21 {
		eq("@s{m}{2}=max@d{0,1; 0,5·@r{@f{B}{21}}·@d{1−@f{α}{35}}}", fmt.Sprintf("@s{m}{2}=max@d{0,1; 0,5·@r{@f{%s}{21}}·@d{1−@f{%s}{35}}}=%s", n(s.Width), snow695Angle(s.Angle), n(q.m2)))
	} else {
		p("Для плоского покрытия при B ≥ 21 м принимается m2 = 0,4.")
		f("@s{m}{2}=0,4")
	}
	p("Для формулы (Б.5) высота ограничивается 8 м. Обозначение hэфф введено в отчёте для этой ограниченной высоты.")
	eq("@s{h}{эфф}=min@d{h; 8}", fmt.Sprintf("@s{h}{эфф}=min@d{%s; 8}=%s м", n(h), n(math.Min(h, 8))))
	p("По (Б.5): предварительный коэффициент формы до ограничений обозначен μ* (дополнительное обозначение отчёта).")
	eq("@p{μ}{*}=1+@f{@s{m}{2}·L}{@s{h}{эфф}}", fmt.Sprintf("@p{μ}{*}=1+@f{%s·%s}{%s}=%s", n(q.m2), n(l), n(math.Min(h, 8)), n(q.raw)))
	p("M — предельный коэффициент формы по длине снегопереноса (Б.8, д): 4 при L ≤ 48 м, 6 при L ≥ 72 м, между ними линейная интерполяция.")
	m := 4 + 2*math.Min(1, math.Max(0, (l-48)/24))
	if l > 48 && l < 72 {
		eq("M=4+@f{6−4}{72−48}·@d{L−48}", fmt.Sprintf("M=4+@f{6−4}{72−48}·@d{%s−48}=%s", n(l), n(m)))
	} else {
		f("M=" + n(m))
	}
	p("В принятой расчётной трактовке Б.13(в) специальное ограничение 3h/S0 заменяет общий предел 2h/S0 только при определении максимальной ординаты. Вычисляем специальный предел.")
	r3, r2 := 3*(h/sg), 2*(h/sg)
	f(fmt.Sprintf("@f{3h}{@s{S}{0}}=@f{3·%s}{%s}=%s", n(h), n(sg), n(r3)))
	p("Принимаем максимальный коэффициент формы равным наименьшему из трёх значений.")
	eq("@s{μ}{max}=min@d{@p{μ}{*}; @f{3h}{@s{S}{0}}; M}", fmt.Sprintf("@s{μ}{max}=min@d{%s; %s; %s}=%s", n(q.raw), n(r3), n(m), n(q.peak)))
	if q.peak == m {
		p("Определяющим является ограничение M по длине снегопереноса.")
	} else if q.peak == r3 {
		p("Определяющим является специальное ограничение 3h/S0.")
	} else {
		p("Определяющим является предварительный коэффициент по формуле (Б.5).")
	}
	if q.noDrift {
		p("Максимальный коэффициент формы не превышает 1,0. Местная повышенная снеговая нагрузка отсутствует, дополнительный мешок не учитывается.")
		return b.String()
	}
	if q.issue != "" {
		p("По принятой инженерной трактовке дополнительная схема не учитывается: " + q.issue + " Формулы не дают допустимой эпюры.")
		return b.String()
	}
	p("Максимальный коэффициент формы превышает 1,0; дополнительный снеговой мешок учитывается.")
	p("Определяем ширину зоны повышенных снегоотложений b по Б.8, перечисление г). Для выбора формулы сравниваем предварительный коэффициент формы μ* с величиной 2h/S0.")
	a, z := word68Boundary(q.raw, r2, 3)
	f(fmt.Sprintf("@p{μ}{*}=%s %s @f{2h}{@s{S}{0}}=%s", a, word68Sign(q.raw, r2), z))
	if q.widthMethod == "2h" {
		eq("b=2·min@d{h;8}", fmt.Sprintf("b=2·min@d{%s;8}=%s м", n(h), n(q.width)))
	} else {
		p("Определяем ширину зоны по формуле (Б.6) с учётом предельной ширины 5h, но не более 16 м.")
		b.WriteString(snow68MainMath("b=@f{@p{μ}{*}−1+2@s{m}{2}}{@f{2h}{@s{S}{0}}−1+2@s{m}{2}}·2h"))
		eq("@s{b}{пред}=min@d{5h;16}", fmt.Sprintf("@s{b}{пред}=min@d{5·%s;16}=%s м", n(h), n(q.widthLimit)))
		if q.widthMethod == "nonpositive" {
			p("D — знаменатель формулы (Б.6). Он не положителен. При D = 0 это предельный переход, при D < 0 — согласованное инженерное продолжение. Принимаем предельную ширину.")
			f(fmt.Sprintf("@f{2·%s}{%s}−1+2·%s=%s", n(h), n(sg), n(q.m2), n(q.denominator)))
			f("b=@s{b}{пред}=" + n(q.width) + " м")
		} else if q.widthMethod == "capped" {
			p("Сравниваем числитель формулы (Б.6) с произведением положительного знаменателя и предельной ширины. Если числитель не меньше этого произведения, принимаем предельную ширину без деления.")
			if q.numerator > 0 && num(q.denominator*q.widthLimit) {
				f(fmt.Sprintf("2h·@d{@p{μ}{*}−1+2@s{m}{2}}=2·%s·@d{%s−1+2·%s}=%s", n(h), n(q.raw), n(q.m2), n(q.numerator)))
				f(fmt.Sprintf("@d{@f{2h}{@s{S}{0}}−1+2@s{m}{2}}·@s{b}{пред}=%s·%s=%s", n(q.denominator), n(q.widthLimit), n(q.denominator*q.widthLimit)))
			}
			f("b=@s{b}{пред}=" + n(q.width) + " м")
		} else {
			f(fmt.Sprintf("b=@f{%s−1+2·%s}{@f{2·%s}{%s}−1+2·%s}·2·%s=%s м", n(q.raw), n(q.m2), n(h), n(sg), n(q.m2), n(h), n(q.width)))
			p("Полученная ширина не превышает предельную; принимаем b=" + n(q.width) + " м.")
		}
	}
	p("Определяем коэффициент формы μ1 в конце зоны повышенных снегоотложений и на остальной части покрытия по Б.8, перечисление е).")
	a, z = word68Boundary(q.width, l, 3)
	f(fmt.Sprintf("b=%s м %s L=%s м", a, word68Sign(q.width, l), z))
	switch {
	case q.width >= l:
		p("Ширина мешка не меньше длины покрытия: применяем первую зависимость Б.8, е).")
		eq("@s{μ}{1}=1−2@s{m}{2}", fmt.Sprintf("@s{μ}{1}=1−2·%s=%s", n(q.m2), n(q.background)))
	case q.raw <= r2:
		p("Ширина мешка меньше длины покрытия, предварительный коэффициент не превышает 2h/S₀; применяем зависимость для нижнего покрытия с парапетом.")
		eq("@s{μ}{1}=1−@f{@s{m}{2}·L}{L−h}", fmt.Sprintf("@s{μ}{1}=1−@f{%s·%s}{%s−%s}=%s", n(q.m2), n(l), n(l), n(h), n(q.background)))
	default:
		p("Ширина мешка меньше длины покрытия, предварительный коэффициент превышает 2h/S₀; применяем зависимость с учётом ограничения фоновой ординаты 0,2.")
		eq("@s{μ}{1}=max@d{0,2;@f{L−0,5@s{μ}{max}·b}{L−0,5b}}", fmt.Sprintf("@s{μ}{1}=max@d{0,2;@f{%s−0,5·%s·%s}{%s−0,5·%s}}=%s", n(l), n(q.peak), n(q.width), n(l), n(q.width), n(q.background)))
	}
	p("Координата x отсчитывается от парапета, м. В пределах мешка коэффициент изменяется линейно.")
	eq("μ@d{x}=@s{μ}{max}+@d{@s{μ}{1}−@s{μ}{max}}·@f{x}{b}", fmt.Sprintf("μ@d{x}=%s+@d{%s−%s}·@f{x}{%s}", n(q.peak), n(q.background), n(q.peak), n(q.width)))
	if q.width < l {
		p("За пределами мешка μ = μ1.")
	} else if q.width > l {
		p("Мешок усечён краем покрытия; ордината на краю определяется линейной формулой, а не принудительно приравнивается к μ1.")
	}
	return b.String()
}

func snowParapetCase068(s SnowCalc, c SnowCase) string {
	var b strings.Builder
	p := func(t string) { b.WriteString(snowWordParagraph(t)) }
	f := func(t string) { b.WriteString(word68Math(t)) }
	n := func(v float64) string { return word68Number(v, 3) }
	if !snowParapetWordCurrent(s, c) {
		p("Приведены сохранённые результаты. Для расчётного обоснования по текущей методике требуется повторный расчёт.")
		return b.String()
	}
	if strings.Contains(c.Title, "Основная нагрузка") {
		p("Равномерное загружение по Б.13, рисунок Б.16.")
		f("μ=1")
	} else if snowParapetLocalCase(s, c) {
		peak := math.Min(3, 2*s.H/s.Ground)
		width := 2 * s.H
		p("Б.13(б), рисунок Б.16. μmax — максимальный коэффициент формы местного мешка, ограниченный значением 3.")
		b.WriteString(snow68MainMath("@s{μ}{max}=min@d{@f{2h}{@s{S}{0}};3}"))
		f(fmt.Sprintf("@s{μ}{max}=min@d{@f{2·%s}{%s};3}=%s", n(s.H), n(s.Ground), n(peak)))
		p("Определяем ширину зоны повышенных снегоотложений b:")
		b.WriteString(snow68MainMath("b=2h"))
		f(fmt.Sprintf("b=2·%s=%s м", n(s.H), n(width)))
		p("Координата x отсчитывается от парапета. В пределах мешка:")
		b.WriteString(snow68MainMath("μ@d{x}=@s{μ}{max}+@d{1−@s{μ}{max}}·@f{x}{b}"))
		f(fmt.Sprintf("μ@d{x}=%s+@d{1−%s}·@f{x}{%s}", n(peak), n(peak), n(width)))
		if width < s.Span {
			p("За пределами мешка μ = 1.")
		} else if width > s.Span {
			p("Мешок усечён краем покрытия, ордината определяется линейной зависимостью.")
		}
	} else {
		b.WriteString(snowParapetB8Derivation068(s))
	}
	return b.String()
}
