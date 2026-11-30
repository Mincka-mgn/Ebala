//go:build ebala_test_experimental

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"math"
	"testing"
)

func TestSnowV030IndependentRoofSections(t *testing.T) {
	s := sampleSnow("step")
	s.UpperRoof = SnowRoofPart{Shape: "gable", Span: 20, Angle: 20, EdgeLevel: 10}
	s.LowerRoof = SnowRoofPart{Shape: "mono", Span: 14, Rise: 1.5, SlopeMode: "height", EdgeLevel: 6}
	s.Upper = 20
	s.Lower = 14
	s.H = 4
	s.Span = 34
	s.Angle = 6
	s.Rise = 1.5
	x, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(x.Cases) < 4 {
		t.Fatalf("upper and lower alternatives omitted: %d", len(x.Cases))
	}
	if math.Abs(x.Cases[0].Intervals[0].X1) > 1e-6 || x.Cases[0].LocalRoof == nil || x.Cases[0].RoofGroup != "Верхнее покрытие" {
		t.Fatal("upper roof local origin/group missing")
	}
	found := false
	for _, c := range x.Cases {
		if c.RoofGroup == "Верхнее покрытие" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing independent upper variants")
	}
}
