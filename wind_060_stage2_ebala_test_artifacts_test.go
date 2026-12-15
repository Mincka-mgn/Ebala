//go:build ebala_test_artifacts

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWind060QAExport(t *testing.T) {
	folder := os.Getenv("EBALA_WIND_QA_OUT")
	if folder == "" {
		t.Skip("Set EBALA_WIND_QA_OUT for export samples")
	}
	windTestData(t)
	if e := os.MkdirAll(folder, 0755); e != nil {
		t.Fatal(e)
	}
	calc, e := CalculateWindVariants(testRoofCaseBase(20))
	if e != nil {
		t.Fatal(e)
	}
	rpt := TempReport{Version: 1, Winds: []WindCalculation{calc}, WindTitles: []string{"Проверочная двускатная кровля"}}
	if e := exportTempExcel(rpt, filepath.Join(folder, "Wind_Roof_20deg.xlsx")); e != nil {
		t.Fatal(e)
	}
	if e := exportTempWord(rpt, filepath.Join(folder, "Wind_Roof_20deg.docx")); e != nil {
		t.Fatal(e)
	}
}
