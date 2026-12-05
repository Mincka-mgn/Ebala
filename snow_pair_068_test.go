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
	// Independent B.5/B.7 ordinates, both positions of the lantern and
	// actual/boundary angles. Full triangle and both partial halves.
	for _, alpha := range []float64{29.4, 29.7, 30, 30.5} {
		for _, swap := range []bool{false, true} {
			s := sampleSnow("gable")
			s.Span = 12
			s.Width = 24
			s.Ground = 2
			s.Angle = alpha
			s.SlopeMode = "angle"
			s.RoofHeight = 10 + 6*math.Tan(alpha*math.Pi/180)
			r := SnowRoofPart{Shape: "skylight", Span: 18, Width: 24, Angle: 5, SlopeMode: "angle", RoofHeight: 10 + 9*math.Tan(5*math.Pi/180), SkylightWidth: 6, LanternHeight: 2}
			if swap {
				s.Shape = "skylight"
				s.Span, s.Angle, s.RoofHeight, s.SkylightWidth, s.H = r.Span, r.Angle, r.RoofHeight, r.SkylightWidth, r.LanternHeight
				r = SnowRoofPart{Shape: "gable", Span: 12, Width: 24, Angle: alpha, SlopeMode: "angle", RoofHeight: 10 + 6*math.Tan(alpha*math.Pi/180)}
			}
			s.RightRoof = &r
			z, e := SnowCompute(s)
			if e != nil {
				t.Fatal(e)
			}
			if !snowB7Applied(z) || len(z.BoundaryWarnings) > 0 {
				t.Fatal("B7 unavailable", alpha, swap, z.BoundaryWarnings)
			}
			dx := 0.
			if swap {
				dx = 18
			}
			seen := map[string]map[string]bool{}
			modes := map[int]bool{}
			for _, c := range z.Cases {
				if !strings.Contains(c.Source, "вариант 2 Б.5, рисунок Б.9") {
					continue
				}
				if (alpha < 30) != (len(c.Boundary) > 0) {
					t.Fatal("actual/boundary triangle", alpha, c.Title)
				}
				plain, _, _ := strings.Cut(c.LanternGroup, " / ")
				mode := 0
				if strings.Contains(plain, "частичное загружение 1") {
					mode = 1
				}
				if strings.Contains(plain, "частичное загружение 2") {
					mode = 2
				}
				want1, want2 := 1., 1.
				if mode == 1 {
					want2 = 0
				}
				if mode == 2 {
					want1 = 0
				}
				if math.Abs(snowMuAt(c, dx+3)-want1) > 1e-9 || math.Abs(snowMuAt(c, dx+6)) > 1e-9 || math.Abs(snowMuAt(c, dx+9)-want2) > 1e-9 {
					t.Fatal("triangle ordinates", alpha, swap, mode, c.Intervals)
				}
				for _, v := range c.Intervals {
					if math.Abs(v.X1-dx) < 1e-9 && math.Abs(v.Mu-2*want1) > 1e-9 {
						t.Fatal("left end", v)
					}
					if math.Abs(v.X2-(dx+12)) < 1e-9 && math.Abs(v.endMu()-2*want2) > 1e-9 {
						t.Fatal("right end", v)
					}
				}
				modes[mode] = true
				if seen[c.LanternGroup] == nil {
					seen[c.LanternGroup] = map[string]bool{}
				}
				seen[c.LanternGroup][c.LanternZone] = true
			}
			if alpha < 29.5 {
				if len(seen) != 0 {
					t.Fatal("triangle outside angle range")
				}
				continue
			}
			if len(modes) != 3 {
				t.Fatal("missing full/partial triangle", alpha, swap, modes)
			}
			for k, zones := range seen {
				if !zones["A"] || !zones["B"] || !zones["C"] {
					t.Fatal("incomplete joint zones", k, zones)
				}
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

	// API regression: full combinations from a mixed pair retain the
	// additional stored boundary epure, with exact factual coordinates.
	s = sampleSnow("mono")
	s.Ground = 2
	s.Gamma = 1.4
	s.Span = 6
	s.Width = 24
	s.Angle = -30.4
	s.SlopeMode = "angle"
	s.RoofHeight = 10 + 6*math.Tan(30.4*math.Pi/180)
	s.Exposed = false
	s.RightRoof = &SnowRoofPart{Shape: "mono", Span: 6, Width: 24, Angle: -20, SlopeMode: "angle", RoofHeight: 10}
	z, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if z.Angle != -30.4 || z.RightRoof.Angle != -20 || math.Abs(z.Rise+6*math.Tan(30.4*math.Pi/180)) > 1e-10 {
		t.Fatal("geometry changed")
	}
	res := apiSnowResult(z).(map[string]any)
	combinations := res["combined_loads"].([]any)
	found := map[float64]bool{}
	for _, x := range combinations {
		c := x.(map[string]any)
		ps := c["parts"].([]any)
		if len(ps) != 2 {
			t.Fatal("missing complete pair", c)
		}
		l, r := ps[0].(map[string]any), ps[1].(map[string]any)
		if l["roof_side"] != "left" || r["roof_side"] != "right" || r["x_offset_m"] != 6.0 {
			t.Fatal("wrong coordinates", ps)
		}
		li, ri := l["intervals"].([]apiSnowInterval), r["intervals"].([]apiSnowInterval)
		if len(li) != 1 || len(ri) != 1 || li[0].X1 != 0 || li[0].X2 != 6 || ri[0].X1 != 6 || ri[0].X2 != 12 || ri[0].Mu1 != 1 || ri[0].Mu2 != 1 {
			t.Fatal("incorrect pair ordinates", li, ri)
		}
		for _, want := range []float64{.9866666666666667, 1} {
			if math.Abs(li[0].Mu1-want) < 1e-12 {
				if math.Abs(li[0].Mu2-want) > 1e-12 || math.Abs(li[0].Norm1-2*want) > 1e-12 || math.Abs(li[0].Design1-2.8*want) > 1e-12 || math.Abs(ri[0].Design1-2.8) > 1e-12 {
					t.Fatal("wrong load values", li, ri)
				}
				found[want] = true
			}
		}
	}
	if len(found) != 2 {
		t.Fatal("boundary combination lost", combinations)
	}
}
