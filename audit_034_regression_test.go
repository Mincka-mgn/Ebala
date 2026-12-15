package main

import (
	"math"
	"strings"
	"testing"
)

func auditedSnow() SnowCalc {
	s := defaultSnowCalc()
	s.Shape = "gable"
	s.Ground = 2
	s.Span = 18
	s.Width = 24
	s.Angle = 5
	s.Rise = 18 / 2 * math.Tan(5*math.Pi/180)
	s.RoofHeight = 10
	s.Terrain = "А"
	s.JanuarySet = true
	s.JanuaryTemp = -10
	s.WinterWindSet = true
	s.WinterWind = 5
	s.Exposed = true
	return s
}

func TestAudit034A01ExcelAndGoPaired(t *testing.T) {
	s := auditedSnow()
	s.WarmRoof = true
	s.RightRoof = &SnowRoofPart{Shape: "gable", Span: 18, Width: 24, Angle: 5, Rise: s.Rise, RoofHeight: 10, WarmRoof: false}
	out, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	// SN-014: exact equal spans now use B.5, including 10.7 for the
	// actual overall 36 x 24 m roof. Mixed thermal construction still
	// receives no thermal reduction. Independent values: kv=1.3, k=1,
	// lc=2*24-24*24/36=32 m, ce=(1.3-0.4)*(0.8+0.002*32).
	want := (1.3 - .4) * (.8 + .002*32)
	if math.Abs(out.CE-want) > 1e-10 || out.CT != 1 || math.Abs(out.Q(1)-2*want) > 1e-10 {
		t.Fatalf("A01 standard pair mismatch ce=%v ct=%v q=%v", out.CE, out.CT, out.Q(1))
	}
	// Retain the former conservative coefficient for an unlike pair.
	s.RightRoof.Span = 20
	s.RightRoof.RoofHeight = 10 + math.Tan(5*math.Pi/180)
	out, err = SnowCompute(s)
	if err != nil || out.CE != 1 || out.CT != 1 || math.Abs(out.Q(1)-2) > 1e-10 {
		t.Fatalf("A01 unlike pair mismatch ce=%v ct=%v q=%v err=%v", out.CE, out.CT, out.Q(1), err)
	}
}

func TestAudit034A02SpatialConeNoReduction(t *testing.T) {
	s := auditedSnow()
	s.Shape = "cone"
	s.Span = 30
	s.Width = 30
	s.Angle = 25
	s.Rise = 15 * math.Tan(25*math.Pi/180)
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(out.Cases) < 2 || len(out.Cases[1].Polar) == 0 {
		t.Fatal("missing spatial cone cases")
	}
	for i, c := range out.Cases {
		want := 1.
		if i == 0 {
			want = .85
		}
		if c.CaseCE == nil || math.Abs(*c.CaseCE-want) > 1e-12 {
			t.Fatalf("case %d: want ce=%g", i, want)
		}
		z := snowCaseCalc(out, c)
		// Independent SP 10.8 and 10.11 values at mu=1; Sg=2, gamma=1.4.
		if math.Abs(z.Q(1)-2*want) > 1e-12 || math.Abs(z.QDesign(1)-2.8*want) > 1e-12 || math.Abs(z.QReduced(1)-1) > 1e-12 {
			t.Fatal("incorrect case loads", i)
		}
	}
}

func TestAudit034A03LargeRoofAutomaticNonuniform(t *testing.T) {
	s := auditedSnow()
	s.Span = 120
	s.Width = 150
	s.Angle = 5
	s.Rise = 60 * math.Tan(5*math.Pi/180)
	s.RoofSensitive = false
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(out.Cases) < 2 {
		t.Fatalf("A03: >100m in both axes must have nonuniform variants: %d", len(out.Cases))
	}
}

func TestAudit034A04PartialOnePitch(t *testing.T) {
	s := auditedSnow()
	s.Angle = 35
	s.Rise = 9 * math.Tan(35*math.Pi/180)
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	a, b := false, false
	for _, c := range out.Cases {
		if strings.Contains(c.Title, "Частичное загружение левого") {
			a = true
		}
		if strings.Contains(c.Title, "Частичное загружение правого") {
			b = true
		}
	}
	if !a || !b {
		t.Fatalf("A04 partial cases absent")
	}
}

func TestAudit034A05ProtectedRoofNoWindReduction(t *testing.T) {
	s := auditedSnow()
	s.Exposed = false
	s.Angle = 5
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if out.CE != 1 {
		t.Fatalf("A05 ce=%v, expected 1", out.CE)
	}
}

