//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"archive/zip"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestWind062ZeroRoofHasNoRoofCasesInAnyOutputDeferredExcel(t *testing.T) {
	windTestData(t)
	in := testRoofCaseBase(0)
	in.PulseMode = "mean"
	c, err := CalculateWindVariants(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Variants) != 2 {
		t.Fatalf("expected two wind directions, got %d", len(c.Variants))
	}
	wind697CheckFlatRoof(t, c)
	dir := t.TempDir()
	report := TempReport{Version: 1, Winds: []WindCalculation{c}, WindTitles: []string{"Здание без подъёма кровли"}}
	doc := filepath.Join(dir, "Проверка.docx")
	xls := filepath.Join(dir, "Проверка.xlsx")
	if err = exportTempWord(report, doc); err != nil {
		t.Fatal(err)
	}
	if err = exportTempExcel(report, xls); err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(doc)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for _, f := range r.File {
		if f.Name == "word/document.xml" {
			stream, _ := f.Open()
			raw, _ := io.ReadAll(stream)
			stream.Close()
			if !strings.Contains(string(raw), "Результаты для кровли") || !strings.Contains(string(raw), "Зона F") {
				t.Fatal("flat roof missing from DOCX")
			}
		}
	}
	r2, err := zip.OpenReader(xls)
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Close()
	sheets := 0
	for _, f := range r2.File {
		if strings.HasPrefix(f.Name, "xl/worksheets/") && strings.HasSuffix(f.Name, ".xml") {
			sheets++
		}
	}
	if sheets < 5 {
		t.Fatalf("Excel missing calculated wall sheets: %d", sheets)
	}
}
