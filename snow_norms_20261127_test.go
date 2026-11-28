package main

import (
	"math"
	"strings"
	"testing"
)

func normsNear(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("got %.12g want %.12g", got, want)
	}
}
func TestNorms20261127LanternFactors(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "skylight"
	s.Span = 12
	s.SkylightWidth = 8
	s.H = .5
	s.LanternRise = 0
	s.Ground = 2
	p := snowLanternFactors(s)
	normsNear(t, p.mu1, .8)
	normsNear(t, p.mu2, 1.4)
	normsNear(t, p.mu3, .75)
	s.Span = 34
	s.SkylightWidth = 32
	p = snowLanternFactors(s)
	normsNear(t, p.mu2, 4.2)
	s.Span = 14
	s.SkylightWidth = 4
	s.LanternRise = 2
	s.Ground = 1
	s.H = 1.99
	normsNear(t, snowLanternFactors(s).b1, 2.99)
	s.H = 2
	normsNear(t, snowLanternFactors(s).b1, 2)
	s.Span = 12
	s.SkylightWidth = 8
	s.H = 1.5
	p = snowLanternFactors(s)
	normsNear(t, p.b1, 2)
	normsNear(t, p.mu3, 3)
	// At equality there is no second realisation.
	s.Span = 24
	s.SkylightWidth = 6
	s.LanternRise = 0
	s.H = 1
	s.Ground = 3
	s.Angle = 0
	s.RightRoof = nil
	a, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(snowPresentations(a)) != 6 {
		t.Fatal("duplicate at mu3=1")
	}
}
func TestNorms20261127LanternMasks(t *testing.T) {
	for n := 2; n <= 4; n++ {
		strips := make([][2]float64, n)
		for i := range strips {
			strips[i] = [2]float64{float64(2 * i), float64(2*i + 1)}
		}
		masks := snowLanternMasks(float64(2*n-1), strips)
		if len(masks) != (1<<n)-2 {
			t.Fatal(n, len(masks))
		}
		for i, m := range masks {
			for j := 0; j < n; j++ {
				want := 0.
				if (i+1)&(1<<j) != 0 {
					want = 1
				}
				qaRoofMu(t, SnowCase{Intervals: m}, float64(2*j)+.5, want)
			}
		}
	}
	for _, h := range []float64{2, .5} {
		s := defaultSnowCalc()
		s.Shape = "skylight"
		s.Span = 24
		s.Width = 30
		s.RoofHeight = 12
		s.Angle = 0
		s.Rise = 0
		s.H = h
		s.Ground = 2
		s.SkylightWidth = 6
		s.RightRoof = &SnowRoofPart{Shape: "skylight", Span: 24, Width: 30, RoofHeight: 12, SkylightWidth: 6, LanternHeight: h, SlopeMode: "angle"}
		got, e := SnowCompute(s)
		if e != nil {
			t.Fatal(e)
		}
		views := snowPresentations(got)
		full := 2
		if h < 1 {
			full = 3
		}
		if len(views) != full*7 {
			t.Fatal("two lanterns views", h, len(views), full*7)
		}
		for i, v := range views {
			if len(v.Cases) != 3 || strings.Join(v.Zones, "") != "ABC" {
				t.Fatal(v.Title, v.Zones)
			}
			for j, x := range []float64{4, 24, 44} {
				mask := i % 7
				want := 1.
				if mask > 0 && mask&(1<<j) == 0 {
					want = 0
				}
				qaRoofMu(t, v.Cases[1], x, want)
				// A and C on each selected strip retain the corresponding full
				// distribution; B's mask is identical and independent.
				for _, z := range []int{0, 2} {
					base := views[i-i%7].Cases[z]
					for _, p := range base.Intervals {
						if x >= p.X1 && x < p.X2 {
							qaRoofMu(t, v.Cases[z], x, want*p.muAt(x))
							break
						}
					}
				}
			}
			if i%7 > 0 {
				for _, c := range v.Cases {
					qaRoofMu(t, c, 12, 0)
					qaRoofMu(t, c, 36, 0)
				}
			}
		}
	}
}
func TestNorms20261127GableMasks(t *testing.T) {
	for _, alpha := range []float64{20, 25, 35} {
		s := defaultSnowCalc()
		s.Shape = "multi_gable"
		s.Count = 3
		s.Span = 24
		s.Width = 36
		s.Angle = alpha
		got, e := SnowCompute(s)
		if e != nil {
			t.Fatal(e)
		}
		full := 2
		if alpha >= 30 {
			full = 3
		}
		if alpha == 20 {
			if len(got.Cases) != full {
				t.Fatal("partial at threshold")
			}
			continue
		}
		maskCount := 4 + 2 + 2*s.Count // pre-existing mask family; no additional outward-only family
		if len(got.Cases) != full*(1+maskCount) {
			t.Fatal(alpha, len(got.Cases), full*(1+maskCount))
		}
		for v := 0; v < full; v++ {
			for k := 0; k < maskCount; k++ {
				m := got.Cases[full+k]
				a := got.Cases[full+v*maskCount+k]
				for j := 0; j < 8*s.Count; j++ {
					x := (float64(j) + .5) * s.Span / 8
					mask := 0.
					for _, p := range m.Intervals {
						if x >= p.X1 && x < p.X2 {
							mask = p.muAt(x)
							break
						}
					}
					for _, p := range got.Cases[v].Intervals {
						if x >= p.X1 && x < p.X2 {
							qaRoofMu(t, a, x, mask*p.muAt(x))
							break
						}
					}
				}
			}
		}
	}
}
func TestNorms20261127B8Numbers(t *testing.T) {
	for _, h := range []float64{.99, 1, 1.01} {
		v := snowB8Numbers(h, 2, 24, 24, 9.6, 9.6, .4, .4, false, false)
		if v.applicable != (h >= 1) {
			t.Fatal(h, v)
		}
	}
	v := snowB8Numbers(12, 4, 80, 80, 32, 32, .4, .4, false, false)
	normsNear(t, v.h5, 8)
	normsNear(t, v.peak, 6)
	normsNear(t, v.b, 16)
	v = snowB8Numbers(3, 2, 20, 20, 4, 8, .2, .4, false, false)
	normsNear(t, v.raw, 5)
	normsNear(t, v.b, 6*4.8/2.8)
	normsNear(t, v.peak, 3)
	v = snowB8Numbers(3, 2, 6, 20, 0, 6, 0, .3, false, false)
	normsNear(t, v.raw, 3)
	normsNear(t, v.b, 6)
	normsNear(t, v.bg, .4)
	v = snowB8Numbers(3, 2, 6, 20, 0, 6, 0, .3, true, false)
	normsNear(t, v.bg, 1-.3*20/17)
	v = snowB8Numbers(3, 2, 6, 6, 0, 6, 0, .3, true, false)
	normsNear(t, v.bg, .4)
	for _, l := range []float64{48, 60, 72} {
		v = snowB8Numbers(12, 1, l, 80, 100, 100, .4, .4, false, false)
		// max(l1,l2) used; use both equal for actual transition.
		v = snowB8Numbers(12, 1, l, l, 100, 100, .4, .4, false, false)
		normsNear(t, v.peak, 4+(l-48)/12)
	}
	v = snowB8Numbers(12, 1, 48, 48, 100, 100, .4, .4, false, true)
	normsNear(t, v.peak, 6)
}
func TestNorms20261127TransportAndGap(t *testing.T) {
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
