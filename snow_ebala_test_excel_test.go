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

func TestSnowExportsDeferredExcel(t *testing.T) {
	dir := t.TempDir()
	s := sampleSnow("gable")
	s.Angle = 20
	var e error
	s, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	for _, ext := range []string{"docx", "xlsx"} {
		path := filepath.Join(dir, "snow."+ext)
		if ext == "docx" {
			e = ExportSnowWord(s, path)
		} else {
			e = ExportSnowExcel(s, path)
		}
		if e != nil {
			t.Fatal(e)
		}
		r, e := zip.OpenReader(path)
		if e != nil {
			t.Fatal(e)
		}
		images, charts, found := 0, 0, false
		for _, f := range r.File {
			if strings.HasSuffix(f.Name, ".png") {
				images++
			}
			if strings.HasPrefix(f.Name, "xl/charts/chart") && strings.HasSuffix(f.Name, ".xml") {
				charts++
			}
			if strings.HasSuffix(f.Name, "document.xml") || strings.HasSuffix(f.Name, "sheet1.xml") {
				handle, er := f.Open()
				if er != nil {
					t.Fatal(er)
				}
				b := make([]byte, f.UncompressedSize64)
				_, _ = handle.Read(b)
				handle.Close()
				if strings.Contains(string(b), "Снеговые нагрузки") || strings.Contains(string(b), "СНЕГОВЫЕ НАГРУЗКИ") || strings.Contains(string(b), "РАСЧЁТ СНЕГОВЫХ НАГРУЗОК") {
					found = true
				}
			}
		}
		r.Close()
		// Word carries static epures; Excel contains only geometry PNG and formula-driven charts.
		if !found || (ext == "docx" && images != len(snowDisplayViews(s))+1) || (ext == "xlsx" && (images != 1 || charts != len(snowExcelVariants(s)))) {
			t.Fatalf("%s: images=%d, cases=%d, found=%v", ext, images, len(s.Cases), found)
		}
		fi, _ := os.Stat(path)
		if fi.Size() < 3000 {
			t.Fatalf("report too small: %s", path)
		}
	}
}
