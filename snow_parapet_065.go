package main

import (
	"fmt"
	"math"
	"strings"
)

// Nil MuEnd preserves old project files and all constant/sampled schemes.
func (v SnowInterval) endMu() float64 {
	if v.MuEnd != nil {
		return *v.MuEnd
	}
	return v.Mu
}
func (v SnowInterval) maxMu() float64 { return math.Max(v.Mu, v.endMu()) }
func (v SnowInterval) muAt(x float64) float64 {
	if v.MuEnd == nil || v.X2 <= v.X1 {
		return v.Mu
	}
	t := math.Max(0, math.Min(1, (x-v.X1)/(v.X2-v.X1)))
	return v.Mu + (v.endMu()-v.Mu)*t
}
func snowLinearInterval(a, b, mu1, mu2 float64) SnowInterval {
	v := snowMuInterval(a, b, mu1)
	if math.Abs(mu1-mu2) > 1e-12 {
		end := math.Max(0, mu2)
		v.MuEnd = &end
	}
	return v
}
func snowExactDrift(span, width, peak, background float64) []SnowInterval {
	if width <= 0 {
		return []SnowInterval{snowMuInterval(0, span, background)}
	}
	cut := math.Min(span, width)
	end := peak + (background-peak)*cut/width
	out := []SnowInterval{snowLinearInterval(0, cut, peak, end)}
	if cut < span {
		out = append(out, snowMuInterval(cut, span, background))
	}
	return out
}
func snowExactProfile(c SnowCase) ([]snowProfilePoint, bool) {
	hasLinear := false
	for _, v := range c.Intervals {
		if v.MuEnd != nil {
			hasLinear = true
			break
		}
	}
	if !hasLinear {
		return nil, false
	}
	var out []snowProfilePoint
	for _, v := range c.Intervals {
		if len(out) == 0 || out[len(out)-1].X != v.X1 || out[len(out)-1].Mu != v.Mu {
			out = append(out, snowProfilePoint{v.X1, v.Mu})
		}
		out = append(out, snowProfilePoint{v.X2, v.endMu()})
	}
	return out, true
}
func snowIntervalText(v SnowInterval, format func(float64) string) string {
	a, b := format(v.Mu), format(v.endMu())
	if a == b {
		return a
	}
	return a + " → " + b
}

// B.13(c): preserve the existing OR interpretation of the two triggers.
// B.8 note 3 concerns two adjacent roofs, NOT a parapet (agreed 0.65.9).
// Existing GUI model is flat, no vault or independent transverse slope.
func snowParapetExtraApplicable(s SnowCalc) bool {
	return s.Angle < 15 && (s.Span > 24 || s.H > 1.2)
}

type snowParapetB8Result struct {
	raw, peak, width, background, m2   float64
	numerator, denominator, widthLimit float64
	widthMethod                        string
	noDrift                            bool   // normal result, not an error
	issue                              string // mathematically invalid required scheme
}

func snowParapetB8(s SnowCalc) snowParapetB8Result {
	h, l, a, sg := s.H, s.Span, s.Width, s.Ground
	p := snowParapetB8Result{}
	if !num(h) || !num(l) || !num(a) || !num(sg) || h <= 0 || l <= 0 || a <= 0 || sg <= 0 {
		p.issue = "Некорректные исходные размеры или Sg."
		return p
	}
	m2 := .4
	if a < 21 {
		m2 = math.Max(.1, .5*math.Sqrt(a/21)*(1-s.Angle/35))
	}
	raw := 1 + m2*l/math.Min(h, 8)
	ratio := h / sg
	ref := 2 * ratio
	capLength := 4 + 2*math.Min(1, math.Max(0, (l-48)/24))
	peak := math.Min(raw, math.Min(3*ratio, capLength))
	p.raw, p.m2, p.peak = raw, m2, peak
	if !num(raw) || !num(m2) || !num(ref) || !num(peak) {
		p.issue = "Некорректные или неопределённые промежуточные величины Б.5."
		return p
	}
	// Agreed 0.65.10: B.13 describes increased local loads only.
	// Check before B.6, including exact h=Sg/3.
	if h <= sg/3 || peak <= 1 {
		p.noDrift = true
		return p
	}
	b := 2 * math.Min(h, 8)
	p.widthMethod = "2h"
	if raw > ref {
		p.denominator = ref - (1 - 2*m2)
		p.widthLimit = 5 * math.Min(h, 3.2)
		// Avoid evaluating N/D unless its value is below the cap.
		// N is finite for ordinary engineering data; reject extreme overflow
		// explicitly instead of emitting an invalid epure.
		factor := raw - 1 + 2*m2
		if !num(factor) || factor <= 0 || !num(p.denominator) || !num(p.widthLimit) || p.widthLimit <= 0 {
			p.issue = "Некорректные промежуточные величины Б.6."
			return p
		}
		if p.denominator <= 0 {
			b = p.widthLimit
			p.widthMethod = "nonpositive"
		} else {
			// Compare in scaled form when either product could overflow.
			// N=2h*factor, threshold D*bпред.
			if h <= math.MaxFloat64/2 && 2*h <= math.MaxFloat64/factor {
				p.numerator = 2 * h * factor
			}
			if p.numerator > 0 && p.denominator <= math.MaxFloat64/p.widthLimit {
				if p.numerator >= p.denominator*p.widthLimit {
					b = p.widthLimit
					p.widthMethod = "capped"
				} else {
					b = p.numerator / p.denominator
					p.widthMethod = "quotient"
				}
			} else {
				// Positive terms only; log comparison prevents intermediate overflow.
				// In this exceptional branch evaluate only a bounded quotient.
				logN := math.Log(2) + math.Log(h) + math.Log(factor)
				logD := math.Log(p.denominator)
				if logN >= logD+math.Log(p.widthLimit) {
					b = p.widthLimit
					p.widthMethod = "capped"
				} else {
					b = math.Exp(logN - logD)
					p.widthMethod = "quotient"
				}
			}
		}
	}
	if !num(b) || b <= 0 {
		p.issue = "Длина снегового мешка неположительна или неопределена."
		return p
	}
	p.width = b
	var bg float64
	switch {
	case b >= l:
		bg = 1 - 2*m2
	case raw <= ref:
		if l-h <= 0 {
			p.issue = "Формула фонового коэффициента Б.8(е) неприменима: L − h ≤ 0."
			return p
		}
		bg = 1 - m2*l/(l-h)
	default:
		bg = math.Max(.2, (l-.5*peak*b)/(l-.5*b))
	}
	p.background = bg
	if !num(bg) || bg < 0 || bg > peak {
		p.issue = fmt.Sprintf("Фоновый коэффициент Б.8(е) = %.12g недопустим при μmax = %.12g.", bg, peak)
	}
	return p
}

