package main

import (
	"html"
	"regexp"
	"strings"
	"testing"
)

func audit06910Formulas(s string) []string {
	re := regexp.MustCompile("(?s)<m:oMath>.*?</m:oMath>")
	tags := regexp.MustCompile("<[^>]+>")
	var out []string
	for _, f := range re.FindAllString(s, -1) {
		out = append(out, html.UnescapeString(tags.ReplaceAllString(f, "")))
	}
	return out
}
func Test06910ReportGeometry(t *testing.T) {
	windTestData(t)
	for _, tc := range []struct {
		height, rise float64
		want         string
	}{{8, 0, "а)."}, {20, 2, "б)."}, {50, 3, "в)."}} {
		i := windDefaultInput("III")
		i.Height = tc.height
		i.RoofRise = tc.rise
		i.Rho = 12
		i.Depth = 30
		i.PulseMode = "nonresonant"
		c, e := CalculateWindVariants(i)
		if e != nil {
			t.Fatal(e)
		}
		full := windWordAppend(c, "Ветер")
		if !strings.Contains(full, "перечисление "+tc.want) || !strings.Contains(full, "cₑ") || strings.Contains(full, "12 &lt; 20 ≤ 24") {
			t.Fatal("height or aerodynamic notation", tc.height)
		}
		if tc.rise == 0 && !strings.Contains(full, "Высота от земли до плоского покрытия") {
			t.Fatal("flat roof height")
		}
		if tc.rise > 0 && (!strings.Contains(full, "Высота от земли до конька") || !strings.Contains(full, "Высота карниза")) {
			t.Fatal("gable height")
		}
		for _, v := range c.Variants {
			formulas := audit06910Formulas(wind06910ZoneGeometry(c.Input, v))
			joined := strings.Join(formulas, "\n")
			for _, z := range v.Zones {
				if z.Surface == "roof" {
					if len(z.Rectangles) == 0 {
						t.Fatal("zero rectangle")
					}
					if !strings.Contains(joined, "b"+z.Code+"=") || !strings.Contains(joined, "d"+z.Code+"=") {
						t.Fatal("missing roof zone", v.ID, z.Code)
					}
				} else if !strings.Contains(joined, "l"+z.Code+"=") {
					t.Fatal("missing wall zone", v.ID, z.Code)
				}
			}
			for _, code := range []string{"A", "B", "C"} {
				present := false
				for _, z := range v.Zones {
					if z.Surface != "roof" && z.Code == code {
						present = true
					}
				}
				if !present && strings.Contains(joined, "l"+code+"=") {
					t.Fatal("fictitious zone", v.ID, code)
				}
			}
		}
	}
	i := windDefaultInput("III")
	i.Geometry = "free_wall"
	i.Height = 5
	i.Rho = 40
	i.PulseMode = "nonresonant"
	c, e := CalculateWindVariants(i)
	if e != nil {
		t.Fatal(e)
	}
	doc := windWordAppend(c, "Стена")
	if !strings.Contains(doc, "Аэродинамический коэффициент cₓ") || !strings.Contains(doc, "c = cₓ") {
		t.Fatal("wall coefficient")
	}
}
func Test06910SnowHeightLabels(t *testing.T) {
	for _, tc := range []struct{ shape, symbol, want string }{
		{"flat", "H", "Высота от земли до плоского покрытия H, м"},
		{"flat", "H₁", "Высота от земли до плоского покрытия H₁, м"},
		{"mono", "H₂", "Высота от земли до верхней кромки односкатного покрытия H₂, м"},
		{"gable", "H", "Высота до конька H, м"},
	} {
		got := snow06910HeightLabel(tc.shape, tc.symbol)
		if got != tc.want {
			t.Fatal(got, tc.want)
		}
		table := snow693GeometryTable("", tc.shape, [][]string{{got, "12"}}, false)
		if !strings.Contains(table, ">"+tc.symbol+"</w:t>") {
			t.Fatal("height symbol not in table", tc.symbol)
		}
	}
}
