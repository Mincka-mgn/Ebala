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

func TestCraneAuditExcel023(t *testing.T) {
	spans := []float64{9000, 12000, 7000}
	pts := []CranePoint{{XMM: 4000, PKN: 60, Crane: "Кран A"}, {XMM: 8500, PKN: 70, Crane: "Кран A"}, {XMM: 13500, PKN: 90, Crane: "Кран Б"}, {XMM: 22300, PKN: 80, Crane: "Кран Б"}}
	state, err := solveCraneBeam(spans, pts, []float64{4500.0 / 1000})
	if err != nil {
		t.Fatal(err)
	}
	r := CranePlacementResult{SpansMM: spans, Cases: []CranePlacementCase{{Name: "М+ в середине пролёта 1", SectionMM: 4500, Units: "кН·м", Value: state.moments[0], Points: pts}, {Name: "Q справа от опоры 2 (+)", SectionMM: 9000, Units: "кН", Value: state.shearRight[1], Points: pts}}}
	file := filepath.Join(t.TempDir(), "audit.xlsx")
	if err := exportCranePlacementExcel(r, file); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	hasBeam := false
	hasFormulas := false
	hasSum := false
	for _, p := range z.File {
		if strings.HasSuffix(p.Name, ".xml") || strings.HasSuffix(p.Name, ".rels") {
			rd, e := p.Open()
			if e != nil {
				t.Fatal(e)
			}
			data := make([]byte, p.UncompressedSize64)
			n, e := rd.Read(data)
			_ = e
			rd.Close()
			data = data[:n]
			if xml.Unmarshal(data, new(interface{})) != nil { // Validate using stream parser below instead for generic XML.
			}
			d := xml.NewDecoder(strings.NewReader(string(data)))
			for {
				_, e := d.Token()
				if e != nil {
					if e.Error() != "EOF" {
						t.Fatalf("invalid xml %s %v", p.Name, e)
					}
					break
				}
			}
			if p.Name == "xl/worksheets/sheet3.xml" && strings.Contains(string(data), "Lлев") {
				hasBeam = true
			}
			if p.Name == "xl/worksheets/sheet2.xml" && strings.Contains(string(data), "INDEX(") && strings.Contains(string(data), "Балка") {
				hasFormulas = true
			}
			if p.Name == "xl/worksheets/sheet1.xml" && strings.Contains(string(data), "SUMIF(") {
				hasSum = true
			}
		}
	}
	if !hasBeam || !hasFormulas || !hasSum {
		t.Fatalf("missing audit beam=%v formulas=%v sum=%v", hasBeam, hasFormulas, hasSum)
	}
	if stat, e := os.Stat(file); e != nil || stat.Size() < 3000 {
		t.Fatalf("invalid export %v %v", stat, e)
	}
}
