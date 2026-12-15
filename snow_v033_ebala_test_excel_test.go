//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"math"
	"testing"
)

func TestSnowV033ExportPairLanternsDeferredExcel(t *testing.T) {
	s := defaultSnowCalc()
	s.Ground = 2.5
	s.Shape = "skylight"
	s.Span = 18
	s.Width = 24
	s.RoofHeight = 9
	s.H = 2
	s.SkylightWidth = 6
	s.Angle = 10
	s.Rise = (s.Span - s.SkylightWidth) / 2 * math.Tan(s.Angle*math.Pi/180)
	r := SnowRoofPart{Shape: "skylight", Span: 24, Width: 24, RoofHeight: s.RoofHeight, SkylightWidth: 7, LanternHeight: 1.5, Angle: 12, SlopeMode: "angle"}
	r.Rise = (r.Span - r.SkylightWidth) / 2 * math.Tan(r.Angle*math.Pi/180)
	r.RoofHeight = s.RoofHeight - s.Rise + r.Rise
	r.EdgeLevel = r.RoofHeight - r.Rise
	s.RightRoof = &r
	out, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Cases) < 5 {
		t.Fatalf("not enough cases: %d", len(out.Cases))
	}
	// Main check: neither document writer may panic on two independent lanterns.
	d := t.TempDir()
	if err = ExportSnowWord(out, d+"/two_lanterns.docx"); err != nil {
		t.Fatal(err)
	}
	if err = ExportSnowExcel(out, d+"/two_lanterns.xlsx"); err != nil {
		t.Fatal(err)
	}
}
