package main

import (
	"strings"
	"testing"
)

func TestSnow045B2MirrorOnlyInCalculation(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "vault"
	s.Span = 20
	s.Rise = 3
	s.Ground = 2
	s, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	full, shown := len(s.Cases), len(snowPresentations(s))
	if shown >= full {
		t.Fatalf("mirrors should be removed from presentation, got %d/%d", shown, full)
	}
	for _, v := range snowPresentations(s) {
		if strings.Contains(v.Title, "зеркальн") {
			t.Fatal(v.Title)
		}
	}
}
func TestSnow045B3SimultaneousZones(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "skylight"
	s.Span = 24
	s.Width = 30
	s.H = 2
	s.SkylightWidth = 6
	s.Ground = 2
	s, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	views := snowPresentations(s)
	if len(views) < 2 {
		t.Fatalf("missing variants: %v", views)
	}
	for i := 0; i < 2; i++ {
		if len(views[i].Cases) != 3 || strings.Join(views[i].Zones, "") != "ABC" {
			t.Fatalf("B3 variant %d should have simultaneous A/B/C: %+v", i+1, views[i])
		}
		if views[i].Cases[1].Intervals[0].Mu != 1 {
			t.Fatal("end zone B must have mu 1")
		}
	}
}

func TestSnowAuditGroup3Regression(t *testing.T) {
	s := sampleSnow("skylight")
	s.Span, s.Width, s.SkylightWidth, s.H, s.RoofHeight, s.Angle, s.Ground = 24, 30, 6, .5, 15, 5, 2
	s.SlopeMode, s.JanuarySet, s.JanuaryTemp = "angle", true, -10
	calc, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(calc.Cases) != 27 {
		t.Fatal("missing raw A/B/C", len(calc.Cases))
	}
	views := snowPresentations(calc)
	if len(views) != 9 {
		t.Fatal("groups", len(views))
	}
	for i, v := range views {
		if len(v.Cases) != 3 || strings.Join(v.Zones, "") != "ABC" {
			t.Fatal(v.Title, v.Zones)
		}
		for j, c := range v.Cases {
			if c.LanternGroup == "" || c.LanternGroup != v.Cases[0].LanternGroup || c.LanternZone != v.Zones[j] {
				t.Fatal("group metadata", c)
			}
			if c.Title != calc.Cases[i*3+j].Title {
				t.Fatal("presentation must not add cases")
			}
		}
		b := v.Cases[1]
		want := 1.
		if i >= 2 && i != 6 {
			want = 0
		}
		qaRoofMu(t, b, 12, want)
	}
	for _, sh := range []string{"flat", "mono", "gable", "vault", "skylight"} {
		for _, swap := range []bool{false, true} {
			for _, width := range []float64{30, 40} {
				l := s
				l.Span, l.Width, l.RoofHeight, l.Angle = 24, 30, 15, 0
				p := SnowRoofPart{Shape: sh, Span: 24, Width: width, RoofHeight: 15, SlopeMode: "angle", SkylightWidth: 6, LanternHeight: .5}
				if swap {
					l.Shape = sh
					p.Shape = "skylight"
				}
				if p.Shape == "vault" {
					p.Rise, p.RoofHeight, p.SlopeMode = 2, 17, "height"
				}
				if l.Shape == "vault" {
					l.Rise, l.RoofHeight, l.SlopeMode = 2, 17, "height"
				}
				l.RightRoof = &p
				got, e := SnowCompute(l)
				if e != nil {
					t.Fatal(sh, swap, width, e)
				}
				aligned := (sh == "skylight" || sh == "gable" || sh == "vault") && width == 30
				if aligned {
					if snowPairWarning(got) != "" {
						t.Fatal("aligned warning")
					}
					continue
				}
				if !strings.Contains(snowPairWarning(got), "неполон") || !strings.Contains(snowPairWarning(got), "l′>48") {
					t.Fatal("missing limitation", sh, swap, width)
				}
				groups := map[string]string{}
				for _, c := range got.Cases {
					if c.LocalRoof == nil || c.RoofGroup == "" {
						t.Fatal("missing local geometry", c.Title)
					}
					if c.LocalRoof.Shape == "skylight" {
						if c.LanternGroup == "" {
							t.Fatal("missing group")
						}
						groups[c.LanternGroup] += c.LanternZone
					}
				}
				want := 9
				if sh == "skylight" {
					want = 18
				}
				if len(groups) != want {
					t.Fatal(sh, swap, width, "groups", len(groups), want)
				}
				for g, z := range groups {
					if z != "ABC" {
						t.Fatal(g, z)
					}
				}
			}
		}
	}
	for _, sh := range []string{"gable", "vault"} {
		x := sampleSnow(sh)
		x.Span, x.Width, x.RoofHeight, x.Angle, x.Rise, x.Ground = 10, 20, 10, 30, 2, 2
		x.SlopeMode = "angle"
		if sh == "vault" {
			x.Angle = 0
			x.SlopeMode = "height"
		}
		x.RightRoof = &SnowRoofPart{Shape: sh, Span: 10, Width: 20, RoofHeight: 10, Angle: x.Angle, Rise: x.Rise, SlopeMode: x.SlopeMode}
		if sh == "gable" {
			x.RidgeEquipment = true
			x.RightRoof.RidgeEquipment = true
		}
		out, e := SnowCompute(x)
		if e != nil {
			t.Fatal(e)
		}
		ref := "Б.5"
		if sh == "vault" {
			ref = "Б.6"
		}
		r := apiSnowResult(out).(map[string]any)
		w := strings.Join(r["warnings"].([]string), " ")
		f := strings.Join(r["formula_lines"].([]string), " ")
		if snowPairWarning(out) != "" || !strings.Contains(f, ref) || !snowStandardPairApplied(out) {
			t.Fatal("standard pair not applied", w, f)
		}
		if sh == "gable" && (!strings.Contains(w, "ендовы") || !strings.Contains(f, "ендовы")) {
			t.Fatal("missing ridge notice")
		}
	}
}

