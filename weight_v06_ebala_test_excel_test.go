//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestV06OptionalWeightNameInReportsDeferredExcel(t *testing.T) {
	w := WeightCalc{Name: "", Rows: []WeightRow{{Name: "Безымянный слой", Kind: "direct", GNorm: 35, Gamma: 1.2}}}
	dir := t.TempDir()
	word := filepath.Join(dir, "w.docx")
	excel := filepath.Join(dir, "w.xlsx")
	if e := ExportWeightWord(w, word); e != nil {
		t.Fatal(e)
	}
	if e := ExportWeightExcel(w, excel); e != nil {
		t.Fatal(e)
	}
	xml := zipEntry(t, word, "word/document.xml")
	if strings.Contains(xml, "Конструкция:") {
		t.Fatal("unexpected construction-name line")
	}
	xml = zipEntry(t, excel, "xl/worksheets/sheet1.xml")
	if strings.Contains(xml, "СОБСТВЕННЫЙ ВЕС:") {
		t.Fatal("unexpected colon when name is blank")
	}
}
