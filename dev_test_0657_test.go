//go:build ebala_dev

package main

import (
	"math"
	"math/rand"
	"testing"
)

func Test0657DevSnow(t *testing.T) {
	r := rand.New(rand.NewSource(20261127))
	for _, shape := range []string{"flat", "mono", "gable", "vault", "skylight", "cone", "dome", "multi_gable", "multi_vault", "shed", "parapet", "double_step", "hanging", "superstructure", "snow_slide"} {
		for i := 1; i <= 24; i++ {
			s, _ := devSnowExample(shape, "none", i, r)
			out, e := SnowCompute(s)
			if e != nil {
				t.Fatalf("%s %d: %v", shape, i, e)
			}
			if len(out.Cases) == 0 {
				t.Fatalf("%s %d no cases", shape, i)
			}
			if shape == "vault" && i == 1 && len(snowPresentations(out)) < 2 {
				t.Fatal("vault example must exercise uneven snow")
			}
			if shape == "parapet" && i == 1 {
				p := snowParapetB8(out)
				if len(out.Cases) != 2 || math.Abs(p.raw-10.6) > 1e-10 || p.width != 10 || p.peak != 4 || math.Abs(p.background-28./43) > 1e-10 {
					t.Fatal("B13 reference")
				}
				area := func(c SnowCase) float64 {
					sum := 0.
					for _, v := range c.Intervals {
						sum += (v.X2 - v.X1) * (out.Q(v.Mu) + out.Q(v.endMu())) / 2
					}
					return sum
				}
				if math.Abs(area(out.Cases[0])-52) > 1e-9 || math.Abs(area(out.Cases[1])-48) > 1e-9 {
					t.Fatal("B13 reference areas")
				}
			}
		}
	}
	for _, left := range []string{"flat", "mono", "gable", "vault", "skylight"} {
		for _, right := range []string{"flat", "mono", "gable", "vault", "skylight"} {
			for i := 1; i <= 8; i++ {
				s, _ := devSnowExample(left, right, i, r)
				if _, e := SnowCompute(s); e != nil {
					t.Fatalf("%s/%s %d: %v", left, right, i, e)
				}
			}
		}
	}
}
func Test0657DevWindIce(t *testing.T) {
	windTestData(t)
	r := rand.New(rand.NewSource(27))
	for _, g := range []string{"building", "free_wall"} {
		for i := 1; i <= 20; i++ {
			s, _ := devWindExample(g, i, r)
			if _, e := CalculateWindVariants(s); e != nil {
				t.Fatalf("wind %s %d: %v", g, i, e)
			}
		}
	}
	for _, g := range []string{"round", "round_wire", "surface_small", "surface_study"} {
		for i := 1; i <= 20; i++ {
			s, _ := devIceExample(g, i, r)
			if _, e := IceCompute(s); e != nil {
				t.Fatalf("ice %s %d: %v", g, i, e)
			}
		}
	}
}
func Test0657BlankDraft(t *testing.T) {
	s := snowBlankDraft()
	if s.Region != "" || s.Ground != 0 || s.Span != 0 || s.Width != 0 || s.Gamma != 1.4 {
		t.Fatal(s)
	}
	i := iceBlankDraft()
	if i.Region != "" || i.DiameterMM != 0 || i.HeightEnd != 0 {
		t.Fatal(i)
	}
	w := windBlankDraft("")
	if w.Region != "" || w.Height != 0 || w.Depth != 0 || w.Rho != 0 {
		t.Fatal(w)
	}
}

func Test0657DevOther(t *testing.T) {
	r := rand.New(rand.NewSource(65))
	for i := 1; i <= 12; i++ {
		w := devWeightExample(i, r)
		if e := w.Validate(); e != nil {
			t.Fatal(i, e)
		}
		spans, _, e := parseCraneSpanMetersAuto(devPlacementExample(i, r))
		if e != nil {
			t.Fatal(e)
		}
		trains, e := craneTrainsFromSelections(devCraneExample(i, r))
		if e != nil {
			t.Fatal(e)
		}
		if _, e = CalculateCranePlacements(spans, trains); e != nil {
			t.Fatal(i, e)
		}
	}
	for _, class := range []int{1, 2} {
		id := "T-00012-1"
		if class == 2 {
			id = "T-00015-9"
		}
		row := SP20Row{ID: id, Source: "8.3", Norm: 2, Design: 2.4, Type: "Равномерная", Unit: "кПа"}
		for i := 1; i <= 20; i++ {
			mode, a, n := devTempAreaExample(i, class, r)
			if _, e := tempSP20Section(row, mode, a, n); e != nil {
				t.Fatal(i, e)
			}
		}
	}
}
