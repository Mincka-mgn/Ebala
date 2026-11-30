//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test046ShedExcelUsesFormula(t *testing.T) {
	s := sampleSnow("shed")
	s.Count = 2
	s.Span = 12
	c, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	formula, _ := snowExcelMuFormula(c, c.Cases[1], c.Cases[1].Intervals[0], 5)
	if !strings.Contains(formula, "MOD(") {
		t.Fatalf("not formula driven: %s", formula)
	}
}

func Test046ExportShedAndParapetDeferredExcel(t *testing.T) {
	for _, kind := range []string{"shed", "parapet"} {
		s := sampleSnow(kind)
		s.Span = 20
		s.Width = 18
		s.RoofHeight = 12
		s.H = 2
		s.Count = 3
		result, e := SnowCompute(s)
		if e != nil {
			t.Fatal(kind, e)
		}
		dir := t.TempDir()
		doc := filepath.Join(dir, "report.docx")
		xl := filepath.Join(dir, "report.xlsx")
		if e := ExportSnowWord(result, doc); e != nil {
			t.Fatalf("%s Word: %v", kind, e)
		}
		if e := ExportSnowExcel(result, xl); e != nil {
			t.Fatalf("%s Excel: %v", kind, e)
		}
		for _, path := range []string{doc, xl} {
			f, e := os.Stat(path)
			if e != nil || f.Size() < 1000 {
				t.Fatalf("%s output %v", path, e)
			}
		}
	}
}
