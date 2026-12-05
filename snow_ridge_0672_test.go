package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func Test0672RidgePairs(t *testing.T) {
	for _, g := range []struct {
		name        string
		h1, h2, gap float64
		shared      bool
	}{
		{"left_high", 18, 8, 0, false}, {"right_high", 8, 18, 0, false}, {"step_gap", 18, 8, 1, false}, {"separate", 12, 12, 2, false}, {"shared_valley", 12, 12, 0, true},
	} {
		for mask := 0; mask < 4; mask++ {
			s := sampleSnow("gable")
			s.Span, s.Width, s.RoofHeight, s.Angle, s.SlopeMode = 24, 30, g.h1, 20, "angle"
			s.RidgeEquipment = mask&1 != 0
			s.StepGap = g.gap
			s.RightRoof = &SnowRoofPart{Shape: "gable", Span: 24, Width: 30, RoofHeight: g.h2, Angle: 20, Rise: 12 * math.Tan(20*math.Pi/180), SlopeMode: "angle", RidgeEquipment: mask&2 != 0}
			out, e := SnowCompute(s)
			if e != nil {
				t.Fatalf("%s mask %d: %v", g.name, mask, e)
			}
			if snowRidgeSharedJoint(out) != g.shared {
				t.Fatalf("%s wrong joint classification", g.name)
			}
			n := 0
			sides := [2]int{}
			for _, c := range out.Cases {
				if !strings.Contains(c.Source, "рисунок Б.1, вариант 3") {
					continue
				}
				n++
				if c.LocalRoof != nil {
					if !c.LocalRoof.RidgeEquipment || c.LocalRoof.Shape != "gable" {
						t.Fatalf("%s unauthorized local ridge", g.name)
					}
					if len(c.Intervals) != 3 || c.Intervals[0].Mu != .6 || c.Intervals[2].endMu() != .6 || c.Intervals[1].Mu != 1.4 {
						t.Fatalf("wrong ridge profile: %+v", c.Intervals)
					}
				}
				if strings.Contains(c.RoofGroup, "Левое") || c.LocalRoof != nil && g.h1 != g.h2 && c.LocalRoof.RoofHeight == g.h1 {
					sides[0]++
				}
				if strings.Contains(c.RoofGroup, "Правое") || c.LocalRoof != nil && g.h1 != g.h2 && c.LocalRoof.RoofHeight == g.h2 {
					sides[1]++
				}
				if c.StepDrift {
					t.Fatal("ridge added to B.8 drift")
				}
			}
			want := 0
			if !g.shared {
				if mask&1 != 0 {
					want += 2
				}
				if mask&2 != 0 {
					want += 2
				}
			}
			if n != want {
				t.Fatalf("%s mask %d: got %d ridge cases want %d", g.name, mask, n, want)
			}
			if !g.shared && (sides[0] != 2*(mask&1) || sides[1] != 2*((mask>>1)&1)) {
				t.Fatalf("%s mask %d wrong side counts %v", g.name, mask, sides)
			}
			if g.shared && mask != 0 && !strings.Contains(snowRidgeNotice(out), "неполон") {
				t.Fatal("missing joint warning")
			}
			data, e := json.Marshal(out)
			if e != nil {
				t.Fatal(e)
			}
			var round SnowCalc
			if e = json.Unmarshal(data, &round); e != nil || round.RidgeEquipment != s.RidgeEquipment || round.RightRoof.RidgeEquipment != s.RightRoof.RidgeEquipment {
				t.Fatal("ridge flags lost in JSON", e)
			}
		}
	}
}
func Test0672RidgeAngles(t *testing.T) {
	for _, a := range []float64{9.999, 10, 20, 30, 30.001} {
		s := sampleSnow("gable")
		s.Span, s.Width, s.RoofHeight, s.Angle, s.SlopeMode = 24, 30, 18, a, "angle"
		s.RidgeEquipment = true
		s.RightRoof = &SnowRoofPart{Shape: "gable", Span: 24, Width: 30, RoofHeight: 8, Angle: a, Rise: 12 * math.Tan(a*math.Pi/180), SlopeMode: "angle", RidgeEquipment: true}
		out, e := SnowCompute(s)
		if e != nil {
			t.Fatal(a, e)
		}
		n := 0
		for _, c := range out.Cases {
			if len(c.Boundary) > 0 {
				continue
			}
			if strings.Contains(c.Source, "рисунок Б.1, вариант 3") {
				n++
			}
		}
		want := 0
		if a >= 10 && a <= 30 {
			want = 4
		}
		if n != want {
			t.Fatalf("angle %v: got %d want %d", a, n, want)
		}
	}
}
