//go:build ebala_test_artifacts

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"archive/zip"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test041MultipleSnowAndIceExports(t *testing.T) {
	if os.Getenv("EBALA_QA_OUT") == "" {
		t.Skip("run via EBALA_QA_OUT")
	}
	snow := defaultSnowCalc()
	snow.Shape = "gable"
	snow.Span = 18
	snow.Ground = 2
	snow.Angle = 30
	snow.JanuarySet = true
	snow.JanuaryTemp = -10
	x, err := SnowCompute(snow)
	if err != nil {
		t.Fatal(err)
	}
	ice, err := IceCompute(IceLoadCalc{Region: "III", BaseMM: 10, Shape: "round", DiameterMM: 20, HeightStart: 10, HeightEnd: 70, HeightStep: 10, HighZone: "ordinary"})
	if err != nil {
		t.Fatal(err)
	}
	r := TempReport{Version: 1, Snows: []SnowCalc{x, x}, Ices: []IceLoadCalc{ice, ice}}
	dir := os.Getenv("EBALA_QA_OUT")
	if err = os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"docx", "xlsx"} {
		path := filepath.Join(dir, "Ebala_041_multi."+kind)
		if kind == "docx" {
			err = exportTempWord(r, path)
		} else {
			err = exportTempExcel(r, path)
		}
		if err != nil {
			t.Fatal(err)
		}
		z, e := zip.OpenReader(path)
		if e != nil {
			t.Fatal(e)
		}
		for _, f := range z.File {
			if !(strings.HasSuffix(f.Name, ".xml") || strings.HasSuffix(f.Name, ".rels")) {
				continue
			}
			rc, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			b, e := io.ReadAll(rc)
			rc.Close()
			if e != nil {
				t.Fatal(e)
			}
			var data interface{}
			if e = xml.Unmarshal(b, &data); e != nil {
				t.Fatalf("invalid XML in %s: %v", f.Name, e)
			}
		}
		z.Close()
	}
}
