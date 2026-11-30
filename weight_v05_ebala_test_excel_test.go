//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV05WordWeightPrecisionDeferredExcel(t *testing.T) {
	w := WeightCalc{Name: "Кровля", Rows: []WeightRow{{Name: "Плита", Kind: "direct", GNorm: 296.123, Gamma: 1.1}}}
	path := filepath.Join(t.TempDir(), "w.docx")
	if e := ExportWeightWord(w, path); e != nil {
		t.Fatal(e)
	}
	x := zipEntry(t, path, "word/document.xml")
	if !strings.Contains(x, "296,1") || !strings.Contains(x, "325,7") || strings.Contains(x, "296,123") {
		t.Fatalf("wrong decimal precision: %s", x)
	}
	ex := filepath.Join(t.TempDir(), "w.xlsx")
	if e := ExportWeightExcel(w, ex); e != nil {
		t.Fatal(e)
	}
	sx := zipEntry(t, ex, "xl/styles.xml")
	if !strings.Contains(sx, "0.0") || !strings.Contains(sx, "0.0000") {
		t.Fatal("load vs gamma styles missing")
	}
	if _, e := os.Stat(ex); e != nil {
		t.Fatal(e)
	}
}
