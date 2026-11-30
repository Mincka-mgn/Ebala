//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWind059AllZonesExportIndependentExcelAndWordDeferredExcel(t *testing.T) {
	windTestData(t)
	in := windDefaultInput("VII")
	in.Height = 15
	in.Depth = 20
	in.Rho = 10
	in.ProfileStep = 3
	c, e := CalculateWindVariants(in)
	if e != nil {
		t.Fatal(e)
	}
	detailed, names := windExpandReports([]WindCalculation{c}, []string{"Промышленный корпус"})
	expected := 0
	for _, v := range c.Variants {
		expected += len(v.Zones)
	}
	if len(detailed) != expected || len(names) != expected || expected < 8 {
		t.Fatalf("wrong report expansion: %d %d", len(detailed), expected)
	}
	dir := t.TempDir()
	xlsx := filepath.Join(dir, "wind059.xlsx")
	if e = exportTempExcel(TempReport{Version: 1, Winds: []WindCalculation{c}}, xlsx); e != nil {
		t.Fatal(e)
	}
	z, e := zip.OpenReader(xlsx)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	sheets := 0
	for _, f := range z.File {
		if strings.HasPrefix(f.Name, "xl/worksheets/") && strings.HasSuffix(f.Name, ".xml") {
			sheets++
		}
		if !strings.HasSuffix(f.Name, ".xml") {
			continue
		}
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(r)
		r.Close()
		if e != nil {
			t.Fatal(e)
		}
		if bytes.Contains(b, []byte("#REF!")) {
			t.Fatalf("invalid ref %s", f.Name)
		}
		decoder := xml.NewDecoder(bytes.NewReader(b))
		for {
			_, e = decoder.Token()
			if e != nil {
				if e != io.EOF {
					t.Fatalf("broken XML %s: %v", f.Name, e)
				}
				break
			}
		}
	}
	if sheets < expected*3+1 {
		t.Fatalf("some zones omitted from formula sheets: %d vs %d", sheets, expected)
	}
	docx := filepath.Join(dir, "wind059.docx")
	if e = exportTempWord(TempReport{Version: 1, Winds: []WindCalculation{c}, WindTitles: []string{"Промышленный корпус"}}, docx); e != nil {
		t.Fatal(e)
	}
	doc, e := zip.OpenReader(docx)
	if e != nil {
		t.Fatal(e)
	}
	defer doc.Close()
	found := 0
	for _, f := range doc.File {
		if f.Name != "word/document.xml" {
			continue
		}
		r, _ := f.Open()
		b, _ := io.ReadAll(r)
		r.Close()
		// One combined five-column table per saved normative zone, including
		// both sign alternatives. Individual engineering fields must NOT be
		// duplicated into many separately titled quasi-calculations.
		found = bytes.Count(b, []byte("Отметка, м"))
		for _, v := range c.Variants {
			if !bytes.Contains(b, []byte(v.Name)) {
				t.Fatalf("missing wind direction %q", v.Name)
			}
		}
	}
	if found != expected {
		t.Fatalf("Word dropped zone tables %d/%d", found, expected)
	}
	if st, e := os.Stat(docx); e != nil || st.Size() < 500 {
		t.Fatal("Word empty")
	}
}
