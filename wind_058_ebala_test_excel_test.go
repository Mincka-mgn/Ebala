//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWind058ExcelProfileIsFormulaDriven(t *testing.T) {
	windTestData(t)
	in := windDefaultInput("III")
	in.Height = 60
	in.Depth = 20
	in.Rho = 25
	in.Chi = 60
	c, err := CalculateWindProfile(in)
	if err != nil {
		t.Fatal(err)
	}
	c.Input.DisplayUnit = "kgf"
	dir := t.TempDir()
	p := filepath.Join(dir, "wind058.xlsx")
	if err = exportTempExcel(TempReport{Version: 1, Winds: []WindCalculation{c}}, p); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(p)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	foundEpure, foundLinkedHeight, foundUnit := false, false, false
	for _, f := range z.File {
		if !strings.HasSuffix(f.Name, ".xml") {
			continue
		}
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		blob, e := io.ReadAll(r)
		r.Close()
		if e != nil {
			t.Fatal(e)
		}
		if strings.Contains(string(blob), "#REF!") {
			t.Fatalf("broken Excel reference in %s", f.Name)
		}
		if strings.HasPrefix(f.Name, "xl/worksheets/") && bytes.Contains(blob, []byte("Ветер Исходные 1")) && bytes.Contains(blob, []byte("Ветер Расчёт 1")) && bytes.Contains(blob, []byte("11.2")) {
			foundEpure = true
			foundLinkedHeight = bytes.Contains(blob, []byte("$B$8"))
			foundUnit = bytes.Contains(blob, []byte("$B$21"))
		}
		dec := xml.NewDecoder(bytes.NewReader(blob))
		for {
			if _, e := dec.Token(); e != nil {
				if e != io.EOF {
					t.Fatalf("bad XML %s: %v", f.Name, e)
				}
				break
			}
		}
	}
	if !foundEpure || !foundLinkedHeight || !foundUnit {
		t.Fatalf("epure missing links: %v %v %v", foundEpure, foundLinkedHeight, foundUnit)
	}
	// XLSX remains self-contained and does not require a separate file for tables.
	if st, e := os.Stat(p); e != nil || st.Size() == 0 {
		t.Fatal("empty Excel")
	}
}

func TestWind058SavedProfileAndExportsDeferredExcel(t *testing.T) {
	windTestData(t)
	in := windDefaultInput("VII")
	in.Height = 36
	in.Depth = 12
	in.Rho = 18
	in.Chi = 36
	in.DisplayUnit = "kgf"
	c, e := CalculateWindProfile(in)
	if e != nil {
		t.Fatal(e)
	}
	project := initialProject()
	id := project.putWindCalc(0, c)
	dir := t.TempDir()
	if specified := os.Getenv("EBALA_WIND_QA_OUT"); specified != "" {
		dir = specified
		if e := os.MkdirAll(dir, 0755); e != nil {
			t.Fatal(e)
		}
	}
	path := filepath.Join(dir, "wind058_project.json")
	if e := project.Save(path); e != nil {
		t.Fatal(e)
	}
	back, e := LoadProject(path)
	if e != nil {
		t.Fatal(e)
	}
	if len(back.SavedBlocks) != 1 || back.SavedBlocks[0].ID != id || back.SavedBlocks[0].WindCalc == nil {
		t.Fatal("saved wind block lost")
	}
	restored := back.SavedBlocks[0].WindCalc
	if len(restored.Profile) != len(c.Profile) {
		t.Fatalf("profile length %d vs %d", len(restored.Profile), len(c.Profile))
	}
	for j := range restored.Profile {
		windNear(t, "restored profile point", restored.Profile[j].Result.DesignPa, c.Profile[j].Result.DesignPa)
	}
	report := TempReport{Version: 1, Winds: []WindCalculation{*restored}, WindTitles: []string{"Фасад: контрольная эпюра"}}
	if e := exportTempWord(report, filepath.Join(dir, "wind058_profile.docx")); e != nil {
		t.Fatal(e)
	}
	if e := exportTempExcel(report, filepath.Join(dir, "wind058_profile.xlsx")); e != nil {
		t.Fatal(e)
	}
	word, e := zip.OpenReader(filepath.Join(dir, "wind058_profile.docx"))
	if e != nil {
		t.Fatal(e)
	}
	defer word.Close()
	foundCorrectTitle := false
	for _, f := range word.File {
		if f.Name != "word/document.xml" {
			continue
		}
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		data, e := io.ReadAll(r)
		r.Close()
		if e != nil {
			t.Fatal(e)
		}
		foundCorrectTitle = bytes.Contains(data, []byte("РАСЧЁТ ВЕТРОВЫХ НАГРУЗОК")) && !bytes.Contains(data, []byte("ВРЕМЕННЫЕ И ТРАНСПОРТНЫЕ НАГРУЗКИ"))
	}
	if !foundCorrectTitle {
		t.Fatal("В Word некорректный заголовок отдельного ветрового расчёта")
	}
}
