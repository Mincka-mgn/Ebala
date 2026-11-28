package main

import (
	"fmt"
	"strings"
)

// Н-02.2: each element of strips is one contiguous side area; adjacent
// lanterns share their middle area. Full and empty masks are excluded.
func snowLanternMasks(length float64, strips [][2]float64) [][]SnowInterval {
	n := len(strips)
	if n < 2 || n > 12 {
		return nil
	} // current geometry has at most 3 strips
	out := make([][]SnowInterval, 0, (1<<n)-2)
	for bits := 1; bits < (1<<n)-1; bits++ {
		a := []SnowInterval{}
		x := 0.
		for j, v := range strips {
			if v[0] > x {
				a = append(a, snowMuInterval(x, v[0], 0))
			}
			mu := 0.
			if bits&(1<<j) != 0 {
				mu = 1
			}
			a = append(a, snowMuInterval(v[0], v[1], mu))
			x = v[1]
		}
		if x < length {
			a = append(a, snowMuInterval(x, length, 0))
		}
		out = append(out, a)
	}
	return out
}

func snowAlignedLanternCases(left, right SnowRoofPart, lc, rc []SnowCase) []SnowCase {
	L := left.Span + right.Span
	lb := (left.Span - left.SkylightWidth) / 2
	rb := (right.Span - right.SkylightWidth) / 2
	strips := [][2]float64{{0, lb}, {lb + left.SkylightWidth, left.Span + rb}, {left.Span + rb + right.SkylightWidth, L}}
	masks := snowLanternMasks(L, strips)
	find := func(cases []SnowCase, n int, z string) SnowCase {
		prefix := fmt.Sprintf("%d%s.", n, z)
		for _, c := range cases {
			if strings.HasPrefix(c.Title, prefix) {
				return c
			}
		}
		return SnowCase{}
	}
	shift := func(c SnowCase, d float64) []SnowInterval {
		out := append([]SnowInterval(nil), c.Intervals...)
		for i := range out {
			out[i].X1 += d
			out[i].X2 += d
		}
		return out
	}
	out := []SnowCase{}
	altL := len(find(lc, 7, "A").Intervals) > 0
	altR := len(find(rc, 7, "A").Intervals) > 0
	for variant := 1; variant <= 3; variant++ {
		if variant == 3 && !altL && !altR {
			continue
		}
		l, r := variant, variant
		title := fmt.Sprintf("Вариант %d", variant)
		if variant == 2 && (altL || altR) {
			title = "Вариант 2. Реализация А (формула СП)"
		}
		if variant == 3 {
			l, r = 2, 2
			if altL {
				l = 7
			}
			if altR {
				r = 7
			}
			title = "Вариант 2. Реализация Б (отсутствие повышенного накопления)"
		}
		base := []SnowCase{}
		for _, z := range []string{"A", "B", "C"} {
			c := snowCase("Зона "+z, "Б.3; п. 10.4", "Зоны A, B, C действуют одновременно.", snowMuInterval(0, L, 1))
			if z != "B" {
				a, b := find(lc, l, z), find(rc, r, z)
				if len(a.Intervals) == 0 || len(b.Intervals) == 0 {
					return nil
				}
				c.Intervals = append(shift(a, 0), shift(b, left.Span)...)
				c.Note = "Левый фонарь: " + a.Note + " Правый фонарь: " + b.Note
			}
			c.LanternGroup = title + " — полное загружение"
			c.LanternZone = z
			base = append(base, c)
		}
		out = append(out, base...)
		for i, mask := range masks {
			names := []string{}
			for j, label := range []string{"левый", "средний", "правый"} {
				if (i+1)&(1<<j) != 0 {
					names = append(names, label)
				}
			}
			for _, c := range base {
				c.LanternGroup = title + " — частичное загружение: " + strings.Join(names, ", ")
				c.Intervals = snowNormMaskedProfile(c.Intervals, mask)
				c.Note += " На выбранных участках исходные μ сохранены, вне их μ=0."
				out = append(out, c)
			}
		}
	}
	// Retain independent local B.8 checks already provided by each single
	// lantern solver. They are not additional masks of the B.3 full cases.
	for _, c := range lc {
		if strings.Contains(c.Title, "Дополнительное местное") {
			c.Title = "Левый пролёт: " + c.Title
			c.Intervals = append(shift(c, 0), snowMuInterval(left.Span, L, 1))
			out = append(out, c)
		}
	}
	for _, c := range rc {
		if strings.Contains(c.Title, "Дополнительное местное") {
			c.Title = "Правый пролёт: " + c.Title
			c.Intervals = append([]SnowInterval{snowMuInterval(0, left.Span, 1)}, shift(c, left.Span)...)
			out = append(out, c)
		}
	}
	return out
}