func TestSnowAuditGroup4PlotLabels(t *testing.T) {
	s := defaultSnowCalc()
	s.Ground, s.CE, s.CT, s.Gamma, s.JanuarySet, s.JanuaryTemp = 2, 1, 1, 1.4, true, -10
	c := snowCase("short", "Б.3", "", snowMuInterval(0, 8.5, 1), snowMuInterval(8.5, 9, .75), snowMuInterval(9, 15, 0), snowMuInterval(15, 15.5, .75), snowMuInterval(15.5, 24, 1))
	pts := snowPlotOrdinatePoints(s, c)
	for _, x := range []float64{8.75, 15.25} {
		found := false
		for _, p := range pts {
			if p.X == x && p.Mu == .75 {
				found = true
			}
		}
		if !found {
			t.Fatal("missing short strip", x, pts)
		}
	}
	details := snowPlotIntervalDetails(s, c, func(x float64) string { return decimalInput(x, 3) })
	if !strings.Contains(details, "длина 0,5 м") || !strings.Contains(details, "Sн=1,5; Sр=2,1") {
		t.Fatal(details)
	}
	for _, width := range []int{687, 800} {
		for _, factor := range []float64{1, 101.9716212978} {
			var labels []snowPlotLabel
			for _, p := range pts {
				labels = append(labels, snowPlotLabel{35 + int(p.X/24*float64(width-60)), 306 - int(p.Mu*110), decimalInput(s.Q(p.Mu)*factor, 3) + " (" + decimalInput(s.QDesign(p.Mu)*factor, 3) + "/" + decimalInput(s.QReduced(p.Mu)*factor, 3) + ")"})
			}
			got := snowPlacePlotLabels(labels, 5, 150, width-5, 283, func(x string) (int, int) { return 7 * len([]rune(x)), 16 })
			if len(got) != len(labels) {
				t.Fatal("missing labels", width, factor, len(got), len(labels))
			}
			for i, p := range got {
				if p.X < 5 || p.X+p.W > width-5 || p.Y < 150 || p.Y+p.H > 283 {
					t.Fatal("clipped", p)
				}
				for _, q := range got[:i] {
					if p.X < q.X+q.W && p.X+p.W > q.X && p.Y < q.Y+q.H && p.Y+p.H > q.Y {
						t.Fatal("overlap", p, q)
					}
				}
			}
		}
	}
	linear := snowCase("linear", "Б.8", "", snowLinearInterval(0, 3, 3, 1), snowMuInterval(3, 10, 1))
	pts = snowPlotOrdinatePoints(s, linear)
	for _, p := range pts {
		if p.X == 3 && p.Mu == 3 {
			t.Fatal("left ordinate used at right end")
		}
	}
	found := false
	for _, p := range pts {
		if p.X == 3 && p.Mu == 1 {
			found = true
		}
	}
	if !found {
		t.Fatal("missing true end ordinate", pts)
	}
}

