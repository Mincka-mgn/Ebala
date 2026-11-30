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

func Test040ExcelNativeChartAndFormulaReferencesDeferredExcel(t *testing.T) {
	for _, shape := range []string{"round_wire", "surface_small"} {
		s := defaultIceLoad()
		s.Region = "III"
		s.BaseMM = 10
		s.Shape = shape
		s.DiameterMM = 70
		s.HeightStart = 5
		s.HeightEnd = 300
		s.HeightStep = 25
		s.Wind = IceWindInput{Enabled: true, Zone: "III", Terrain: "A", Drag: 1.2}
		if shape == "surface_small" {
			s.DiameterMM = 0
		}
		out, err := IceCompute(s)
		if err != nil {
			t.Fatal(err)
		}
		tmp := filepath.Join(t.TempDir(), shape+".xlsx")
		if err := ExportIceExcel(out, tmp); err != nil {
			t.Fatal(err)
		}
		z, err := zip.OpenReader(tmp)
		if err != nil {
			t.Fatal(err)
		}
		var chart, inputs, calc, muTable string
		for _, f := range z.File {
			r, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			b := make([]byte, f.UncompressedSize64)
			n, _ := r.Read(b)
			r.Close()
			if n != len(b) { // zip reader can return partial reads
				r, e = f.Open()
				if e != nil {
					t.Fatal(e)
				}
				data := make([]byte, 0, int(f.UncompressedSize64))
				buf := make([]byte, 4096)
				for {
					k, x := r.Read(buf)
					data = append(data, buf[:k]...)
					if x != nil {
						break
					}
				}
				r.Close()
				b = data
			}
			if strings.HasSuffix(f.Name, ".xml") || strings.HasSuffix(f.Name, ".rels") {
				var target interface{}
				if e := xml.Unmarshal(b, &target); e != nil { // XML input is structurally checked below by strict decoder instead
					dec := xml.NewDecoder(strings.NewReader(string(b)))
					for {
						_, z := dec.Token()
						if z != nil {
							if z.Error() != "EOF" {
								t.Fatalf("bad XML in %s: %s", f.Name, z)
							}
							break
						}
					}
				}
			}
			if strings.HasPrefix(f.Name, "xl/charts/chart") {
				chart = string(b)
			}
			if strings.HasPrefix(f.Name, "xl/worksheets/") {
				x := string(b)
				if strings.Contains(x, "Диаметр элемента без гололёда") {
					inputs = x
				}
				if strings.Contains(x, "Гололёд нормативный") {
					calc = x
				}
				if strings.Contains(x, "таблица 12.4") {
					muTable = x
				}
			}
		}
		z.Close()
		if !strings.Contains(chart, "<c:scatterChart>") || !strings.Contains(chart, "Гололёд - расчёт") {
			t.Fatal("No editable XY chart linked to calculation cells")
		}
		if strings.Contains(inputs, "мм / μ1") || !strings.Contains(inputs, "Диаметр элемента без гололёда") {
			t.Fatal("Unexplained diameter table")
		}
		if !strings.Contains(calc, "Гололёд - исходные") || !strings.Contains(calc, "Гололёд нормативный") {
			t.Fatal("Calculation formula references or headings missing")
		}
		if shape == "round_wire" {
			if !strings.Contains(muTable, "IF(A12&lt;=") || !strings.Contains(calc, "Гололёд табл.12.4") {
				t.Fatal("Mu1 interpolation must refer to live normative table 12.4")
			}
			for _, p := range out.Points {
				if p.Mu1 != .6 {
					t.Fatalf("d=70 should be 0.6, got %g", p.Mu1)
				}
			}
		}
	}
}

func Test040CombinedSnowIceExport(t *testing.T) {
	snow := defaultSnowCalc()
	snow.Shape = "gable"
	snow.Region = "III"
	snow.Ground = 1.5
	s, err := SnowCompute(snow)
	if err != nil {
		t.Fatal(err)
	}
	ice := defaultIceLoad()
	ice.Region = "III"
	ice.BaseMM = 10
	ice.Shape = "round_wire"
	ice.HeightStart = 5
	ice.HeightEnd = 80
	ice.Wind = IceWindInput{Enabled: true, Zone: "III", Terrain: "A", Drag: 1.2}
	i, err := IceCompute(ice)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "combined.xlsx")
	if err := exportTempExcel(TempReport{Version: 1, Snow: &s, Ice: &i}, path); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	seen := map[string]bool{}
	for _, f := range z.File {
		if seen[f.Name] {
			t.Fatalf("duplicate zip path %s", f.Name)
		}
		seen[f.Name] = true
	}
	chartCount := 0
	drawCount := 0
	for n := range seen {
		if strings.HasPrefix(n, "xl/charts/chart") {
			chartCount++
		}
		if strings.HasPrefix(n, "xl/drawings/drawing") && strings.HasSuffix(n, ".xml") {
			drawCount++
		}
	}
	// Native snow charts supplement the original ice chart; they replace static PNG epures.
	if chartCount < 1+len(s.Cases) || drawCount < chartCount {
		t.Fatalf("combined chart/drawings: chart %d, drawing %d", chartCount, drawCount)
	}
	if !seen["xl/workbook.xml"] || !seen["xl/_rels/workbook.xml.rels"] {
		t.Fatal("missing common workbook")
	}
	if dir := os.Getenv("EBALA040_QA_DIR"); dir != "" {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(filepath.Join(dir, "combined.xlsx"), b, 0644); e != nil {
			t.Fatal(e)
		}
	}
}
