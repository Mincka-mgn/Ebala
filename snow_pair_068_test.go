package main

import (
	"math"
	"strings"
	"testing"
)

func Test068FinalPairMath(t *testing.T) {
	for _, shape := range []string{"gable", "vault"} {
		for _, off := range []float64{0, .999, 1, 1.001} {
			s := sampleSnow(shape)
			s.Ground = 2
			s.Span = 12
			s.Width = 20
			s.RoofHeight = 10
			s.Angle = 10
			s.SlopeMode = "angle"
			r := SnowRoofPart{Shape: shape, Span: 18, Width: 20, Angle: 30, SlopeMode: "angle"}
			if shape == "vault" {
				s.Rise = 1.2
				s.SlopeMode = "height"
				r.Rise = 3.6
				r.SlopeMode = "height"
				r.RoofHeight = 10 - s.Rise + r.Rise + off
			} else {
				r.RoofHeight = 10 - 6*math.Tan(10*math.Pi/180) + 9*math.Tan(30*math.Pi/180) + off
			}
			s.RightRoof = &r
			z, e := SnowCompute(s)
			if e != nil {
				t.Fatal(e)
			}
			if off < 1 {
				if !snowGeneralPairApplied(z) || snowPairWarning(z) != "" {
					t.Fatal("general pair", shape, off)
				}
				if math.Abs(z.Cases[0].Intervals[len(z.Cases[0].Intervals)-1].X2-30) > 1e-8 {
					t.Fatal("length")
				}
				tri := false
				for _, c := range z.Cases {
					if strings.Contains(c.Title, "Б.9") || strings.Contains(c.Title, "Снег в ендовах") {
						if math.Abs(snowMuAt(c, 6)) < 1e-8 && math.Abs(snowMuAt(c, 12)-2) < 1e-8 && math.Abs(snowMuAt(c, 21)) < 1e-8 {
							tri = true
						}
					}
				}
				if !tri {
					t.Fatal("missing full triangle", shape)
				}
			} else if !snowHasStepGroups(z) {
				t.Fatal("expected B8", shape, off)
			}
		}
	}
}
func Test068FinalB7(t *testing.T) {
	for _, l := range []float64{35.999, 36, 36.001, 40} {
		for _, swap := range []bool{false, true} {
			s := sampleSnow("gable")
			s.Ground = 2
			s.Angle = 5
			s.Span = l
			s.Width = 30
			s.RoofHeight = 10
			s.SlopeMode = "angle"
			r := SnowRoofPart{Shape: "skylight", Span: l, Width: 30, RoofHeight: 10, Angle: 5, SlopeMode: "angle", SkylightWidth: l - 24, LanternHeight: 4}
			if swap {
				s.Shape = "skylight"
				s.SkylightWidth = l - 24
				s.H = 4
				r.Shape = "gable"
			}
			s.RightRoof = &r
			z, e := SnowCompute(s)
			if e != nil {
				t.Fatal(e)
			}
			if !snowB7Applied(z) || snowPairWarning(z) != "" {
				t.Fatal("missing B7", l, swap)
			}
			found := false
			for _, c := range z.Cases {
				if strings.Contains(c.Source, "Б.7б") {
					found = true
					if math.Abs(z.MaxMu(c)-4) > 1e-8 {
						t.Fatal("independent B7 peak", z.MaxMu(c))
					}
					if c.Intervals[0].X1 != 0 || math.Abs(c.Intervals[len(c.Intervals)-1].X2-2*l) > 1e-8 {
						t.Fatal("drift extent")
					}
				}
			}
			if found != (l > 36) {
				t.Fatal("B7 threshold", l, swap, found)
			}
		}
	}
}
func Test068FinalOptionAndAPI(t *testing.T) {
	off := false
	s := sampleSnow("gable")
	s.Ground = 2
	s.Angle = 30
	s.Span = 10
	s.Width = 20
	s.RoofHeight = 10
	s.SlopeMode = "angle"
	s.RightRoof = &SnowRoofPart{Shape: "gable", Span: 10, Width: 20, RoofHeight: 10, Angle: 30, SlopeMode: "angle"}
	z, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	views, table := snowCompactReport(z, snowReportViews(z))
	if len(views) != 3 || table == "" {
		t.Fatal("common report", len(views), len(table))
	}
	s.AdditionalLoads = &off
	z, e = SnowCompute(s)
	if e != nil || len(z.Cases) != 3 {
		t.Fatal("optional", len(z.Cases), e)
	}
	s.RightRoof.RoofHeight = 12
	s.AdditionalLoads = nil
	z, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if n := len(snowAPICombined(z)); n != 56 {
		t.Fatal("step combinations", n)
	}
	views, table = snowCompactReport(z, snowReportViews(z))
	if len(views) != 11 || table == "" {
		t.Fatal("step report", len(views), len(table))
	}
	s.AdditionalLoads = &off
	z, e = SnowCompute(s)
	if e != nil || len(snowAPICombined(z)) != 12 {
		t.Fatal("step no optional", len(snowAPICombined(z)), e)
	}
	s.RightRoof.RoofHeight = 10
	s.StepGap = 2
	s.AdditionalLoads = nil
	z, e = SnowCompute(s)
	if e != nil || len(snowAPICombined(z)) != 49 {
		t.Fatal("separated", len(snowAPICombined(z)), e)
	}
	views, table = snowCompactReport(z, snowReportViews(z))
	if len(views) != 10 || table == "" {
		t.Fatal("separated report", len(views), len(table))
	}
	comb := snowAPICombined(z)[0].(map[string]any)
	parts := comb["parts"].([]any)
	if len(parts) != 2 || parts[1].(map[string]any)["x_offset_m"] != 12.0 {
		t.Fatal("gap coordinate", parts)
	}
	s.AdditionalLoads = &off
	z, e = SnowCompute(s)
	if e != nil || len(snowAPICombined(z)) != 9 {
		t.Fatal("separated no optional", len(snowAPICombined(z)), e)
	}
	s.RightRoof = nil
	s.Shape = "flat"
	s.Span = 101
	s.Width = 101
	s.LongitudinalSteps = []float64{40, 61}
	z, e = SnowCompute(s)
	if e != nil || len(z.Cases) != 3 {
		t.Fatal("mandatory plan loads lost", len(z.Cases), e)
	}
}
