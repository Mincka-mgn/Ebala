//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test039WordExcelAndDiagramIntegrationDeferredExcel(t *testing.T) {
	s := test039Inputs("round_wire", 10)
	s.HeightEnd = 60
	s.HeightStep = 10
	s.Wind.PulseVerified = true
	s.Wind.PulseRatio = .32
	s.Wind.PulseSource = "Ветровой расчёт №123"
	s.Wind.DragSource = "Приложение В, проектный расчёт №123"
	out, e := IceCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	plot, e := iceFigure(out)
	if e != nil || len(plot) < 1000 {
		t.Fatalf("diagram %v", e)
	}
	for _, needle := range []string{"$B$41", "$B$42", "$B$43", "Гололёд табл.12.3", "Ветер табл.11.1", "J5"} {
		if !strings.Contains(iceExcelCalcData(out), needle) {
			t.Errorf("missing excel formula %q", needle)
		}
	}
	dir := t.TempDir()
	doc := filepath.Join(dir, "Гололёд.docx")
	book := filepath.Join(dir, "Гололёд.xlsx")
	if e = ExportIceWord(out, doc); e != nil {
		t.Fatal(e)
	}
	if e = ExportIceExcel(out, book); e != nil {
		t.Fatal(e)
	}
	for _, path := range []string{doc, book} {
		z, e := zip.OpenReader(path)
		if e != nil {
			t.Fatal(e)
		}
		files := make(map[string]bool)
		for _, f := range z.File {
			files[f.Name] = true
		}
		if !files["[Content_Types].xml"] {
			t.Errorf("missing OOXML content type in %s", path)
		}
		if len(files) < 5 {
			t.Errorf("too few file parts %s: %d", path, len(files))
		}
		z.Close()
	}
	if dest := os.Getenv("EBALA_QA_OUT"); dest != "" {
		os.MkdirAll(dest, 0755)
		for _, x := range []struct{ from, to string }{{doc, "ice_wind.docx"}, {book, "ice_wind.xlsx"}} {
			data, _ := os.ReadFile(x.from)
			os.WriteFile(filepath.Join(dest, x.to), data, 0644)
		}
		v, _ := json.MarshalIndent(out, "", "  ")
		os.WriteFile(filepath.Join(dest, "ice_wind.json"), v, 0644)
		os.WriteFile(filepath.Join(dest, "ice_wind.png"), plot, 0644)
	}
}

func Test039SpecialDensityAndCoatedAerodynamicsDeferredExcel(t *testing.T) {
	s := test039Inputs("round_wire", 50)
	s.DensityKgM3 = 850
	s.StudyReference = "Акт лабораторного исследования плотности льда, испытание №5"
	s.Wind.DragIced = 1.6
	out, e := IceCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	p := out.Points[0]
	original := test039Inputs("round_wire", 50)
	base, e := IceCompute(original)
	if e != nil {
		t.Fatal(e)
	}
	near039(t, "special documented density", p.Norm, base.Points[0].Norm*850/900)
	near039(t, "special coated c", p.WindNorm, base.Points[0].WindNorm*1.6/1.2)
	if !strings.Contains(iceExcelCalcData(out), "$B$46") {
		t.Fatal("coated drag coefficient is not in Excel formulas")
	}
	s.StudyReference = ""
	if _, e := IceCompute(s); e == nil {
		t.Fatal("undocumented modified density was accepted")
	}
}