func TestSnowAudit014StandardPairs(t *testing.T) {
	for _, shape := range []string{"gable", "vault"} {
		for _, l := range []float64{10, 60, 101} {
			for _, b := range []float64{20, 120} {
				for _, v := range []float64{.025, .05, .1, .100001, .2, .4, 7, 10, 14.999, 15, 20, 20.001, 30, 40, 60} {
					if shape == "vault" && v > .5 {
						continue
					}
					for _, warm := range []bool{false, true} {
						s := sampleSnow(shape)
						s.Span, s.Width, s.Ground, s.RoofHeight = l, b, 2, 20
						s.Terrain, s.Exposed = "А", true
						s.WinterWindSet, s.WinterWind = true, 5
						s.JanuarySet, s.JanuaryTemp = true, -10
						s.WarmRoof = warm
						s.SlopeMode = "angle"
						s.Angle = v
						s.Rise = 0
						if shape == "vault" {
							s.SlopeMode = "height"
							s.Rise = l * v
							s.Angle = 0
						}
						m := s
						m.Shape = "multi_" + shape
						m.Count = 2
						s.RightRoof = &SnowRoofPart{Shape: shape, Span: l, Width: b, RoofHeight: 20, Angle: s.Angle, Rise: s.Rise, SlopeMode: s.SlopeMode, WarmRoof: warm}
						a, e := SnowCompute(s)
						if e != nil {
							t.Fatal(e)
						}
						z, e := SnowCompute(m)
						if e != nil {
							t.Fatal(e)
						}
						if !snowStandardPairApplied(a) || snowPairWarning(a) != "" || a.CE != z.CE || a.CT != z.CT || len(a.Cases) != len(z.Cases) {
							t.Fatal("pair mismatch", shape, l, b, v, warm, a.CE, z.CE, a.CT, z.CT, len(a.Cases), len(z.Cases))
						}
						for i, c := range a.Cases {
							q := z.Cases[i]
							titleA, titleZ := strings.TrimSuffix(c.Title, snow694Suffix(c.Boundary)), strings.TrimSuffix(q.Title, snow694Suffix(q.Boundary))
							if (len(c.Boundary) == 0) != (len(q.Boundary) == 0) || titleA != titleZ || c.Source != q.Source || !snowNormSameProfile(c.Intervals, q.Intervals) || !word68Close(snowCaseCalc(a, c).CE, snowCaseCalc(z, q).CE) || !word68Close(snowCaseCalc(a, c).CT, snowCaseCalc(z, q).CT) {
								t.Fatal("profile mismatch", shape, l, b, v, i, c.Title, q.Title)
							}
						}
						if snowLargeRoofWarning(a) != snowLargeRoofWarning(z) {
							t.Fatal("large roof warning differs")
						}
					}
				}
			}
		}
	}
}
