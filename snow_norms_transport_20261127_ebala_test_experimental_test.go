//go:build ebala_test_experimental

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestNorms20261127EndStrips(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "step"
	s.Ground = 2
	s.H = 3
	s.Span = 90
	s.Width = 40
	p := func(l, z float64, g *SnowTransportGeometry) SnowRoofPart {
		return SnowRoofPart{Shape: "flat", Span: l, Width: 40, EdgeLevel: z, RoofHeight: z, Transport: g}
	}
	g1 := &SnowTransportGeometry{HasObstacle: true, ObstacleDistance: 24, ObstacleHeight: 2, EndDistance: 15}
	g2 := &SnowTransportGeometry{HasObstacle: true, ObstacleDistance: 20, ObstacleHeight: 2, EndDistance: 18}
	s.UpperRoof = p(48, 11, g1)
	s.LowerRoof = p(42, 8, g2)
	s.Upper = 48
	s.Lower = 42
	vs, e := snowB8Variants(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(vs) != 3 {
		t.Fatal(len(vs))
	}
	for i, w := range [][2]float64{{48, 42}, {20, 42}, {20, 16}} {
		normsNear(t, vs[i].result.l1, w[0])
		normsNear(t, vs[i].result.l2, w[1])
	}
	s.UpperRoof.Transport.EndDistance = 12
	s.LowerRoof.Transport.EndDistance = 12
	vs, e = snowB8Variants(s)
	if e != nil || len(vs) != 1 {
		t.Fatal(e, len(vs))
	}
	normsNear(t, vs[0].result.l1, 20)
	normsNear(t, vs[0].result.l2, 16)
	ps, e := snowParseTransportProfiles("24:10; 24:35")
	if e != nil {
		t.Fatal(e)
	}
	sum, _, mixed, e := snowTransportWeighted(s.UpperRoof, SnowTransportGeometry{Profiles: ps}, 48)
	if e != nil || !mixed {
		t.Fatal(e, mixed)
	}
	normsNear(t, sum, 16.8)
	ps, e = snowParseTransportProfiles("12:свод 0,125; 18:поперечный фонарь")
	if e != nil {
		t.Fatal(e)
	}
	normsNear(t, snowTransportMu(ps[0]), .4)
	normsNear(t, snowTransportMu(ps[1]), .3)
	if _, e = snowParseTransportProfiles("24:свод 0,6"); e == nil {
		t.Fatal("invalid ratio accepted")
	}
}

func TestNorms20261127PairedTransport(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "flat"
	s.Span = 48
	s.Width = 40
	s.RoofHeight = 14
	s.Ground = 2
	s.LeftTransport = &SnowTransportGeometry{Profiles: []SnowTransportProfile{{Length: 24, Shape: "flat", Angle: 10}, {Length: 24, Shape: "gable", Angle: 35}}}
	s.RightRoof = &SnowRoofPart{Shape: "flat", Span: 30, Width: 40, RoofHeight: 8, Transport: &SnowTransportGeometry{HasObstacle: true, ObstacleDistance: 20, ObstacleHeight: 2, EndDistance: 15}}
	a, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	n := 0
	for _, c := range a.Cases {
		if c.StepDrift {
			n++
			if !strings.Contains(c.Note, "16.8000") {
				t.Fatal(c.Note)
			}
		}
	}
	if n != 2 {
		t.Fatal("expected 2 zones", n)
	}
	b, e := json.Marshal(a)
	if e != nil {
		t.Fatal(e)
	}
	var r SnowCalc
	if e = json.Unmarshal(b, &r); e != nil {
		t.Fatal(e)
	}
	if r.LeftTransport == nil || r.RightRoof.Transport == nil {
		t.Fatal("lost geometry")
	}
	normsNear(t, r.RightRoof.Transport.EndDistance, 15)
	s.StepGap = 1.51
	s.RightRoof.RoofHeight = 14
	a, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range a.Cases {
		if c.StepDrift || !strings.Contains(c.RoofGroup, "независимое") {
			t.Fatal("same-height separated roofs", c.Title)
		}
	}
	_ = math.Pi
}
