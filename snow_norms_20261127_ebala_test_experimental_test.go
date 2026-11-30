//go:build ebala_test_experimental

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"math"
	"testing"
)

func TestNorms20261127TransportAndGapDeferredExperimental(t *testing.T) {
	p := SnowRoofPart{Shape: "gable", Span: 48, Width: 35}
	g := SnowTransportGeometry{Profiles: []SnowTransportProfile{{Length: 24, Shape: "gable", Angle: 10}, {Length: 24, Shape: "gable", Angle: 35}}}
	sum, _, mixed, e := snowTransportWeighted(p, g, 48)
	if e != nil || !mixed {
		t.Fatal(e, mixed)
	}
	normsNear(t, sum, 16.8)
	sum, _, _, e = snowTransportWeighted(p, g, 30)
	if e != nil {
		t.Fatal(e)
	}
	normsNear(t, sum, 11.4)
	g.HasObstacle = true
	g.ObstacleDistance = 24
	g.ObstacleHeight = 2
	g.EndDistance = 12
	normsNear(t, snowTransportLength(p, g), 20)
	g.EndDistance = 12.01
	normsNear(t, snowTransportLength(p, g), 20)
	g.EndStrip = true
	normsNear(t, snowTransportLength(p, g), 48)
	g.EndStrip = false
	g.EndDistance = 0
	g.ObstacleDistance = 3
	normsNear(t, snowTransportLength(p, g), 0)
	normsNear(t, snowTransportMu(SnowTransportProfile{Shape: "vault", Span: 24, Rise: 3}), .4)
	normsNear(t, snowTransportMu(SnowTransportProfile{Shape: "vault", Span: 24, Rise: 3.01}), .3)
	normsNear(t, snowTransportMu(SnowTransportProfile{Shape: "flat", Angle: 20}), .4)
	normsNear(t, snowTransportMu(SnowTransportProfile{Shape: "flat", Angle: 20.01}), .3)
	normsNear(t, snowTransportMu(SnowTransportProfile{Shape: "flat", TransverseLantern: true}), .3)
	s := defaultSnowCalc()
	s.Shape = "step"
	s.H = 3
	s.Ground = 2
	s.UpperRoof = SnowRoofPart{Shape: "flat", Span: 24, Width: 30, EdgeLevel: 10}
	s.LowerRoof = SnowRoofPart{Shape: "flat", Span: 80, Width: 21, EdgeLevel: 7}
	v, e := snowB8Compute(s)
	if e != nil {
		t.Fatal(e)
	}
	normsNear(t, v.l2, 63)
	normsNear(t, v.m2, .4)
	s.LowerRoof.Transport = &SnowTransportGeometry{Parapet: true}
	v, e = snowB8Compute(s)
	if e != nil {
		t.Fatal(e)
	}
	normsNear(t, v.l2, 80)
	s.LowerRoof.Width = 20
	s.LowerRoof.Transport = &SnowTransportGeometry{Beta: 10, Phi: 12}
	v, e = snowB8Compute(s)
	if e != nil {
		t.Fatal(e)
	}
	normsNear(t, v.m2, .5*math.Sqrt(20./21)*(1-10./35)*(1-12./30))
	s.LowerRoof.Transport.ReverseBeta = true
	v, e = snowB8Compute(s)
	if e != nil {
		t.Fatal(e)
	}
	normsNear(t, v.m2, .5*math.Sqrt(20./21)*(1-12./30))
	v = snowB8Result{applicable: true, b: 6, peak: 3, bg: 1}
	for _, gap := range []float64{0, 1.5, 1.51} {
		ep := snowB8DriftProfile(8, gap, v)
		if gap > 1.5 {
			if len(ep) != 0 {
				t.Fatal("gap > 1.5")
			}
			continue
		}
		normsNear(t, ep[0].Mu, 3-gap/3)
		normsNear(t, ep[0].X2, 6-gap)
		normsNear(t, ep[0].endMu(), 1)
	}
	ep := snowB8DriftProfile(2, 1.5, v)
	normsNear(t, ep[0].endMu(), 3-3.5/3)
	v.b = 1
	if len(snowB8DriftProfile(4, 1.5, v)) != 0 {
		t.Fatal("bag outside roof")
	}
}
