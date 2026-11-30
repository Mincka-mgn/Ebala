//go:build ebala_test_experimental

// Restore after the standalone step shape is exposed again.
package main

import "testing"

func TestSnowV025StandaloneStepExposureDeferredExperimental(t *testing.T) {
	s := sampleSnow("step")
	s.H = 3
	s.Terrain = "А"
	s.Exposed = true
	s.JanuarySet = true
	s.JanuaryTemp = -10
	s.WinterWindSet = true
	s.WinterWind = 5
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if out.CE != 1 {
		t.Fatal("roof step: do not apply global wind reduction")
	}
}
