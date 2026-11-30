package main

import (
	"math"
	"testing"
)

func TestSnowV030LanternRunAndConeSpatial(t *testing.T) {
	s := sampleSnow("skylight")
	s.Span = 18
	s.SkylightWidth = 6
	s.Rise = 1
	s.SlopeMode = "height"
	s.Angle = 0
	x, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	want := math.Atan2(1, 9) * 180 / math.Pi
	if math.Abs(x.Angle-want) > 1e-6 {
		t.Fatalf("Lantern slope: %.4f != %.4f", x.Angle, want)
	}
	c := sampleSnow("cone")
	c.Angle = 25
	x, e = SnowCompute(c)
	if e != nil {
		t.Fatal(e)
	}
	if len(x.Cases) < 2 || len(x.Cases[1].Polar) < 200 {
		t.Fatal("polar sector not generated")
	}
	if x.Cases[1].Polar[0].Mu != 0 {
		t.Fatal("apex must have no drift")
	}
}
