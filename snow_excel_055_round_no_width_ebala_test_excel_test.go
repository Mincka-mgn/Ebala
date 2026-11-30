//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func Test055SphereConeDoesNotInventWidthOrLc(t *testing.T) {
	s := snow048SphereConeSample()
	s.Width = 12345 // deliberately unrelated to the geometry of a circular roof
	input := snowExcelInputData(s)
	coef := snowExcelCoefData(s)
	guide := snowExcelFormulaGuide(s)
	if !strings.Contains(input, "D — диаметр покрытия") || !strings.Contains(coef, "D — диаметр, м") {
		t.Fatal("diameter must be the only horizontal dimension of B.15a")
	}
	cell := func(body, address string) bool {
		return regexp.MustCompile(`<c[^>]* r="` + address + `"`).MatchString(body)
	}
	for _, tc := range []struct{ label, data string }{{"input", input}, {"coef", coef}} {
		if cell(tc.data, "B12") || cell(tc.data, "A12") || (tc.label == "coef" && (cell(tc.data, "B6") || cell(tc.data, "A6"))) {
			t.Fatalf("%s contains a made-up B or lc cell", tc.label)
		}
		if strings.Contains(tc.data, "12345") {
			t.Fatalf("%s copied the rectangular width to B.15a", tc.label)
		}
	}
	if !strings.Contains(coef, "ce для Б.15а") || !strings.Contains(coef, "ct по п. 10.10") || !strings.Contains(coef, "<f>B45</f>") || !strings.Contains(coef, "<f>B46</f>") {
		t.Fatal("the existing snow load coefficient links must remain live")
	}
	if strings.Contains(guide, "lc = min(100;") || !strings.Contains(guide, "диаметр круглого покрытия") {
		t.Fatal("the formula guide must not instruct a rectangular calculation for B.15a")
	}
	gable := s
	gable.Shape = "gable"
	if !cell(snowExcelInputData(gable), "B12") || !cell(snowExcelCoefData(gable), "B6") || !cell(snowExcelCoefData(gable), "B12") {
		t.Fatal("noncircular roofs must retain their independent width and lc")
	}
}

func Test055B15aStandaloneWorkbookNoFakeRectangularCells(t *testing.T) {
	s := snow048SphereConeSample()
	c, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "sphere_cone_055.xlsx")
	if err := ExportSnowExcel(c, path); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var hasDiameter, hasZone5, hasCe bool
	for _, f := range z.File {
		if !strings.HasPrefix(f.Name, "xl/worksheets/") || !strings.HasSuffix(f.Name, ".xml") {
			continue
		}
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(r)
		_ = r.Close()
		if err != nil {
			t.Fatal(err)
		}
		st := string(content)
		hasDiameter = hasDiameter || strings.Contains(st, "D — диаметр покрытия")
		hasZone5 = hasZone5 || strings.Contains(st, "Угол для зоны 5")
		hasCe = hasCe || strings.Contains(st, "ce для Б.15а")
	}
	if !hasDiameter || !hasZone5 || !hasCe {
		t.Fatalf("incomplete B.15a workbook, diameter=%v, zone5=%v, ce=%v", hasDiameter, hasZone5, hasCe)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}
