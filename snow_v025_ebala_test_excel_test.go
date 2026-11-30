//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"archive/zip"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnowV025LanternAndExportsDeferredExcel(t *testing.T) {
	s := sampleSnow("skylight")
	s.SkylightWidth = 6
	s.H = 2
	s.Span = 18
	s.JanuarySet = true
	s.JanuaryTemp = -10
	s.RoofHeight = 8
	s, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(s.Cases) != 12 || len(snowPresentations(s)) != 6 {
		t.Fatalf("expected 6 groups (12 source cases), got %d/%d", len(snowPresentations(s)), len(s.Cases))
	}
	if math.Abs(s.MaxMu(s.Cases[2])-2.5) > 1e-9 {
		t.Fatalf("B.3 lantern coefficient %.3f", s.MaxMu(s.Cases[2]))
	}
	dir := t.TempDir()
	excel := filepath.Join(dir, "snow.xlsx")
	word := filepath.Join(dir, "snow.docx")
	if e = ExportSnowWord(s, word); e != nil {
		t.Fatal(e)
	}
	// Word acceptance is independent of the disabled Excel exporter.
	doc := normsDocXML(t, word)
	for _, v := range snowPresentations(s) {
		if !strings.Contains(doc, v.Title) {
			t.Fatal("missing loading heading", v.Title)
		}
	}
	if e = ExportSnowExcel(s, excel); e != nil {
		t.Fatal(e)
	}
	for _, file := range []string{excel, word} {
		z, e := zip.OpenReader(file)
		if e != nil {
			t.Fatal(e)
		}
		n := 0
		for _, f := range z.File {
			if strings.Contains(f.Name, "/snow_") && strings.HasSuffix(f.Name, ".png") {
				n++
			}
		}
		z.Close()
		expected := 1 // Excel retains only the roof plan; epures are native charts.
		if file == word {
			expected = len(s.Cases) + 4
		} // two joint-zone B sections and the approved plan
		if n != expected {
			t.Fatalf("%s images %d expected %d", file, n, expected)
		}
	}
	z, e := zip.OpenReader(excel)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, "sheet1.xml") {
			r, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			b, e := io.ReadAll(r)
			r.Close()
			if e != nil {
				t.Fatal(e)
			}
			text := string(b)
			// The main load sheet must take its outputs from the independently computed coefficient and variant sheets.
			if !strings.Contains(text, "Коэффициенты") || !strings.Contains(text, "Перечень загружений") {
				t.Fatal("main load sheet not linked to formulas")
			}
		}
	}
	_ = os.Stdout
}
