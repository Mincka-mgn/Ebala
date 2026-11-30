package main

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWind064StructuralDampingReference(t *testing.T) {
	windTestData(t)
	db, err := getWindDB()
	if err != nil {
		t.Fatal(err)
	}
	table := db.Tables["11.5"]
	for code, ix := range map[string]int{"steel": 0, "mixed": 1, "rc": 2} {
		want, err := numberCell(table.Rows[ix][0])
		if err != nil {
			t.Fatal(err)
		}
		if got := windStructureDamping(code); got != want {
			t.Fatalf("%s: δ %v vs СП %v", code, got, want)
		}
	}
}

func wind064ReadZip(t *testing.T, p string) map[string]string {
	t.Helper()
	z, err := zip.OpenReader(p)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	m := make(map[string]string, len(z.File))
	for _, f := range z.File {
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		buf := make([]byte, f.UncompressedSize64)
		n := 0
		for n < len(buf) {
			c, e := r.Read(buf[n:])
			n += c
			if e != nil && n < len(buf) {
				t.Fatal(e)
			}
		}
		r.Close()
		m[f.Name] = string(buf)
	}
	return m
}

func TestWind064ReportAcceptance(t *testing.T) {
	windTestData(t)
	for _, pulse := range []string{"mean", "nonresonant"} {
		t.Run(pulse, func(t *testing.T) {
			in := testRoofCaseBase(20)
			in.PulseMode = pulse
			calc, err := CalculateWindVariants(in)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			rpt := TempReport{Version: 1, Winds: []WindCalculation{calc}, WindTitles: []string{"Испытательная кровля"}}
			d := filepath.Join(dir, "wind.docx")
			if err := exportTempWord(rpt, d); err != nil {
				t.Fatal(err)
			}
			word := wind064ReadZip(t, d)["word/document.xml"]
			if strings.Contains(word, "одинаковых участков") || !strings.Contains(word, "ширина одного участка") {
				t.Fatal("Заголовок зоны F нарушает заданный формат")
			}
			_ = fmt.Sprint
			_, _ = os.Stat(d)
		})
	}
}