func snowParapetCases(s SnowCalc) []SnowCase {
	l, h, sg := s.Span, s.H, s.Ground
	var out []SnowCase
	if h > sg/2 {
		peak := math.Min(3, 2*h/sg)
		out = append(out, snowCase("1. Местная нагрузка у парапета", snowNormSource+", Б.13, рисунок Б.16", fmt.Sprintf("h=%s м, μmax=%s, b=2h=%s м; после b μ=1", decimalInput(h, 3), decimalInput(peak, 3), decimalInput(2*h, 3)), snowExactDrift(l, 2*h, peak, 1)...))
	}
	if snowParapetExtraApplicable(s) {
		p := snowParapetB8(s)
		if p.issue == "" && !p.noDrift {
			note := fmt.Sprintf("Б.13(в): независимый вариант Б.8; m₂=%s; μ по (Б.5)=%s; μmax=%s; b=%s м; μ₁=%s", decimalInput(p.m2, 4), decimalInput(p.raw, 4), decimalInput(p.peak, 4), decimalInput(p.width, 3), decimalInput(p.background, 4))
			out = append(out, snowCase(fmt.Sprintf("%d. Дополнительная проверка снегомешка", len(out)+1), snowNormSource+", Б.13(в) и Б.8, рисунок Б.11", note, snowExactDrift(l, p.width, p.peak, p.background)...))
		}
	}
	if len(out) == 0 {
		out = append(out, snowCase("1. Основная нагрузка", snowNormSource+", Б.13, рисунок Б.16", "Равномерная снеговая нагрузка без местного снегового мешка", snowMuInterval(0, l, 1)))
	}
	return out
}

// For legacy saved calculations, require recalculation rather than silently
// replacing previously stored ordinates. Formula-domain issues for valid input
// are now interpreted as absence of the additional drift (user decision).
func snowParapetWarning(s SnowCalc) string {
	if s.Shape != "parapet" || len(s.Cases) == 0 {
		return ""
	}
	expected := snowParapetCases(s)
	if len(expected) == len(s.Cases) {
		ok := true
		for _, c := range s.Cases {
			if !snowParapetWordCurrent(s, c) {
				ok = false
				break
			}
		}
		if ok {
			return ""
		}
	}
	return "ВНИМАНИЕ: сохранённые загружения не соответствуют актуальной методике. Выполните повторный расчёт."
}

const snowParapetNoDriftMessage = "Снеговой мешок не образуется"

func snowParapetStatus(s SnowCalc) string {
	if s.Shape != "parapet" || len(s.Cases) == 0 {
		return ""
	}
	if w := snowParapetWarning(s); w != "" {
		return w
	}
	if len(s.Cases) == 1 && strings.Contains(s.Cases[0].Title, "Основная нагрузка") {
		return snowParapetNoDriftMessage
	}
	return ""
}
func snowParapetMethodNotes() []string {
	return []string{
		"Б.13(в): L > 24 м или h > 1,2 м — независимые основания при α < 15°.",
		"Специальное ограничение 3h/Sg заменяет 2h/Sg только при определении максимальной ординаты по Б.8(д). Длина мешка по Б.8(г) определяется по предварительному μ* до ограничения.",
		"Примечание 3 к Б.8 для двух смежных покрытий к парапету не применяется. При μmax ≤ 1 дополнительный мешок не учитывается.",
		"При D ≤ 0 в Б.6 и μmax > 1 принимается предельная длина b = min(5h; 16). При D = 0 это предельный переход, при D < 0 — согласованное инженерное продолжение.",
		"Если формулы не дают допустимую эпюру мешка при корректных исходных данных, мешок считается отсутствующим по принятой инженерной трактовке. Равномерная эпюра выводится только при отсутствии обоих мешков.",
		"Определяющий вариант устанавливается по результатам расчёта конструкций. Это согласованные инженерные трактовки, не официальные разъяснения разработчиков СП.",
	}
}
