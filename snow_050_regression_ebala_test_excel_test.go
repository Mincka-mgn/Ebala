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

func Test050SheetFormulasAndOrder(t *testing.T) {
	s, e := SnowCompute(snow050Sample())
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "snow050.xlsx")
	if e := ExportSnowExcel(s, path); e != nil {
		t.Fatal(e)
	}
	z, e := zip.OpenReader(path)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	parts := map[string]string{}
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, ".xml") && strings.HasPrefix(f.Name, "xl/") {
			r, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			b, e := io.ReadAll(r)
			r.Close()
			if e != nil {
				t.Fatal(e)
			}
			parts[f.Name] = string(b)
		}
	}
	wb := parts["xl/workbook.xml"]
	first := strings.Index(wb, "name=\"Исходные данные\"")
	last := strings.Index(wb, "name=\"Нагрузки\"")
	if first < 0 || last < first {
		t.Fatalf("sheet order: %s", wb[:min(1200, len(wb))])
	}
	fcount := 0
	seenGrid := false
	for name, xml := range parts {
		if !strings.Contains(name, "worksheets/") {
			continue
		}
		if strings.Contains(name, "snow") {
			if !strings.Contains(xml, "На этом листе") {
				t.Errorf("no A1 introduction in %s", name)
			}
			if strings.Contains(xml, "$I$2") {
				t.Errorf("misaddressed gamma factor in %s", name)
			}
			fcount += strings.Count(xml, "<f>")
			if strings.Contains(xml, "μ по формулам Excel") && strings.Contains(xml, "Геометрия Б.15а") && !strings.Contains(xml, "μ Go") {
				seenGrid = true
			}
		}
	}
	if fcount < 600 {
		t.Fatalf("too few Excel formulas: %d", fcount)
	}
	if !seenGrid {
		t.Fatal("no independent B15a calculation sheet")
	}
}
