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

func TestClimateExcelWordExportDeferredExcel(t *testing.T) {
	p := initialProject()
	p.SetSite(climateFromRecord(pickCity(t, "Казань")))
	x := filepath.Join(t.TempDir(), "result.xlsx")
	w := filepath.Join(t.TempDir(), "result.docx")
	if err := ExportExcel(p, x); err != nil {
		t.Fatal(err)
	}
	if err := ExportWord(p, w); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ file, part, needle string }{
		{x, "xl/worksheets/sheet2.xml", "&#39;Местность&#39;!B7"},
		{x, "xl/worksheets/sheet3.xml", "Казань"},
		{x, "xl/workbook.xml", "Местность"},
		{w, "word/document.xml", "Казань"},
	} {
		z, err := zip.OpenReader(tc.file)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, f := range z.File {
			if f.Name == tc.part {
				r, err := f.Open()
				if err != nil {
					t.Fatal(err)
				}
				b, err := io.ReadAll(r)
				r.Close()
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(b), tc.needle) {
					found = true
				}
				break
			}
		}
		z.Close()
		if !found {
			t.Fatalf("missing %s in %s", tc.needle, tc.part)
		}
	}
}
