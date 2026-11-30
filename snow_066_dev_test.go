//go:build ebala_dev

package main

import (
	"math"
	"math/rand"
	"testing"
)

func Test066PairedExamples(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for _, a := range []string{"flat", "mono", "gable", "vault", "skylight"} {
		for _, b := range []string{"flat", "mono", "gable", "vault", "skylight"} {
			for n := 1; n <= 3; n++ {
				s, _ := devSnowExample(a, b, n, rng)
				if s.RightRoof == nil || s.RightRoof.Width == s.Width {
					t.Fatal(a, b, n, "missing distinct geometry")
				}
				out, e := SnowCompute(s)
				if e != nil {
					t.Fatal(a, b, n, e)
				}
				left := SnowRoofPart{Shape: out.Shape, Span: out.Span, Angle: out.Angle, Rise: out.Rise, RoofHeight: out.RoofHeight, SlopeMode: out.SlopeMode}
				want := 4.0
				if n%2 == 0 {
					want = -4
				}
				got := snowEdgeAtAbutment(left, true) - snowEdgeAtAbutment(*out.RightRoof, false)
				if math.Abs(got-want) > 1e-8 {
					t.Fatalf("%s/%s %d: edge difference %g want %g", a, b, n, got, want)
				}
				if b == "skylight" {
					f := s.RightRoof.Span / 2 * math.Tan(s.RightRoof.Angle*math.Pi/180)
					if math.Abs(s.RightRoof.Rise-f) > 1e-9 {
						t.Fatal("right lantern generator rise", s.RightRoof.Rise, f)
					}
				}
			}
		}
	}
}
