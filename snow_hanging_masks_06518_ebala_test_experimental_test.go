//go:build ebala_test_experimental

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func Test06518HangingMasks(t *testing.T) {
	for _, b := range []float64{24, 18, 9.6, .1} {
		s := defaultSnowCalc()
		s.Shape = "hanging"
		s.Span = 24
		s.Width = 36
		s.HangingWidth = b
		v, e := SnowCompute(s)
		if e != nil {
			t.Fatal(e)
		}
		for _, c := range v.Cases {
			if strings.Contains(c.Title, "Зеркальное") || strings.Contains(c.Title, "зеркальное") {
				t.Fatal("duplicate reflection", c.Title)
			}
		}
		if b == 24 {
			if len(v.Cases) != 3 {
				t.Fatal(len(v.Cases))
			}
			continue
		}
		if len(v.Cases) != 11 {
			t.Fatal(len(v.Cases))
		}
		counts := map[int]int{}
		seen := map[SnowPlanMask]bool{}
		for _, c := range v.Cases[3:] {
			p := c.PlanMask
			if p == nil {
				t.Fatal(c.Title)
			}
			if seen[*p] {
				t.Fatal("duplicate mask", p)
			}
			seen[*p] = true
			counts[p.Variant]++
			fraction := (p.X2 - p.X1) * (p.Y2 - p.Y1) / (s.Span * s.Width)
			if fraction != .5 && fraction != .25 {
				t.Fatal(fraction)
			}
			src := v.Cases[p.Variant-1]
			for i := 0; i < 100; i++ {
				for j := 0; j < 20; j++ {
					x, y := (float64(i)+.5)*s.Span/100, (float64(j)+.5)*s.Width/20
					want := 0.
					if x >= p.X1 && x <= p.X2 && y >= p.Y1 && y <= p.Y2 {
						want = snowMuAt(src, x)
					}
					if p.Variant == 3 && want > 0 {
						normsNear(t, want, 1.25*s.Span/b)
					}
					normsNear(t, snowHangingPlanMu(c, x, y), want)
				}
			}
			if p.Variant == 3 {
				normsNear(t, v.MaxMu(c), 1.25*s.Span/b)
			}
			areaMu := 0.
			for _, z := range c.Intervals {
				areaMu += (z.X2 - z.X1) * z.Mu * (p.Y2 - p.Y1)
			}
			if areaMu > 1.25*s.Span*s.Width/2+1e-8 || math.IsNaN(areaMu) {
				t.Fatal(areaMu)
			}
		}
		if counts[1] != 3 || counts[2] != 3 || counts[3] != 2 {
			t.Fatal(counts)
		}
		raw, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		var a SnowCalc
		if e = json.Unmarshal(raw, &a); e != nil {
			t.Fatal(e)
		}
		if a.Cases[10].PlanMask == nil {
			t.Fatal("missing mask after persistence")
		}
	}
}
