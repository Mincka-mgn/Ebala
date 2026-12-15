//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestV04EditableReportsDeferredExcel(t *testing.T) {
	w := exampleWeight()
	x := filepath.Join(t.TempDir(), "weight.xlsx")
	if e := ExportWeightExcel(w, x); e != nil {
		t.Fatal(e)
	}
	sx := zipEntry(t, x, "xl/worksheets/sheet1.xml")
	for _, v := range []string{"C3*D3/1000", "E4*F4", "IF(E6=0,&#34;&#34;,G6/E6)", "Непонятная хуетень"} {
		if !strings.Contains(sx, v) {
			t.Errorf("missing XLSX element %q", v)
		}
	}
	wd := filepath.Join(t.TempDir(), "weight.docx")
	if e := ExportWeightWord(w, wd); e != nil {
		t.Fatal(e)
	}
	ds := zipEntry(t, wd, "word/document.xml")
	for _, v := range []string{"Непонятная хуетень", "коэффициент надёжности", "407"} {
		if !strings.Contains(ds, v) {
			t.Errorf("missing DOCX %q", v)
		}
	}
	p := initialProject()
	p.Weight = &w
	fullx := filepath.Join(t.TempDir(), "full.xlsx")
	if e := ExportExcel(p, fullx); e != nil {
		t.Fatal(e)
	}
	full := zipEntry(t, fullx, "xl/worksheets/sheet1.xml")
	if !strings.Contains(full, "Непонятная хуетень") || !strings.Contains(full, "IF(E6=0,&#34;&#34;,G6/E6)") {
		t.Fatal("native project export didn't use new table")
	}
	fullw := filepath.Join(t.TempDir(), "full.docx")
	if e := ExportWord(p, fullw); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(zipEntry(t, fullw, "word/document.xml"), "Непонятная хуетень") {
		t.Fatal("native Word report missing direct row")
	}
}
