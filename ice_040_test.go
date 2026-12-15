package main

import (
	"math"
	"testing"
)

func Test040MountainSnowFeedsProject(t *testing.T) {
	s := Site{Region: "Краснодарский край", SnowZone: "VII", MountainID: "krasnodar_adler", ElevationM: 1200, ElevationKnown: true}
	base, high, m, on, err := s.ElevationDetails()
	if err != nil || !on || m.ID != "krasnodar_adler" {
		t.Fatalf("mountain E1: %v on=%v %#v", err, on, m)
	}
	if math.Abs(high-base*(1+.001*m.Kh*(1200-m.H0))) > 1e-10 {
		t.Fatalf("mountain E1 %.8f %.8f", base, high)
	}
	p := Project{Site: s}
	zone, ground, override := p.SnowInputs()
	if zone != "VII" || override || math.Abs(ground-high) > 1e-10 {
		t.Fatalf("SnowInputs: %s %g %v, expected %.3f", zone, ground, override, high)
	}
	s.MountainID = ""
	p.SetSite(s)
	_, noMountain, _ := p.SnowInputs()
	if noMountain == high {
		t.Fatal("mountain correction remained after deselection")
	}
}

func Test040ExcelNativeChartAndFormulaReferences(t *testing.T) {
	for _, shape := range []string{"round_wire", "surface_small"} {
		s := defaultIceLoad()
		s.Region = "III"
		s.BaseMM = 10
		s.Shape = shape
		s.DiameterMM = 70
		s.HeightStart = 5
		s.HeightEnd = 300
		s.HeightStep = 25
		s.Wind = IceWindInput{Enabled: true, Zone: "III", Terrain: "A", Drag: 1.2}
		if shape == "surface_small" {
			s.DiameterMM = 0
		}
		out, err := IceCompute(s)
		if err != nil {
			t.Fatal(err)
		}

		if shape == "round_wire" {
			for _, p := range out.Points {
				if p.Mu1 != .6 {
					t.Fatalf("d=70 should be 0.6, got %g", p.Mu1)
				}
			}
		}
	}
}

func Test040WindOptionalAndManualDrag(t *testing.T) {
	s := defaultIceLoad()
	s.Region = "III"
	s.BaseMM = 10
	s.Shape = "round_wire"
	s.DiameterMM = 20
	s.HeightStart = 10
	s.HeightEnd = 10
	noWind, e := IceCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if noWind.Points[0].WindNorm != 0 {
		t.Fatal("wind added without requested zone")
	}
	s.Wind = IceWindInput{Enabled: true, Zone: "III", Terrain: "A", Drag: 1.2}
	withWind, e := IceCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	s.Wind.Drag = 1.5
	manual, e := IceCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if math.Abs(manual.Points[0].WindNorm/withWind.Points[0].WindNorm-1.25) > 1e-10 {
		t.Fatal("Manual Cx did not propagate")
	}
	if math.Abs(manual.Points[0].Norm-noWind.Points[0].Norm) > 1e-10 {
		t.Fatal("Changing Cx changed ice weight")
	}
}
