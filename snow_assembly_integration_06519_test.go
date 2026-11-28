package main

import (
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func assemblyCheckPlan06519(n int) SnowCalc {
	s := defaultSnowCalc()
	s.Ground = 2
	s.RoofAssembly = &SnowRoofAssembly{}
	for i := 0; i < n; i++ {
		s.RoofAssembly.appendSpan(SnowAssemblySpan{Roof: SnowRoofPart{
			Shape: "skylight", Span: 18, Width: 40, RoofHeight: 8, SkylightWidth: 4,
			LanternHeight: 1.5, LanternRise: .4, WarmRoof: true,
			Angle: 10, SlopeMode: "angle",
		}}, SnowRoofJoin{})
	}
	return s
}

func Test06519IntegratedB7(t *testing.T) {
	for _, n := range []int{2, 3, 4, 5} {
		s := assemblyCheckPlan06519(n)
		// Preserve the separate alternatives of N-01.2.
		s.RoofAssembly.Spans[0].Roof.LanternHeight = .5
		c, err := SnowCompute(s)
		if err != nil {
			t.Fatal(err)
		}
		views := snowPresentations(c)
		want := 3 * ((1 << (n + 1)) - 1)
		if len(views) != want || c.Span != float64(18*n) || c.CE != 1 || c.CT != .8 {
			t.Fatalf("n=%d views=%d want=%d span=%g ce=%g ct=%g", n, len(views), want, c.Span, c.CE, c.CT)
		}
		if len(views[0].Cases) != 3 || !reflect.DeepEqual(views[0].Zones, []string{"A", "B", "C"}) {
			t.Fatalf("invalid zones: %+v", views[0].Zones)
		}
		full := views[0].Cases[2]
		from := 7.
		if got := snowMuAt(full, from+2); got != .8 {
			t.Fatalf("zone C, lantern mu=%g", got)
		}
		if got := snowMuAt(full, from/2); math.Abs(got-(1+.1*4/7)) > 1e-9 {
			t.Fatalf("zone C, side mu=%g", got)
		}
		mask := views[1].Cases[2]
		if snowMuAt(mask, from/2) != snowMuAt(full, from/2) || snowMuAt(mask, from+2) != 0 || snowMuAt(mask, 18+from/2) != 0 {
			t.Fatal("mask changed ordinates or left a roof loaded outside the mask")
		}
		s.RoofAssembly.Spans[n-1].Roof.WarmRoof = false
		c, err = SnowCompute(s)
		if err != nil || c.CT != 1 {
			t.Fatalf("mixed thermal conditions: ct=%g, err=%v", c.CT, err)
		}
	}
}
func Test06519B7InvalidGeometry(t *testing.T) {
	s := assemblyCheckPlan06519(3)
	s.RoofAssembly.Joins[1].Gap = .25
	if got, err := SnowCompute(s); err == nil || !strings.Contains(err.Error(), "2–3") || len(got.Cases) > 0 {
		t.Fatalf("gap accepted: %v", err)
	}
	s = assemblyCheckPlan06519(3)
	s.RoofAssembly.Spans[1].Roof.Width++
	if _, err := SnowCompute(s); err == nil || !strings.Contains(err.Error(), "торцы") {
		t.Fatalf("different ends accepted: %v", err)
	}
	s = assemblyCheckPlan06519(2)
	p := &s.RoofAssembly.Spans[0].Roof
	p.Shape, p.Span, p.Angle = "gable", 41, 0
	s.RoofAssembly.Spans[1].Roof.Angle = 0
	if _, err := SnowCompute(s); err != nil {
		t.Fatalf("l′=48: %v", err)
	}
	p.Span += .01
	got, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	local := got.Cases[len(got.Cases)-1]
	if !local.StepDrift || !strings.Contains(local.Source, "Б.7(б)") || local.Intervals[0].X1 != 0 {
		t.Fatalf("local drift not located on lower side: %+v", local)
	}
	last := local.Intervals[len(local.Intervals)-1]
	if math.Abs(last.X2-48.01) > 1e-9 || math.Abs(last.endMu()-1.5) > 1e-9 ||
		math.Abs(last.X2-last.X1-7.5) > 1e-9 {
		t.Fatalf("unexpected local drift: %+v", last)
	}
	if snowMuAt(local, 49) != 0 {
		t.Fatal("local diagram extended onto the lantern")
	}
	// A genuine width outside the calculation assumptions must not
	// silently fall back to B.8(b).
	p.Width = 20
	s.RoofAssembly.Spans[1].Roof.Width = 20
	if out, err := SnowCompute(s); err == nil || !strings.Contains(err.Error(), "Б.7(б)") || len(out.Cases) > 0 {
		t.Fatalf("narrow lower roof accepted: %v", err)
	}
	// A taller region a step outside fig. B.10 requires its own checks.
	p.Width = 40
	s.RoofAssembly.Spans[1].Roof.Width = 40
	s.RoofAssembly.Spans[0], s.RoofAssembly.Spans[1] = s.RoofAssembly.Spans[1], s.RoofAssembly.Spans[0]
	got, err = SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	local = got.Cases[len(got.Cases)-1]
	if math.Abs(local.Intervals[0].X1-11) > 1e-9 || local.Intervals[0].Mu != 1.5 {
		t.Fatalf("mirrored wall misplaced: %+v", local)
	}

}
func Test06519DraftProjectRoundTrip(t *testing.T) {
	p := initialProject()
	p.SnowDraft = &SnowAssemblyDraft{Pair: 1, Ground: "2,", Terrain: 1, Spans: []snowAssemblyRawSpan{
		{Shape: 2, Span: "18", Slope: "7,5"}, {Shape: 4, Span: "24", A: "3,", F: ".", Transport: [6]string{4: "−"}},
		{Shape: 3, Span: "31,", Slope: "", TransportProfile: "8:10; "},
	}, Joins: []snowAssemblyRawJoin{{Gap: "0,25"}, {Gap: "", Canopy: true}}}
	path := filepath.Join(t.TempDir(), "unfinished.ebala")
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := LoadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p.SnowDraft, got.SnowDraft) || got.SnowCalc != nil {
		t.Fatalf("unfinished draft changed: %+v", got.SnowDraft)
	}
}
func Test06519SectionsAndWord(t *testing.T) {
	s := assemblyCheckPlan06519(3)
	a := s.RoofAssembly.clone()
	a.Joins[1].Gap = .75
	a.Spans[2].Roof.RoofHeight += 3
	sections, err := snowAssemblySections(a)
	if err != nil || math.Abs(sections[2].start-36.75) > 1e-9 {
		t.Fatalf("section coordinates: %v %v", sections, err)
	}
	second := sections[1].profile
	if math.Abs(sections[2].profile[0].z-second[len(second)-1].z-3) > 1e-9 {
		t.Fatal("lost actual height difference")
	}
	c, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	// Exercise both report paths with the full and one partial 3-zone scheme.
	c.Cases = append(c.Cases[:3:3], c.Cases[3:6]...)
	for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
		path := filepath.Join(t.TempDir(), "assembly.docx")
		if err := ExportSnowWordMode(c, path, mode); err != nil {
			t.Fatal(err)
		}
		body, _ := readSnowWord0655(t, path)
		for _, needle := range []string{"Кровля 3", "Зона C", "Б.7", "Числовые значения"} {
			if !strings.Contains(body, needle) {
				t.Errorf("mode %v missing %q", mode, needle)
			}
		}
		if mode == wordReportFull && !strings.Contains(body, "μ₃ = min") {
			t.Error("full formula trace missing")
		}
	}
}
