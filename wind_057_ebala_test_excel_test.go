//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"archive/zip"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWind057WordAndIndependentExcelDeferredExcel(t *testing.T) {
	c := windSample(t)
	dir := t.TempDir()
	if specified := os.Getenv("EBALA_WIND_QA_OUT"); specified != "" {
		dir = specified
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	report := TempReport{Version: 1, Winds: []WindCalculation{c}, WindTitles: []string{"Контрольный фасад"}}
	for _, tc := range []struct {
		name string
		f    func(TempReport, string) error
	}{{"wind.docx", exportTempWord}, {"wind.xlsx", exportTempExcel}} {
		p := filepath.Join(dir, tc.name)
		if e := tc.f(report, p); e != nil {
			t.Fatalf("%s: %v", tc.name, e)
		}
		z, e := zip.OpenReader(p)
		if e != nil {
			t.Fatal(e)
		}
		sheets := 0
		hasForm := false
		hasNorm := false
		for _, f := range z.File {
			if !strings.HasSuffix(f.Name, ".xml") {
				continue
			}
			r, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			data := make([]byte, f.UncompressedSize64)
			_, _ = r.Read(data)
			r.Close()
			dec := xml.NewDecoder(strings.NewReader(string(data)))
			for {
				if _, e := dec.Token(); e != nil {
					if e.Error() != "EOF" {
						t.Fatalf("%s invalid XML %s: %v", tc.name, f.Name, e)
					}
					break
				}
			}
			if strings.HasPrefix(f.Name, "xl/worksheets/") {
				sheets++
			}
			if strings.Contains(string(data), "Ветер Исходные 1") && strings.Contains(string(data), "Ветер Расчёт 1") {
				hasNorm = true
			}
			if strings.Contains(string(data), "VLOOKUP") && strings.Contains(string(data), "INDEX") && strings.Contains(string(data), "MATCH") {
				hasForm = true
			}
			if strings.Contains(string(data), "#REF!") {
				t.Fatalf("%s #REF!", tc.name)
			}
			if strings.Contains(f.Name, "document.xml") && !strings.Contains(string(data), "0,451") {
				t.Fatal("Word lacks core result")
			}
		}
		z.Close()
		if tc.name == "wind.xlsx" && (!hasForm || !hasNorm || sheets < 9) {
			t.Fatalf("no formula/sources, sheets=%d hasForm=%v hasNorm=%v", sheets, hasForm, hasNorm)
		}
	}
}
