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

func TestSnowV030WorkbookSeparateSheets(t *testing.T) {
	s := sampleSnow("skylight")
	s.JanuarySet = true
	s.JanuaryTemp = -12
	s, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	dest := filepath.Join(t.TempDir(), "snow.xlsx")
	if e = ExportSnowExcel(s, dest); e != nil {
		t.Fatal(e)
	}
	z, e := zip.OpenReader(dest)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	imgs := 0
	mainHasDrawing := false
	other := 0
	audit := false
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, ".png") {
			imgs++
		}
		if f.Name == "xl/worksheets/sheet1.xml" {
			r, _ := f.Open()
			data, _ := io.ReadAll(r)
			r.Close()
			mainHasDrawing = strings.Contains(string(data), `<drawing `)
		}
		if strings.HasPrefix(f.Name, "xl/worksheets/") && strings.HasSuffix(f.Name, ".xml") && !strings.Contains(f.Name, "/_rels/") {
			other++
		}
		if f.Name == "xl/workbook.xml" {
			r, _ := f.Open()
			data, _ := io.ReadAll(r)
			r.Close()
			audit = strings.Contains(string(data), "Коэффициенты")
		}
	}
	// Chart-based Excel retains one geometry PNG instead of one per variant.
	if imgs != 1 || mainHasDrawing || other < len(s.Cases)+3 || !audit {
		t.Fatalf("images %d, drawing in main %v, sheets %d, audit %v", imgs, mainHasDrawing, other, audit)
	}
}
