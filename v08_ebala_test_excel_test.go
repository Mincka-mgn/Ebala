//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestShortReportsOmitUnassignedDeferredExcel(t *testing.T) {
	s := Site{Region: "Красноярский край", Place: "Дефановка", SnowZone: "II", SnowGround: 1}
	rows, e := siteReportRows(s)
	if e != nil || len(rows) != 1 || !strings.Contains(rows[0].Parameter, "снег") {
		t.Fatalf("rows=%+v err=%v", rows, e)
	}
	for _, h := range reportHeader(s) {
		if strings.Contains(h, "район") || strings.Contains(h, "не задан") {
			t.Fatalf("empty district printed: %q", h)
		}
	}
	for _, ext := range []string{"xlsx", "docx"} {
		path := filepath.Join(t.TempDir(), "site."+ext)
		if ext == "xlsx" {
			e = ExportSiteExcel(s, path)
		} else {
			e = ExportSiteWord(s, path)
		}
		if e != nil {
			t.Fatal(e)
		}
		part := "word/document.xml"
		if ext == "xlsx" {
			part = "xl/worksheets/sheet1.xml"
		}
		body := zipPart(t, path, part)
		for _, word := range []string{"Гололёд", "не установлен", "не задан", "Муниципальный район:"} {
			if strings.Contains(body, word) {
				t.Fatalf("unexpected %q in %s", word, ext)
			}
		}
		if !strings.Contains(body, "Дефановка") || !strings.Contains(body, "кПа") {
			t.Fatalf("missing values in %s", ext)
		}
	}
}
