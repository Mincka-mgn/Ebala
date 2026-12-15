package main

import (
	"math"
	"testing"
)

func snow048SphereConeSample() SnowCalc {
	s := defaultSnowCalc()
	s.Shape = "sphere_cone"
	s.Span = 18
	s.Width = 24
	s.RoofHeight = 8
	s.H = 6
	s.SkylightWidth = 6
	s.Angle = math.Atan(2.0/6.0) * 180 / math.Pi
	s.SlopeMode = "angle"
	return s
}

func Test048DomeOnionCap(t *testing.T) {
	s := sampleSnow("dome")
	s.Span = 18
	s.Rise = 14
	s.RoofHeight = 20
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatalf("f > D/2 must be accepted: %v", e)
	}
	if len(out.Cases) == 0 || len(out.Cases[0].Intervals) == 0 {
		t.Fatal("missing case")
	}
	first := out.Cases[0].Intervals
	if first[len(first)-1].X2 <= s.Span {
		t.Fatalf("overhanging zero-loaded annulus omitted: %v", first[len(first)-1])
	}
	if first[0].Mu > 0 || first[len(first)-1].Mu > 0 {
		t.Fatal("slope>60 zones must have zero snow")
	}
}
