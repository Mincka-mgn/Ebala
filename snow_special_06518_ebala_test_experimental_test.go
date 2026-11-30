//go:build ebala_test_experimental

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"encoding/json"
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func Test06518SpecialIntegrated(t *testing.T) {
	for _, shape := range []string{"superstructure", "snow_slide"} {
		s := defaultSnowCalc()
		s.Shape = shape
		s.Ground = 2
		s.B14 = &SnowB14Input{A: 6, B: 8, H: 2.5, H1: 1, S0: 2, Beta: 215, AdjacentParapet: true}
		s.Slide = &SnowSlideInput{S0: 2.4, Alpha: 8, Length: 6, Material: 0}
		v, e := SnowCompute(s)
		if e != nil {
			t.Fatal(e)
		}
		if len(v.Cases) != 1 {
			t.Fatal(len(v.Cases))
		}
		if shape == "superstructure" {
			r := v.B14Result
			normsNear(t, r.Diagonal, 10)
			normsNear(t, r.Width, 6)
			normsNear(t, r.Mu, 2)
			normsNear(t, v.B14.Beta, 35)
			if !r.AdditionalStep {
				t.Fatal("missing B.8 warning")
			}
			g := *v.B14
			p := snowB14Plan(g, *r)
			area := 0.
			for i, x := range p {
				y := p[(i+1)%len(p)]
				area += x.X*y.Y - y.X*x.Y
			}
			a := g.Beta * math.Pi / 180
			normsNear(t, area/2, g.A*g.B+2*r.Width*(g.A*math.Sin(a)+g.B*math.Cos(a)))
		} else {
			r := v.SlideResult
			normsNear(t, r.UsedAngle, 12)
			normsNear(t, r.Normative, .9*2.4*(math.Sin(math.Pi/15)-.02*math.Cos(math.Pi/15))*6)
			if len(v.Cases[0].Intervals) != 0 || v.Cases[0].PeakMu != 0 {
				t.Fatal("horizontal force represented as vertical pressure")
			}
		}
		raw, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		var restored SnowCalc
		if e = json.Unmarshal(raw, &restored); e != nil {
			t.Fatal(e)
		}
		if _, e = SnowCompute(restored); e != nil {
			t.Fatal(e)
		}
		for _, m := range []wordReportMode{wordReportBrief, wordReportFull} {
			p := filepath.Join(t.TempDir(), "special.docx")
			if e = ExportSnowWordMode(v, p, m); e != nil {
				t.Fatal(e)
			}
			xml := normsDocXML(t, p)
			required := []string{"S₀", "Исходные данные"}
			if shape == "superstructure" {
				required = append(required, "Вершины границы полосы", "ОБЯЗАТЕЛЬНО", "b₁", "кПа")
			} else {
				required = append(required, "Tн=", "Tр=", "кН/м", "12°")
			}
			for _, k := range required {
				if !strings.Contains(xml, k) {
					t.Fatal(shape, k)
				}
			}
		}
	}
	if _, e := snowSlideEvaluate(SnowSlideInput{S0: 2, Alpha: 20, Length: 5, Material: 10, Friction: .05}); e == nil {
		t.Fatal("source required")
	}
}
