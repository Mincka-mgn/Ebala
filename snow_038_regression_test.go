package main

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// Cross-check all half-arches, boundaries and independent adjacent-vault variants.
func Test038SnowPartialSegments(t *testing.T) {
	for _, sh := range []string{"vault", "multi_vault"} {
		s := defaultSnowCalc()
		s.Shape = sh
		s.Span = 20
		s.Rise = 5
		s.Ground = 2
		s.Count = 4
		got, err := SnowCompute(s)
		if err != nil {
			t.Fatal(err)
		}
		examined := 0
		for _, c := range got.Cases {
			if !strings.HasPrefix(c.Title, "Частич") {
				continue
			}
			examined++
			for _, v := range c.Intervals {
				if sh == "vault" && v.maxMu() > 0 {
					mid := (v.X1 + v.X2) / 2
					want := math.Max(0, math.Cos(1.5*snowVaultAngle(s.Span, s.Rise, mid)*math.Pi/180))
					if math.Abs(want-v.muAt(mid)) > snowVaultMuTolerance+1e-12 {
						t.Errorf("vault interval %v: got %g want %g", v, v.muAt(mid), want)
					}
				}
			}
		}
		if examined < 2 {
			t.Errorf("%s: insufficient partial cases %d", sh, examined)
		}
	}
}

func Test038MultiGableNormativePatterns(t *testing.T) {
	for _, n := range []int{2, 3, 4, 12} {
		for _, angle := range []float64{20, 20.01, 35, 60, 70} {
			s := defaultSnowCalc()
			s.Shape = "multi_gable"
			s.Count = n
			s.Span = 20
			s.Angle = angle
			s.Ground = 2
			got, err := SnowCompute(s)
			if err != nil {
				t.Fatal(err)
			}
			all := 0
			pairs := 0
			mu := 1.0
			for _, c := range got.Cases {
				if !strings.HasPrefix(c.Title, "Частичная") || strings.Contains(c.Title, "исходный вариант") {
					continue
				}
				if len(c.Intervals) != 2*n {
					t.Fatalf("n=%d angle=%.2f intervals %d", n, angle, len(c.Intervals))
				}
				if strings.Contains(c.Title, "один скат в каждом") {
					all++
					for j := 0; j < n; j++ {
						v := c.Intervals[2*j].Mu
						w := c.Intervals[2*j+1].Mu
						if mu > 0 && math.Abs(v+w-mu) > 1e-12 {
							t.Errorf("n=%d alpha=%g span=%d: wrong one slope (%v,%v)", n, angle, j, v, w)
						}
					}
				}
				if strings.Contains(c.Title, "два смежных ската") {
					pairs++
				}
			}
			if angle <= 20 {
				if all != 0 || pairs != 0 {
					t.Errorf("angle=%g must not create partial", angle)
				}
			} else if all != 4 || pairs != minInt(2, n-1) {
				t.Errorf("%s: all=%d pairs=%d", fmt.Sprintf("n=%d angle=%g", n, angle), all, pairs)
			}
		}
	}
}
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func Test038MonoSignNormalization(t *testing.T) {
	for _, tc := range []struct{ a, mu float64 }{{0, 1}, {20, 1}, {30, 1}, {30.4, 0.9866666666666667}, {40, 0.6666666666666667}, {45, .5}, {59.7, .01}, {60, 0}, {65, 0}} {
		a := tc.a
		for _, sign := range []float64{-1, 1} {
			s := defaultSnowCalc()
			s.Shape = "mono"
			s.Angle = a * sign
			s.Ground = 2
			got, e := SnowCompute(s)
			if e != nil {
				t.Fatal(e)
			}
			expected := tc.mu
			if got.Angle != a*sign || math.Abs(got.Rise-s.Span*math.Tan(a*sign*math.Pi/180)) > 1e-10 {
				t.Fatal("signed geometry was changed")
			}
			if len(got.Cases) == 0 {
				t.Fatal("no variants")
			}
			if math.Abs(got.Cases[0].Intervals[0].Mu-expected) > 1e-12 {
				t.Errorf("%g: %g != %g", sign*a, got.Cases[0].Intervals[0].Mu, expected)
			}
		}
	}
}
