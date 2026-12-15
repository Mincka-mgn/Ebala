//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProjectSummaryAndExports017DeferredExcel(t *testing.T) {
	p := Project{Version: 1, Site: Site{Region: "Тестовая область", Place: "Контрольный город", SnowZone: "II", SnowGround: 1.0}, Weight: &WeightCalc{Rows: []WeightRow{{Name: "Монолитная плита", Kind: "direct", GNorm: 300, Gamma: 1.1}}}}
	wr := projectWeightLines(p)
	if len(wr) != 1 || wr[0].Norm <= 0 || wr[0].Design <= wr[0].Norm {
		t.Fatalf("weight rows: %+v", wr)
	}
	lines := projectSiteLines(p.Site, p)
	if len(lines) == 0 {
		t.Fatal("missing site details")
	}
	r := TempReport{Version: 1, Project: "Контрольный объект", SiteLines: lines, WeightRows: wr}
	dir := t.TempDir()
	doc := filepath.Join(dir, "report.docx")
	sheet := filepath.Join(dir, "report.xlsx")
	if e := exportTempWord(r, doc); e != nil {
		t.Fatal(e)
	}
	if e := exportTempExcel(r, sheet); e != nil {
		t.Fatal(e)
	}
	for _, v := range []struct{ path, name string }{{doc, "word/document.xml"}, {sheet, "xl/worksheets/sheet1.xml"}} {
		s := readZipText(t, v.path, v.name)
		for _, value := range []string{"Тестовая область", "Монолитная плита"} {
			if !strings.Contains(s, value) {
				t.Errorf("%s missing %s", v.path, value)
			}
		}
	}
	if _, e := os.Stat(doc); e != nil {
		t.Fatal(e)
	}
}
