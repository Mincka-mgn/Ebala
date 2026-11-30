//go:build ebala_test_experimental

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"math"
	"strings"
	"testing"
)

func TestSnowStepAndVaultDeferredExperimental(t *testing.T) {
	s := sampleSnow("wall")
	s.H = .25
	ss, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(ss.Cases) != 1 {
		t.Fatalf("drift not applicable at low h: %d", len(ss.Cases))
	}
	s.H = 2
	s.LowerShape = "gable"
	s.Angle = 20
	ss, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(ss.Cases) < 3 || !strings.Contains(ss.Cases[len(ss.Cases)-1].Title, "перепада") {
		t.Fatalf("missing bag: %v", ss.Cases)
	}
	s = sampleSnow("vault")
	ss, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(ss.Cases) != 3 || math.Abs(ss.MaxMu(ss.Cases[0])-1) > 1e-12 {
		t.Fatalf("vault: %v", ss.Cases)
	}
}
