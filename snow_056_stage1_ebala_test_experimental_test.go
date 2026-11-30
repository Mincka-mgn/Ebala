//go:build ebala_test_experimental

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"math"
	"strings"
	"testing"
)

func Test056B15aAzimuthAndSeam(t *testing.T) {
	s := sample049()
	g, err := makeSphereConeGeometry(s)
	if err != nil {
		t.Fatal(err)
	}
	r := (g.ConeRadius + g.D/2) / 2
	mu90, zone := g.spatialMu(r, 90)
	if zone != 1 || mu90 <= 0 {
		t.Fatalf("beta90: zone=%d mu=%g", zone, mu90)
	}
	for _, b := range []float64{0, 30, 150, 180, 360} {
		got, _ := g.spatialMu(r, b)
		if math.Abs(got-0.5*mu90) > 1e-10 {
			t.Fatalf("beta%g = %g; expected %g", b, got, 0.5*mu90)
		}
	}
	mu270, zone := g.spatialMu(r, 270)
	if zone != 6 || math.Abs(mu270-0.5*mu90) > 1e-10 {
		t.Fatalf("zone6 beta270: mu=%g zone=%d want=%g", mu270, zone, 0.5*mu90)
	}
	for _, b := range []float64{30 - 1e-6, 30 + 1e-6, 150 - 1e-6, 150 + 1e-6} {
		got, _ := g.spatialMu(r, b)
		if math.Abs(got-0.5*mu90) > 1e-6 {
			t.Fatalf("non-seamless zone1/2 beta%g: %g", b, got)
		}
	}
	mz5, z5 := g.spatialMu(g.ConeRadius/2, 270)
	if z5 != 5 || mz5 <= 0 {
		t.Fatalf("zone5 beta270: %g / %d", mz5, z5)
	}
	if _, z4 := g.spatialMu(g.ConeRadius/2, 180); z4 != 4 {
		t.Fatalf("zone4 beta180: %d", z4)
	}
}

func Test056B15aCr1UsesVirtualSphereRise(t *testing.T) {
	g, err := makeSphereConeGeometry(sample049())
	if err != nil {
		t.Fatal(err)
	}
	fs := (g.D / 2) * math.Tan(g.Angle1*math.Pi/360)
	if math.Abs(g.sphereOnlyRise()-fs) > 1e-12 {
		t.Fatal("wrong virtual sphere rise")
	}
	if math.Abs(fs-g.Rise) < 0.1 {
		t.Fatalf("control geometry not discriminating: fs=%g f=%g", fs, g.Rise)
	}
	expected := 2.55 - math.Exp(0.8-14*fs/g.D)
	// Choose alpha=30° point so domeMu2 equals Cr1.
	r30 := g.CenterX + math.Abs(g.SphereRadius)*0.5
	if r30 >= g.ConeRadius && r30 <= g.D/2 && math.Abs(g.sideAngle(r30)-30) < 1e-6 {
		mu := g.domeMu2(r30)
		if math.Abs(mu-expected) > 1e-9 {
			t.Fatalf("Cr1=%g expected=%g", mu, expected)
		}
	}
	// The formula is expressed in the independent Excel geometry as well.
	excel := snowExcelSphereGeometry(sample049(), "Исходные данные")
	if !strings.Contains(excel, "14*B23/B3") || !strings.Contains(excel, "B3/2*TAN(RADIANS(B7/2))") {
		t.Fatal("Excel still computes Cr1 from the overall rise")
	}
}

func Test056B15aMaxIndependentOfPolarGridStep(t *testing.T) {
	ref := -1.0
	for _, step := range []float64{5, 7, 15, 30, 90} {
		s := sample049()
		s.BetaStep = step
		got, err := SnowCompute(s)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Cases) < 2 {
			t.Fatal("missing spatial case")
		}
		c := got.Cases[1]
		max := got.MaxMu(c)
		if ref < 0 {
			ref = max
		} else if math.Abs(max-ref) > 1e-10 {
			t.Fatalf("beta step=%g: max=%g, expected=%g", step, max, ref)
		}
		for _, p := range c.Polar {
			if p.Mu > max+1e-10 {
				t.Fatalf("grid exceeds analytic max at beta=%g r=%g: %g>%g", p.Beta, p.Radius, p.Mu, max)
			}
		}
		v := snowPresentations(got)
		if math.Abs(v[1].MaxMu()-max) > 1e-10 {
			t.Fatalf("presentation shows %g, kernel peak %g", v[1].MaxMu(), max)
		}
	}
}

func Test056DiameterCorrectedBeforeCompute(t *testing.T) {
	for _, input := range []struct{ d, r, f, alpha float64 }{
		{20, 8, 10, 20}, {10, 8, 10, 20}, {10, 8, 2, 20},
	} {
		s := defaultSnowCalc()
		s.Shape = "sphere_cone"
		s.Span, s.Width, s.SkylightWidth, s.H, s.Angle = input.d, input.d, input.r, input.f, input.alpha
		s.RoofHeight = 15
		old, updated, changed := sphereConeExpandDiameter(&s)
		if !changed || updated <= 2*input.r || old != input.d {
			t.Fatalf("D=%g,r=%g,f=%g: old=%g new=%g changed=%v", input.d, input.r, input.f, old, updated, changed)
		}
		_, again, changedAgain := sphereConeExpandDiameter(&s)
		if changedAgain || again != updated {
			t.Fatalf("non-idempotent geometry correction: %g -> %g", updated, again)
		}
		t.Logf("D=%.3f r=%.3f f=%.3f alpha=%.1f: pre-edit diameter -> %.3f", input.d, input.r, input.f, input.alpha, updated)
	}
}
