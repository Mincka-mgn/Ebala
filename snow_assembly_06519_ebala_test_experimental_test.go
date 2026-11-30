//go:build ebala_test_experimental

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

func Test06519AssemblyModel(t *testing.T) {
	left := SnowCalc{Shape: "gable", Span: 18, Width: 42, Angle: 20, RoofHeight: 12, RightRoof: &SnowRoofPart{Shape: "skylight", Span: 24, Width: 42, SkylightWidth: 6, LanternHeight: 2, RoofHeight: 15, WarmRoof: true}, StepGap: .3, LowerCanopy: true}
	a, e := snowAssemblyFromLegacy(left)
	if e != nil || len(a.Spans) != 2 || a.Joins[0].Gap != .3 {
		t.Fatalf("legacy: %+v %v", a, e)
	}
	x, e := snowAssemblyLegacy(left, a)
	if e != nil || x.RightRoof == nil || x.RightRoof.Span != 24 || !x.RightRoof.WarmRoof || x.Span != 18 || x.StepGap != .3 || !x.LowerCanopy {
		t.Fatalf("round trip: %+v %v", x, e)
	}
	a.appendSpan(SnowAssemblySpan{Roof: SnowRoofPart{Shape: "vault", Span: 30, Width: 42, Rise: 5}}, SnowRoofJoin{Gap: .8})
	a.appendSpan(SnowAssemblySpan{Roof: SnowRoofPart{Shape: "flat", Span: 12, Width: 20}}, SnowRoofJoin{})
	if a.pairStart(9) != 2 || a.pairStart(-1) != 0 || a.Spans[1].Roof.SkylightWidth != 6 {
		t.Fatal("pair indexing or input loss")
	}
	if _, e = snowAssemblyLegacy(left, a); e == nil {
		t.Fatal("silent truncation")
	}
	left.RoofAssembly = &a
	b, e := json.Marshal(left)
	if e != nil {
		t.Fatal(e)
	}
	var saved SnowCalc
	if e = json.Unmarshal(b, &saved); e != nil {
		t.Fatal(e)
	}
	if saved.RoofAssembly == nil || len(saved.RoofAssembly.Spans) != 4 || saved.RoofAssembly.Spans[2].Roof.Rise != 5 || saved.RoofAssembly.Joins[1].Gap != .8 {
		t.Fatal("JSON loss")
	}
	if _, e = SnowCompute(saved); e == nil {
		t.Fatal("incomplete assembly must not produce legacy calculation")
	}
	for a.removeLast() {
	}
	if len(a.Spans) != 1 || len(a.Joins) != 0 || a.Spans[0].Roof.Span != 18 {
		t.Fatal("remove last/minimum")
	}
}

func Test06519B7FullCases(t *testing.T) {
	s := SnowCalc{Ground: 2}
	a := SnowRoofAssembly{Spans: []SnowAssemblySpan{
		{Roof: SnowRoofPart{Shape: "gable", Span: 20, Width: 40, Angle: 20}},
		{Roof: SnowRoofPart{Shape: "skylight", Span: 24, Width: 40, Angle: 20, SkylightWidth: 4, LanternHeight: 2}},
	}, Joins: []SnowRoofJoin{{}}}
	cs, e := snowB7FullCases(s, a)
	if e != nil || len(cs) != 6 {
		t.Fatalf("B7 base: %d %v", len(cs), e)
	}
	for _, c := range cs {
		if len(c.Intervals) == 0 || c.Intervals[0].X1 != 0 || c.Intervals[len(c.Intervals)-1].X2 != 44 {
			t.Fatal("wrong axis")
		}
		for i := 1; i < len(c.Intervals); i++ {
			if c.Intervals[i-1].X2 != c.Intervals[i].X1 {
				t.Fatal("gap")
			}
		}
	}
	if cs[3].Intervals[0].Mu != .6 || cs[3].Intervals[1].Mu != 1.4 {
		t.Fatal("B5 outer/inner")
	}
	a.Spans[1].Roof.LanternHeight = .5
	cs, e = snowB7FullCases(s, a)
	if e != nil || len(cs) != 9 {
		t.Fatalf("alternative: %d %v", len(cs), e)
	}
	a.Spans[0].Roof = SnowRoofPart{Shape: "vault", Span: 20, Width: 40, Rise: 3}
	a.Spans[1].LanternBase = "vault"
	a.Spans[1].Roof.Rise = 4
	cs, e = snowB7FullCases(s, a)
	if e != nil || len(cs) != 9 || cs[3].Intervals[0].Mu != 2 || cs[3].Intervals[0].muAt(10) != 0 {
		t.Fatalf("B6 triangle: %v", e)
	}
	a.Joins[0].Gap = .1
	if _, e = snowB7FullCases(s, a); e == nil {
		t.Fatal("unsupported gap")
	}
	a.Joins[0].Gap = 0
	a.appendSpan(SnowAssemblySpan{Roof: SnowRoofPart{Shape: "skylight", Span: 18, Width: 40, SkylightWidth: 4, LanternHeight: 2, Rise: 2}, LanternBase: "vault"}, SnowRoofJoin{})
	if _, e = snowB7FullCases(s, a); e == nil {
		t.Fatal("unsupported mixed 3+")
	}
	a.Spans[0] = a.Spans[1]
	a.Spans[0].Roof.Span = 20
	cs, e = snowB7FullCases(s, a)
	if e != nil || len(cs) != 9 || cs[0].Intervals[len(cs[0].Intervals)-1].X2 != 62 {
		t.Fatalf("three aligned lanterns: %v", e)
	}
}

func Test06519AssemblyProjectPersistence(t *testing.T) {
	a := SnowRoofAssembly{
		Spans: []SnowAssemblySpan{
			{Roof: SnowRoofPart{Shape: "gable", Span: 18, Width: 40, RoofHeight: 12, Angle: 20}},
			{Roof: SnowRoofPart{Shape: "skylight", Span: 24, Width: 40, RoofHeight: 14, SkylightWidth: 6, LanternHeight: 2, LanternRise: .8}},
			{Roof: SnowRoofPart{Shape: "vault", Span: 30, Width: 40, RoofHeight: 15, Rise: 4}},
		},
		Joins: []SnowRoofJoin{{Gap: .25}, {Gap: .5, LowerCanopy: true}},
	}
	p := Project{Version: 1, SnowCalc: &SnowCalc{Shape: "gable", RoofAssembly: &a}}
	path := filepath.Join(t.TempDir(), "assembly.json")
	if e := p.Save(path); e != nil {
		t.Fatal(e)
	}
	reopened, e := LoadProject(path)
	if e != nil || reopened.SnowCalc == nil {
		t.Fatalf("reopen: %v", e)
	}
	b, e := snowAssemblyFromLegacy(*reopened.SnowCalc)
	if e != nil || len(b.Spans) != 3 || b.Spans[1].Roof.LanternRise != .8 || b.Spans[2].Roof.Rise != 4 || b.Joins[1].Gap != .5 || !b.Joins[1].LowerCanopy {
		t.Fatalf("reopened assembly: %+v %v", b, e)
	}
	b.Spans[1].Roof.LanternRise = 7
	if reopened.SnowCalc.RoofAssembly.Spans[1].Roof.LanternRise != .8 {
		t.Fatal("draft aliases saved model")
	}
}
