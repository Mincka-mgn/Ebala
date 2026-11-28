package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

type snowB8Variant struct {
	result snowB8Result
	zone   string
}

func snowB8Variants(s SnowCalc) ([]snowB8Variant, error) {
	u, d := s.stepRoofs()
	gu, gd := snowTransportDefault(u), snowTransportDefault(d)
	base, e := snowB8Compute(s)
	if e != nil {
		return nil, e
	}
	if !base.applicable {
		return nil, nil
	}
	a, b := gu.HasObstacle && gu.EndDistance > 12, gd.HasObstacle && gd.EndDistance > 12
	if !a && !b {
		return []snowB8Variant{{base, ""}}, nil
	}
	width := d.Width
	if width <= 0 {
		width = s.Width
	}
	if u.Span > 0 && u.Width > 0 {
		width = math.Min(width, u.Width)
	}
	limits := []float64{0, width}
	if a && gu.EndDistance < width {
		limits = append(limits, gu.EndDistance)
	}
	if b && gd.EndDistance < width {
		limits = append(limits, gd.EndDistance)
	}
	sort.Float64s(limits)
	out := []snowB8Variant{}
	for i := 1; i < len(limits); i++ {
		lo, hi := limits[i-1], limits[i]
		if hi <= lo {
			continue
		}
		mid := (lo + hi) / 2
		x, y := gu, gd
		x.EndStrip = a && mid < gu.EndDistance
		y.EndStrip = b && mid < gd.EndDistance
		t := s
		t.UpperRoof = u
		t.LowerRoof = d
		t.UpperRoof.Transport = &x
		t.LowerRoof.Transport = &y
		v, e := snowB8Compute(t)
		if e != nil {
			return nil, e
		}
		zone := fmt.Sprintf("Продольный участок %.3f–%.3f м от общего торца.", lo, hi)
		if x.EndStrip {
			zone += " Верхний фонарь не учитывается (d₁>12 м)."
		}
		if y.EndStrip {
			zone += " Нижний фонарь не учитывается (d₂>12 м)."
		}
		out = append(out, snowB8Variant{v, zone})
	}
	return out, nil
}
func snowTransportTrace(g SnowTransportGeometry, l float64) string {
	terms := []string{}
	for _, p := range g.Profiles {
		n := math.Min(l, p.Length)
		if n <= 0 {
			break
		}
		if g.TransverseLantern {
			p.TransverseLantern = true
		}
		terms = append(terms, fmt.Sprintf("%.3f×%.3f", n, snowTransportMu(p)))
		l -= n
	}
	return strings.Join(terms, " + ")
}
func snowTransportNumber(s string) (float64, error) {
	v, e := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(s), ",", "."), 64)
	if e != nil || !num(v) {
		return 0, fmt.Errorf("Некорректное число %q", s)
	}
	return v, nil
}
func snowParseTransportProfiles(s string) ([]SnowTransportProfile, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	out := []SnowTransportProfile{}
	for _, row := range strings.Split(s, ";") {
		p := strings.SplitN(strings.TrimSpace(row), ":", 2)
		if len(p) != 2 {
			return nil, fmt.Errorf("Участки снегопереноса: длина:α или длина:свод f/l")
		}
		l, e := snowTransportNumber(p[0])
		if e != nil || l <= 0 {
			return nil, fmt.Errorf("Длина участка должна быть положительной")
		}
		part := SnowTransportProfile{Length: l, Span: l, Shape: "flat"}
		v := strings.ToLower(strings.TrimSpace(p[1]))
		if strings.HasPrefix(v, "свод ") {
			r, e := snowTransportNumber(strings.TrimPrefix(v, "свод "))
			if e != nil || r < 0 || r > .5 {
				return nil, fmt.Errorf("Для свода укажите 0≤f/l≤0,5")
			}
			part.Shape = "vault"
			part.Rise = r * l
		} else if v == "поперечный фонарь" {
			part.TransverseLantern = true
		} else {
			a, e := snowTransportNumber(v)
			if e != nil || math.Abs(a) >= 90 {
				return nil, fmt.Errorf("Угол участка должен быть меньше 90°")
			}
			part.Angle = a
		}
		out = append(out, part)
	}
	return out, nil
}
func snowFormatTransportProfiles(ps []SnowTransportProfile) string {
	out := []string{}
	for _, p := range ps {
		val := decimalInput(p.Angle, 3)
		if (p.Shape == "vault" || p.Shape == "multi_vault") && p.Span > 0 {
			val = "свод " + decimalInput(p.Rise/p.Span, 4)
		}
		if p.TransverseLantern {
			val = "поперечный фонарь"
		}
		out = append(out, decimalInput(p.Length, 3)+":"+val)
	}
	return strings.Join(out, "; ")
}
