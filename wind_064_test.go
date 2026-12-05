package main

import (
	"archive/zip"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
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
	defer wind696Acceptance(t)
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
			if strings.Contains(word, "одинаковых участков") || !strings.Contains(word, "Ширина одного участка") {
				t.Fatal("Заголовок зоны F нарушает заданный формат")
			}
			_ = fmt.Sprint
			_, _ = os.Stat(d)
		})
	}
}

// Existing acceptance function is extended by this helper; no extra test
// registry entries. Every exported ordinate is compared to the saved core.
func wind696Acceptance(t *testing.T) {
	windTestData(t)
	dir := t.TempDir()
	if d := os.Getenv("EBALA_QA_0696"); d != "" {
		dir = d
		if e := os.MkdirAll(dir, 0755); e != nil {
			t.Fatal(e)
		}
	}
	type sample struct {
		name     string
		input    WindInput
		variants bool
	}
	samples := []sample{}
	for _, beta := range []float64{0, 5, 20, 37.5, 60} {
		for _, pulse := range []string{"mean", "nonresonant"} {
			in := testRoofCaseBase(beta)
			in.PulseMode = pulse
			if beta == 5 {
				in.Height = 8
				in.Terrain = "A"
			}
			if beta == 37.5 {
				in.Height = 42
				in.Terrain = "C"
			}
			if beta == 60 {
				in.Height = 60
				in.Terrain = "B"
			}
			samples = append(samples, sample{fmt.Sprintf("building_%g_%s", beta, pulse), in, true})
		}
	}
	for _, pulse := range []string{"mean", "nonresonant"} {
		in := windDefaultInput("III")
		in.Geometry = "free_wall"
		in.Height = 5
		in.Rho = 40
		in.Depth = 0
		in.PulseMode = pulse
		samples = append(samples, sample{"wall_" + pulse, in, true})
	}
	in := windDefaultInput("III")
	in.ManualW0 = true
	in.W0KPa = .51
	in.Terrain = "B"
	in.Height = 25
	in.Rho = 10
	in.Depth = 20
	in.RoofRise = 10 * math.Tan(20*math.Pi/180) / 2
	in.DisplayUnit = "kgf"
	in.PulseMode = "nonresonant"
	samples = append(samples, sample{"building_manual_kgf", in, true})
	in = windDefaultInput("III")
	in.Height = 20
	in.Depth = 30
	in.Z = 20
	in.Rho = 10
	in.Chi = 20
	in.PulseMode = "nonresonant"
	in.KMode = "formula"
	samples = append(samples, sample{"legacy_formula", in, false})
	in = windDefaultInput("III")
	in.Height = 20
	in.Depth = 30
	in.Z = 20
	in.Rho = 10
	in.Chi = 20
	in.PulseMode = "nonresonant"
	samples = append(samples, sample{"legacy_point", in, false})
	var combined TempReport
	combined.Version = 1
	tables := regexp.MustCompile("(?s)<w:tbl>.*?</w:tbl>")
	resultTables := func(doc string) []string {
		var out []string
		for _, s := range tables.FindAllString(doc, -1) {
			if strings.Contains(s, "Отметка, м") && strings.Contains(s, "Итого расчётная") {
				out = append(out, s)
			}
		}
		return out
	}
	for _, tc := range samples {
		t.Run(tc.name, func(t *testing.T) {
			var c WindCalculation
			var e error
			if tc.variants {
				c, e = CalculateWindVariants(tc.input)
			} else {
				c, e = CalculateWind(tc.input)
			}
			if e != nil {
				t.Fatal(e)
			}
			before, _ := json.Marshal(c)
			rpt := TempReport{Version: 1, Winds: []WindCalculation{c}, WindTitles: []string{"Ветровое давление"}}
			var short, full map[string]string
			for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
				name := tc.name + "_full.docx"
				if mode == wordReportBrief {
					name = tc.name + "_brief.docx"
				}
				p := filepath.Join(dir, name)
				if e = exportTempWordMode(rpt, p, mode); e != nil {
					t.Fatal(e)
				}
				m := wind064ReadZip(t, p)
				doc := m["word/document.xml"]
				dec := xml.NewDecoder(strings.NewReader(doc))
				for {
					_, err := dec.Token()
					if err != nil {
						if err.Error() != "EOF" {
							t.Fatal(err)
						}
						break
					}
				}
				if strings.Contains(doc, "введено вручную") || strings.Contains(doc, "SNOW68_") {
					t.Fatal("internal text in report")
				}
				if mode == wordReportBrief {
					short = m
					if strings.Contains(doc, "<m:oMath>") || strings.Contains(doc, "Методика расчёта") {
						t.Fatal("method in brief")
					}
				} else {
					full = m
					if !strings.Contains(doc, "<m:oMath>") || !strings.Contains(doc, "Методика расчёта") {
						t.Fatal("missing full derivation")
					}
				}
			}
			sd, fd := short["word/document.xml"], full["word/document.xml"]
			if !reflect.DeepEqual(resultTables(sd), resultTables(fd)) {
				t.Fatal("different numerical result tables")
			}
			for k, v := range short {
				if strings.HasPrefix(k, "word/media/") && full[k] != v {
					t.Fatal("different diagrams", k)
				}
			}
			var zs []WindCalculation
			if len(c.Variants) == 0 {
				zs = append(zs, c)
			} else {
				for _, v := range c.Variants {
					for _, z := range v.Zones {
						if z.Surface != "roof" {
							zs = append(zs, z.Calculation)
						}
					}
					for _, z := range v.Zones {
						if z.Surface == "roof" {
							zs = append(zs, z.Calculation)
						}
					}
				}
			}
			rt := resultTables(fd)
			if len(rt) != len(zs) {
				t.Fatalf("zone tables %d/%d", len(rt), len(zs))
			}
			for k, z := range zs {
				points := wind696Points(z)
				_, fac, prec := wind696Unit(z.Input)
				for _, p := range points {
					r := p.Result
					for _, v := range []float64{r.MeanPa, r.PulsePa, r.NormPa, r.DesignPa} {
						if !strings.Contains(rt[k], ">"+windWordFmt(v*fac, prec)+"</w:t>") {
							t.Fatal("ordinate missing", k, v)
						}
					}
					if math.Abs(r.MeanPa+r.PulsePa-r.NormPa) > 1e-7 || math.Abs(r.DesignPa-r.NormPa*z.Input.Gamma) > 1e-7 {
						t.Fatal("incorrect saved pressure sum")
					}
				}
			}
			if tc.input.PulseMode == "mean" && strings.Contains(fd, "11.6 для определения ν") {
				t.Fatal("correlation in mean-only calculation")
			}
			if tc.input.Geometry == "free_wall" && strings.Contains(fd, "План здания") {
				t.Fatal("wrong wall caption")
			}
			after, _ := json.Marshal(c)
			if string(before) != string(after) {
				t.Fatal("export modified calculation")
			}
			if tc.name == "building_20_nonresonant" || tc.name == "wall_mean" {
				combined.Winds = append(combined.Winds, c)
				combined.WindTitles = append(combined.WindTitles, tc.name)
			}
			if os.Getenv("EBALA_QA_0696") != "" {
				if e = os.WriteFile(filepath.Join(dir, tc.name+".json"), before, 0644); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
	for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
		name := "combined_full.docx"
		if mode == wordReportBrief {
			name = "combined_brief.docx"
		}
		if e := exportTempWordMode(combined, filepath.Join(dir, name), mode); e != nil {
			t.Fatal(e)
		}
	}
}
