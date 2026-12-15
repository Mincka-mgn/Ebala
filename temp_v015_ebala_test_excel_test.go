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

func TestTransportReportsV015DeferredExcel(t *testing.T) {
	c, e := loadTempCatalog(filepath.Join("Catalog", "temporary_loads.json"))
	if e != nil {
		t.Fatal(e)
	}
	var r TempReport
	r.Version = 1
	seen := map[string]bool{}
	for _, e := range c.Records {
		if e.Group == "СП 35 · транспорт" {
			s := tempSectionFromEntry(e)
			k := transportKind(s)
			if !seen[k] && k != "" {
				seen[k] = true
				r.Sections = append(r.Sections, s)
			}
		}
	}
	dir := t.TempDir()
	doc := filepath.Join(dir, "transport.docx")
	xls := filepath.Join(dir, "transport.xlsx")
	if e := exportTempWord(r, doc); e != nil {
		t.Fatal(e)
	}
	if e := exportTempExcel(r, xls); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{doc, xls} {
		z, e := zip.OpenReader(p)
		if e != nil {
			t.Fatal(e)
		}
		figures := 0
		for _, f := range z.File {
			if strings.Contains(f.Name, "/media/") {
				figures++
			}
		}
		z.Close()
		if p == doc && figures < 4 {
			t.Fatalf("expected four Word figures in %s, got %d", p, figures)
		}
		if p == xls {
			parts := excel051Parts(t, p)
			if !strings.Contains(parts["xl/workbook.xml"], "Транспорт - исходные") || !strings.Contains(parts["xl/workbook.xml"], "Транспорт - расчёт") {
				t.Fatal("Excel missing independent transport formula sheets")
			}
		}
		if s, _ := os.Stat(p); s.Size() < 3000 {
			t.Fatal("undersized", p)
		}
	}
}
