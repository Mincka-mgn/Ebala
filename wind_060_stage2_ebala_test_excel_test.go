//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWind060RoofXLSXFormulaIndependence(t *testing.T) {
	windTestData(t)
	c, e := CalculateWindVariants(testRoofCaseBase(20))
	if e != nil {
		t.Fatal(e)
	}
	entries := map[string]string{
		"xl/workbook.xml":            `<workbook><sheets></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships></Relationships>`,
		"[Content_Types].xml":        `<Types></Types>`,
	}
	if e := windExcelAdd(entries, []WindCalculation{c}, []string{"Проверочная двускатная крыша"}); e != nil {
		t.Fatal(e)
	}
	for _, sheet := range []string{"Ветер В.3а 1", "Ветер В.3а 2", "Ветер В.3б"} {
		if !strings.Contains(entries["xl/workbook.xml"], sheet) {
			t.Fatalf("missing normative sheet %s", sheet)
		}
	}
	all := strings.Join(mapValues(entries), "\n")
	if !strings.Contains(all, "DEGREES(ATAN(2*") {
		t.Fatal("pitch is not calculated by Excel")
	}
	for _, part := range []string{"Ветер В.3а 1", "Ветер В.3а 2", "Ветер В.3б", "B46", "B47", "MATCH(", "INDEX("} {
		if !strings.Contains(all, part) {
			t.Fatalf("missing formula dependency %s", part)
		}
	}
	// No precomputed Go c in coefficient cells of roof calculation sheets.
	for _, content := range entries {
		if strings.Contains(content, "Аэродинамический коэффициент c") && strings.Contains(content, "В.3") {
			if !strings.Contains(content, "<f>IF(") {
				t.Fatal("coefficient is cached instead of formula")
			}
		}
	}
	// Structural check with an actual workbook emitted by the Ebala writer.
	dir := t.TempDir()
	path := filepath.Join(dir, "roof.xlsx")
	if e := exportTempExcel(TempReport{Version: 1, Winds: []WindCalculation{c}, WindTitles: []string{"Тест"}}, path); e != nil {
		t.Fatal(e)
	}
	z, e := zip.OpenReader(path)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	if len(z.File) < 12 {
		t.Fatal("suspiciously small Excel package")
	}
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, ".xml") && f.UncompressedSize64 == 0 {
			t.Fatalf("empty XML %s", f.Name)
		}
	}
	_ = os.Remove(path)
}
