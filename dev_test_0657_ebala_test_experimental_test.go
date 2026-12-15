//go:build ebala_test_experimental && ebala_dev

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"math"
	"math/rand"
	"testing"
)

func Test0657DevSnowDeferredExperimental(t *testing.T) {
	r := rand.New(rand.NewSource(20261127))
	for _, shape := range []string{"flat", "mono", "gable", "vault", "skylight", "cone", "dome", "multi_gable", "multi_vault", "shed", "parapet", "double_step", "hanging", "superstructure", "snow_slide"} {
		for i := 1; i <= 24; i++ {
			s, _ := devSnowExample(shape, "none", i, r)
			out, e := SnowCompute(s)
			if e != nil {
				t.Fatalf("%s %d: %v", shape, i, e)
			}
			if len(out.Cases) == 0 {
				t.Fatalf("%s %d no cases", shape, i)
			}
			if shape == "vault" && i == 1 && len(snowPresentations(out)) < 2 {
				t.Fatal("vault example must exercise uneven snow")
			}
			if shape == "parapet" && i == 1 {
				p := snowParapetB8(out)
				if len(out.Cases) != 2 || math.Abs(p.raw-10.6) > 1e-10 || p.width != 10 || p.peak != 4 || math.Abs(p.background-28./43) > 1e-10 {
					t.Fatal("B13 reference")
				}
				area := func(c SnowCase) float64 {
					sum := 0.
					for _, v := range c.Intervals {
						sum += (v.X2 - v.X1) * (out.Q(v.Mu) + out.Q(v.endMu())) / 2
					}
					return sum
				}
				if math.Abs(area(out.Cases[0])-52) > 1e-9 || math.Abs(area(out.Cases[1])-48) > 1e-9 {
					t.Fatal("B13 reference areas")
				}
			}
		}
	}
	for _, left := range []string{"flat", "mono", "gable", "vault", "skylight"} {
		for _, right := range []string{"flat", "mono", "gable", "vault", "skylight"} {
			for i := 1; i <= 8; i++ {
				s, _ := devSnowExample(left, right, i, r)
				if _, e := SnowCompute(s); e != nil {
					t.Fatalf("%s/%s %d: %v", left, right, i, e)
				}
			}
		}
	}
}
