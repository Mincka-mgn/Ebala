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
	wind697CoreAcceptance(t)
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
	for _, beta := range []float64{0, 5, 14.6, 20, 30.4, 37.5, 60} {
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
			if strings.Contains(s, "Отметка, м") && (strings.Contains(s, "Суммарная расчётная") || strings.Contains(s, "Средняя расчётная")) {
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
			if strings.Count(fd, "Пример численной подстановки для одной строки таблицы результатов") != 1 {
				t.Fatal("missing or duplicate sample calculation")
			}
			for _, expr := range regexp.MustCompile("(?s)<m:oMath>.*?</m:oMath>").FindAllString(fd, -1) {
				if regexp.MustCompile("[(]11[.][0-9]+[)]").MatchString(expr) {
					t.Fatal("duplicate formula reference")
				}
			}
			for _, doc := range []string{sd, fd} {
				wantEpures := 0
				wantDiagrams := 0
				if c.Input.Geometry == "building" && len(c.Variants) > 0 {
					wantDiagrams++
				}
				if len(c.Variants) == 0 {
					wantEpures = 1
				} else {
					for _, v := range c.Variants {
						wantDiagrams++
						hasRoof := false
						for _, z := range v.Zones {
							if z.Surface == "roof" {
								hasRoof = true
							} else {
								wantEpures++
							}
						}
						if hasRoof {
							wantDiagrams++
						}
					}
				}
				if got := strings.Count(doc, "Эпюра ветровой нагрузки."); got != wantEpures {
					t.Fatalf("epures %d/%d", got, wantEpures)
				}
				if got := strings.Count(doc, "<w:drawing>"); got != wantEpures+wantDiagrams {
					t.Fatalf("figures %d/%d", got, wantEpures+wantDiagrams)
				}
				for _, caption := range regexp.MustCompile("Эпюра ветровой нагрузки[.][^<]+").FindAllStringIndex(doc, -1) {
					prefix := doc[:caption[0]]
					if strings.LastIndex(prefix, "</w:tbl>") < strings.LastIndex(prefix, "Эпюра ветровой нагрузки.") {
						t.Fatal("epure before table")
					}
				}
				if tc.input.PulseMode == "mean" && (strings.Contains(doc, "Пульсационная нормативная,") || strings.Contains(doc, "Суммарная расчётная,")) {
					t.Fatal("duplicate mean-only pressure columns")
				}
			}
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
					// Roof result tables are grouped by alternative, checked below.
				}
			}
			rt := resultTables(fd)
			var wallTables, roofTables []string
			for _, table := range rt {
				if strings.Contains(table, ">Зона</w:t>") {
					roofTables = append(roofTables, table)
				} else {
					wallTables = append(wallTables, table)
				}
			}
			if len(wallTables) != len(zs) {
				t.Fatalf("wall tables %d/%d", len(wallTables), len(zs))
			}
			roofIndex := 0
			for _, v := range c.Variants {
				seen := map[string]bool{}
				for _, z := range v.Zones {
					if z.Surface != "roof" || seen[z.Alternative] {
						continue
					}
					seen[z.Alternative] = true
					if roofIndex >= len(roofTables) {
						t.Fatal("missing roof table")
					}
					wind698CheckRoofTable(t, roofTables[roofIndex], v, z.Alternative)
					roofIndex++
				}
			}
			if roofIndex != len(roofTables) {
				t.Fatal("extra roof table")
			}
			for k, z := range zs {
				points := wind696Points(z)
				wind697CheckTable(t, wallTables[k], z)
				for _, p := range points {
					r := p.Result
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
func wind698CheckRoofTable(t *testing.T, table string, v WindVariant, alt string) {
	t.Helper()
	rows := regexp.MustCompile("(?s)<w:tr>.*?</w:tr>").FindAllString(table, -1)
	cell := regexp.MustCompile("(?s)<w:tc>.*?</w:tc>")
	tx := regexp.MustCompile("(?s)<w:t(?: [^>]*)?>(.*?)</w:t>")
	byZone := map[string][]string{}
	for _, r := range rows[1:] {
		c := cell.FindString(r)
		m := tx.FindStringSubmatch(c)
		if len(m) < 2 {
			t.Fatal("missing roof zone")
		}
		byZone[m[1]] = append(byZone[m[1]], strings.Replace(r, c, "", 1))
	}
	for _, z := range v.Zones {
		if z.Surface != "roof" || z.Alternative != alt {
			continue
		}
		wind697CheckTable(t, "<w:tr></w:tr>"+strings.Join(byZone[z.Code], ""), z.Calculation)
		delete(byZone, z.Code)
	}
	if len(byZone) != 0 {
		t.Fatal("unexpected roof zones")
	}
}
func wind697CheckTable(t *testing.T, xml string, c WindCalculation) {
	t.Helper()
	pts := wind696Points(c)
	_, fac, prec := wind696Unit(c.Input)
	vals := func(r WindResult) []float64 {
		if c.Input.PulseMode == "mean" {
			return []float64{r.MeanPa, r.DesignPa}
		}
		return []float64{r.MeanPa, r.PulsePa, r.NormPa, r.DesignPa}
	}
	rows := regexp.MustCompile("(?s)<w:tr>.*?</w:tr>").FindAllString(xml, -1)
	cells := regexp.MustCompile("(?s)<w:tc>.*?</w:tc>")
	tx := regexp.MustCompile("(?s)<w:t(?: [^>]*)?>(.*?)</w:t>")
	covered := make([]bool, len(pts))
	for _, r := range rows[1:] {
		var v []string
		for _, cell := range cells.FindAllString(r, -1) {
			m := tx.FindStringSubmatch(cell)
			if len(m) < 2 {
				t.Fatal("missing cell text")
			}
			v = append(v, m[1])
		}
		if len(v) != 1+len(vals(pts[0].Result)) {
			t.Fatal("incorrect columns", v)
		}
		interval := strings.Split(v[0], "–")
		a, b := -1, -1
		for j, p := range pts {
			if len(interval) == 1 {
				if !covered[j] && wind696Level(pts, j) == v[0] {
					a, b = j, j
					break
				}
			} else if wind696Number(p.Z) == interval[0] {
				match := true
				for k, q := range vals(p.Result) {
					if strings.Split(v[k+1], " → ")[0] != windWordFmt(q*fac, prec) {
						match = false
					}
				}
				if match {
					a = j
					break
				}
			}
		}
		if len(interval) == 2 && a >= 0 {
			for j := a + 1; j < len(pts); j++ {
				if wind696Number(pts[j].Z) != interval[1] {
					continue
				}
				match := true
				for k, q := range vals(pts[j].Result) {
					s := strings.Split(v[k+1], " → ")
					if s[len(s)-1] != windWordFmt(q*fac, prec) {
						match = false
					}
				}
				if match {
					b = j
					break
				}
			}
		}
		if a < 0 || b < a {
			t.Fatal("unmatched height interval", v)
		}
		va, vb := vals(pts[a].Result), vals(pts[b].Result)
		for k, q := range va {
			want := windWordFmt(q*fac, prec)
			if math.Abs(q-vb[k]) > 1e-10 {
				want += " → " + windWordFmt(vb[k]*fac, prec)
			}
			if v[k+1] != want {
				t.Fatal("wrong endpoint", v, want)
			}
		}
		for j := a; j <= b; j++ {
			if j > a && pts[j].Z-pts[j-1].Z < 1e-8 {
				t.Fatal("merged discontinuity")
			}
			f := 0.
			if b > a {
				f = (pts[j].Z - pts[a].Z) / (pts[b].Z - pts[a].Z)
			}
			for k, q := range vals(pts[j].Result) {
				if math.Abs(q-(va[k]+f*(vb[k]-va[k]))) > 1e-7 {
					t.Fatal("hidden nonlinear ordinate", j, k)
				}
			}
			covered[j] = true
		}
	}
	for j, q := range covered {
		if !q {
			t.Fatal("unrepresented ordinate", j, pts[j].Z)
		}
	}
}
func wind697CoreAcceptance(t *testing.T) {
	windTestData(t)
	db, e := getWindDB()
	if e != nil {
		t.Fatal(e)
	}
	for _, q := range []struct{ rho, chi, want float64 }{{.01, 20, 1}, {20, .01, 1}} {
		x, e := db.interpNu(q.rho, q.chi)
		if e != nil || x != q.want {
			t.Fatal("nu below table", x, e)
		}
	}
	tab := db.Tables["11.6"]
	xs, ys := tab.Arguments["rho_m"], tab.Arguments["chi_m"]
	x, e := db.interpNu(2*xs[len(xs)-1], 2*ys[len(ys)-1])
	if e != nil || math.Abs(x-tab.Values[len(xs)-1][len(ys)-1]) > 1e-12 {
		t.Fatal("nu above table", x, e)
	}
	for _, beta := range []float64{0, 14.6, 15, 15.4, 29.6, 30, 30.4, 31} {
		in := testRoofCaseBase(beta)
		in.PulseMode = "mean"
		c, e := CalculateWindVariants(in)
		if e != nil {
			t.Fatal(e)
		}
		if beta == 0 {
			wind697CheckFlatRoof(t, c)
		}
		extra := 0
		for _, v := range c.Variants {
			groups := map[string][]WindZoneCalculation{}
			for _, z := range v.Zones {
				if z.Surface == "roof" {
					groups[z.Alternative] = append(groups[z.Alternative], z)
					continue
				}
				end := in.Height
				if (v.ID == "RIDGE" && z.Code != "D" && z.Code != "E") || (v.ID == "CROSS" && (z.Code == "D" || z.Code == "E")) {
					end -= in.RoofRise
				}
				p := z.Calculation.Profile
				if math.Abs(p[len(p)-1].Z-end) > 1e-8 || z.Calculation.Input.Height != in.Height {
					t.Fatal("wall profile top", v.ID, z.Code)
				}
			}
			for _, g := range groups {
				area := 0.
				for _, z := range g {
					for _, r := range z.Rectangles {
						area += (r.X1 - r.X0) * (r.Y1 - r.Y0)
					}
				}
				if math.Abs(area-in.Rho*in.Depth) > 1e-8 {
					t.Fatal("incomplete case")
				}
				if g[0].Calculation.Input.RoofBoundaryDeg != nil {
					extra++
					a := *g[0].Calculation.Input.RoofBoundaryDeg
					if math.Abs(beta-a) > .5+1e-10 || math.Abs(g[0].Calculation.Input.RoofPitchDeg-beta) > 1e-8 {
						t.Fatal("boundary changed actual geometry")
					}
				}
			}
		}
		if (beta == 14.6 || beta == 30.4) && extra == 0 {
			t.Fatal("missing new sign case", beta)
		}
		if (beta == 0 || beta == 15 || beta == 30 || beta == 31) && extra != 0 {
			t.Fatal("unnecessary boundary case", beta)
		}
	}
}
