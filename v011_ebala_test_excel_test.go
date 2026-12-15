//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func Test011IndependentElevationAndNoDiagnosticInReportDeferredExcel(t *testing.T) {
	for _, raw := range []string{"Сиськи", "80", "0", "-25"} {
		s := Site{Region: "Краснодарский край", Place: "Тихорецк"}
		s.SetElevationText(raw)
		if !siteReportHasInput(s) {
			t.Fatal("only elevation must count as filled")
		}
		rows, err := siteReportRows(s)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, r := range rows {
			if r.Parameter == "Абсолютная отметка h, м" && r.Value == raw {
				found = true
			}
		}
		if !found {
			t.Fatalf("lost height %q", raw)
		}
		word := filepath.Join(t.TempDir(), "check.docx")
		xlsx := filepath.Join(t.TempDir(), "check.xlsx")
		if e := ExportSiteWord(s, word); e != nil {
			t.Fatal(e)
		}
		if e := ExportSiteExcel(s, xlsx); e != nil {
			t.Fatal(e)
		}
		for _, tc := range []struct{ file, part string }{{word, "word/document.xml"}, {xlsx, "xl/worksheets/sheet1.xml"}} {
			data := zipPart(t, tc.file, tc.part)
			if !strings.Contains(data, raw) {
				t.Fatalf("lost %q in %s", raw, tc.file)
			}
			if strings.Contains(data, "Районы определены по предварительному справочнику") || strings.Contains(data, "Примечание: районы") || strings.Contains(data, "ПРЕДУПРЕЖДЕНИЕ") {
				t.Fatal("diagnostic leaked into the report")
			}
		}
	}
	empty := Site{}
	if siteReportHasInput(empty) {
		t.Fatal("empty form isn't empty")
	}
	word := filepath.Join(t.TempDir(), "empty.docx")
	if err := ExportSiteWord(empty, word); err != nil {
		t.Fatal(err)
	}
}
