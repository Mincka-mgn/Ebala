//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"math"
	"path/filepath"
	"testing"
)

func TestExcelMultiWheel022DeferredExcel(t *testing.T) {
	pts := make([]CranePoint, 32)
	for i := range pts {
		pts[i] = CranePoint{XMM: 1000 + float64(i)*1100, PKN: 650 + float64(i%5)*27, Crane: "Кран 400 т"}
	}
	r := CranePlacementResult{SpansMM: []float64{36000, 36000}}
	c := CranePlacementCase{Name: "M+ в середине пролёта 1", Units: "кН·м", SectionMM: 18000, Points: pts}
	out, e := solveCraneBeam(r.SpansMM, pts, []float64{18})
	if e != nil {
		t.Fatal(e)
	}
	c.Value = out.moments[0]
	if math.IsNaN(c.Value) {
		t.Fatal("nan")
	}
	r.Cases = []CranePlacementCase{c}
	if err := exportCranePlacementExcel(r, filepath.Join(t.TempDir(), "multiwheel.xlsx")); err != nil {
		t.Fatal(err)
	}
}