func TestAudit034A07Screed(t *testing.T) {
	p := initialProject()
	if len(p.Layers) == 0 || p.Layers[0].GammaF != 1.3 {
		t.Fatalf("A07 screed gamma: %+v", p.Layers)
	}
}

func TestAudit034A09ReductionByIDOnly(t *testing.T) {
	cases := map[string]int{"T-00012-1": 1, "T-00013-6": 1, "T-00015-9": 2, "T-00030-10": 2, "T-00030-20": 2, "T-00030-26": 2}
	for id, want := range cases {
		got := tempReductionClass(SP20Row{ID: id, Title: "коридоры вокзалов, залы театров, этажи", Source: "СП 20.13330.2016, таблица 8.3"})
		if got != want {
			t.Fatalf("A09 id %s got %d want %d", id, got, want)
		}
	}
}

func TestAudit034NegativeMonoRoof(t *testing.T) {
	s := auditedSnow()
	s.Shape = "mono"
	s.Angle = -10
	s.Rise = 0
	s.SlopeMode = "angle"
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if out.Angle >= 0 || out.Rise >= 0 || len(out.Cases) == 0 {
		t.Fatal("negative mono direction lost", out.Angle, out.Rise)
	}
}

func TestAudit034LanternAtStepNoSilentOmission(t *testing.T) {
	s := auditedSnow()
	s.Shape = "skylight"
	s.Span = 18
	s.Width = 24
	s.Ground = 2
	s.RoofHeight = 10
	s.Angle = 5
	s.SlopeMode = "angle"
	s.SkylightWidth = 6
	s.H = 2
	s.Rise = 18.0 / 2 * math.Tan(5*math.Pi/180)
	s.RightRoof = &SnowRoofPart{Shape: "skylight", Span: 18, Width: 24, SkylightWidth: 6, LanternHeight: 2, Angle: 5, SlopeMode: "angle", Rise: s.Rise, RoofHeight: 7}
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	count := 0
	for _, c := range out.Cases {
		if !c.StepDrift {
			continue
		}
		count++
		if c.LocalRoof == nil || c.RoofGroup != "Нижнее покрытие" {
			t.Fatal("missing local lower roof", c.Title)
		}
		if !strings.Contains(c.Note, "l′₁=2.000") || !strings.Contains(c.Note, "l′₂=2.000") {
			t.Fatal("lantern must shorten transport on each roof to 6−2×2=2 m", c.Note)
		}
		want := 1 + (.4*2+.4*2)/3
		if math.Abs(c.Intervals[0].Mu-want) > 1e-9 {
			t.Fatal("B.8 peak", c.Intervals[0].Mu, want)
		}
	}
	if count != 1 {
		t.Fatal("expected one local B.8 variant for aligned lanterns", count)
	}
}

// The angle input must be sufficient on both roofs, as in the ordinary left roof.
func TestSnowRightRoofAngleOnly(t *testing.T) {
	s := auditedSnow()
	s.Shape, s.Span, s.Width, s.Ground, s.RoofHeight = "skylight", 18, 24, 2, 10
	s.Angle, s.SlopeMode, s.SkylightWidth, s.H = 5, "angle", 6, 2
	s.RightRoof = &SnowRoofPart{Shape: "skylight", Span: 18, Width: 24, SkylightWidth: 6, LanternHeight: 2, Angle: 5, SlopeMode: "angle", RoofHeight: 7}
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	found := 0
	for _, c := range out.Cases {
		if !c.StepDrift {
			continue
		}
		found++
		// h=10-7=3 for identical roof profiles; l1=l2=6-2*2=2.
		want := 1 + (.4*2+.4*2)/3
		if math.Abs(c.Intervals[0].Mu-want) > 1e-9 {
			t.Errorf("right angle-only input: B.8 peak %.12g, want %.12g; %s", c.Intervals[0].Mu, want, c.Note)
		}
	}
	if found != 1 {
		t.Fatalf("expected one B.8 case, got %d", found)
	}
}

func TestAudit034A06AsymmetricCraneDirection(t *testing.T) {
	r, err := CalculateCranePlacements([]float64{6000, 12000}, []CraneTrain{{Name: "Несимметричный", WheelXMM: []float64{0, 2000}, ForcesKN: []float64{20, 80}}})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range r.Cases {
		if c.Name == "Q справа от опоры 1 (+)" {
			found = true
			if c.Value < 90 {
				t.Fatalf("A06 lost reversed wheel orientation: Q=%.6f, want at least 90 kN", c.Value)
			}
		}
	}
	if !found {
		t.Fatal("A06 missing shear case")
	}
}
