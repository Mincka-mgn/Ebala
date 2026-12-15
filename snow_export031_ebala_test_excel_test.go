//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"archive/zip"
	"encoding/xml"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnow031SVGAndExcelLinksDeferredExcel(t *testing.T) {
	for _, shape := range []string{"mono", "gable", "vault", "skylight", "step", "cone", "dome"} {
		s := defaultSnowCalc()
		s.Shape = shape
		_, e := snowRoofImage(s)
		if e != nil {
			t.Fatalf("%s: %v", shape, e)
		}
	}
	s := sampleSnow("skylight")
	s.JanuarySet = true
	s.JanuaryTemp = -12
	calc, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	file := filepath.Join(t.TempDir(), "x.xlsx")
	if e := ExportSnowExcel(calc, file); e != nil {
		t.Fatal(e)
	}
	z, e := zip.OpenReader(file)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, ".xml") || strings.HasSuffix(f.Name, ".rels") {
			r, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			decoder := xml.NewDecoder(r)
			for {
				_, e := decoder.Token()
				if e == io.EOF {
					break
				}
				if e != nil {
					t.Fatalf("invalid %s: %v", f.Name, e)
				}
			}
			r.Close()
		}
	}
}
