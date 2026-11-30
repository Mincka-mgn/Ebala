//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"strings"
	"testing"
)

func Test056B8ExcelUsesS0Ground(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "mono"
	s.RightRoof = &SnowRoofPart{Shape: "mono", Span: 12, Width: 12}
	sheet := snowExcelPairedStepData(s)
	if !strings.Contains(sheet, "S₀ = Sg") || strings.Contains(sheet, "$B$2*'Коэффициенты'!$B$21") {
		t.Fatal("B.8 worksheet still uses the thermal factor in S0")
	}
}
