//go:build ebala_test_experimental

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"math"
	"testing"
)

func Test055SphereConeZone5AndOtherLoadsUnchangedByWidth(t *testing.T) {
	a := snow048SphereConeSample()
	a.Angle = 18
	a.Width = 0
	b := a
	b.Width = 1000
	ga, err := makeSphereConeGeometry(a)
	if err != nil {
		t.Fatal(err)
	}
	gb, err := makeSphereConeGeometry(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, radius := range []float64{0, 3, a.SkylightWidth, a.SkylightWidth + 0.01, a.Span / 2} {
		for _, beta := range []float64{0, 30, 60, 90, 120, 150, 180} {
			ma, za := ga.spatialMu(radius, beta)
			mb, zb := gb.spatialMu(radius, beta)
			if za != zb || math.Abs(ma-mb) > 1e-12 {
				t.Fatalf("B changed physical load at r=%g beta=%g: (%g/%d) vs (%g/%d)", radius, beta, ma, za, mb, zb)
			}
		}
	}
	if ga.StrictZone5Formula || gb.StrictZone5Formula {
		t.Fatal("B.15a approved default interpretation has changed")
	}
	// The entire public calculation must work without a rectangular B input.
	ca, err := SnowCompute(a)
	if err != nil {
		t.Fatal(err)
	}
	cb, err := SnowCompute(b)
	if err != nil {
		t.Fatal(err)
	}
	if ca.Width != ca.Span || cb.Width != cb.Span || len(ca.Cases) != len(cb.Cases) {
		t.Fatal("a circular plan must use D internally without requiring B")
	}
	for i := range ca.Cases {
		if math.Abs(ca.MaxMu(ca.Cases[i])-cb.MaxMu(cb.Cases[i])) > 1e-12 {
			t.Fatal("a fictitious B changed the full computed B.15a load")
		}
	}
	mu, zone := ga.spatialMu(a.SkylightWidth/2, 270)
	if zone != 5 || mu <= 0 {
		t.Fatalf("zone 5 must retain the approved load at cone slope 18°, got zone=%d mu=%g", zone, mu)
	}
}
