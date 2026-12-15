//go:build ebala_test_experimental

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"math"
	"testing"
)

func Test050Zone5ModeAndAngularDistribution(t *testing.T) {
	s := snow050Sample()
	g, e := makeSphereConeGeometry(s)
	if e != nil {
		t.Fatal(e)
	}
	if g.Angle1 <= 30 {
		t.Fatalf("test geometry does not reach zone 6: %.4f", g.Angle1)
	}
	r := g.ConeRadius / 2
	m, z := g.spatialMu(r, 270)
	if z != 5 || m <= 0 {
		t.Fatalf("default interpretation zone 5: z=%d μ=%g", z, m)
	}
	strict := s
	strict.SphereStrictFormula = true
	gs, e := makeSphereConeGeometry(strict)
	if e != nil {
		t.Fatal(e)
	}
	m, z = gs.spatialMu(r, 270)
	if z != 5 || m != 0 {
		t.Fatalf("strict interpretation must return zero: z=%d μ=%g", z, m)
	}
	for _, it := range []struct {
		beta  float64
		outer bool
		zone  int
	}{
		{0, true, 2}, {45, true, 1}, {90, true, 1}, {270, true, 6},
		{45, false, 3}, {90, false, 3}, {270, false, 5},
	} {
		radius := r
		if it.outer {
			radius = (g.ConeRadius + g.D/2) / 2
		}
		_, zone := g.spatialMu(radius, it.beta)
		if zone != it.zone {
			t.Errorf("r=%g β=%g: zone=%d want=%d", radius, it.beta, zone, it.zone)
		}
	}
	radius := (g.ConeRadius + g.D/2) / 2
	peak, _ := g.spatialMu(radius, 90)
	for _, beta := range []float64{0, 30, 150, 180} {
		mu, _ := g.spatialMu(radius, beta)
		if math.Abs(mu-0.5*peak) > 1e-8 {
			t.Errorf("zone2/boundary beta=%g: µ=%g, expected µ90/2=%g", beta, mu, 0.5*peak)
		}
	}
}

func Test050PartialSectors(t *testing.T) {
	s, e := SnowCompute(snow050Sample())
	if e != nil {
		t.Fatal(e)
	}
	if len(s.Cases) != 8 {
		t.Fatalf("expected 2 primary + 6 partial, got %d", len(s.Cases))
	}
	partial := s.Cases[2:]
	for i, c := range partial {
		low, high, ok := snowPartialSectorBounds(c)
		if !ok || high-low != 180 && high-low != 90 {
			t.Fatalf("bad partial title %q", c.Title)
		}
		if len(c.Polar) != 13*37 {
			t.Fatalf("case %d: polar=%d", i, len(c.Polar))
		}
		good := false
		for _, p := range c.Polar {
			beta := math.Mod(p.Beta, 360)
			if beta < low || beta >= high {
				if p.Mu != 0 {
					t.Fatalf("outside sector has snow: %s %+v", c.Title, p)
				}
			} else if p.Mu > 0 {
				good = true
			}
		}
		if !good {
			t.Errorf("no positive snow in %s", c.Title)
		}
	}
	s.Angle = 18
	s.H = 3
	s.RoofHeight = 6
	// When max roof slope remains below 20 degrees, no partial cases.
	// Use a shallow cone instead of relying on the spherical join geometry.
	q := sampleSnow("cone")
	q.Angle = 10
	v, e := SnowCompute(q)
	if e != nil {
		t.Fatal(e)
	}
	if len(v.Cases) != 2 {
		t.Fatalf("partial sectors added to shallow cone: %d", len(v.Cases))
	}
}
