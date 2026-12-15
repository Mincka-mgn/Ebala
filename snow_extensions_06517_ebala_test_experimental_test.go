//go:build ebala_test_experimental

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func Test06517HangingBase(t *testing.T) {
	for _, b := range []float64{24, 23.999, 18, 12, 3, .1} {
		cases, e := snowHangingBaseCases(24, b)
		if e != nil {
			t.Fatal(e)
		}
		if len(cases) != 3 {
			t.Fatal(len(cases))
		}
		for i, c := range cases {
			x, total := 0., 0.
			peak := 0.
			for _, v := range c.Intervals {
				normsNear(t, v.X1, x)
				if v.X2 <= v.X1 {
					t.Fatal("empty interval")
				}
				x = v.X2
				total += (v.X2 - v.X1) * v.Mu
				peak = math.Max(peak, v.Mu)
			}
			normsNear(t, x, 24)
			normsNear(t, total, 24)
			want := 1.
			if i == 1 {
				want = 24 / b
			}
			if i >= 2 {
				want = 1.25 * 24 / b
			}
			normsNear(t, peak, want)
		}
		qaRoofMu(t, cases[2], 12-b/4, 1.25*24/b)
		qaRoofMu(t, cases[2], 12+b/4, .75*24/b)
	}
	for _, b := range []float64{0, -1, 24.01, math.NaN()} {
		if _, e := snowHangingBaseCases(24, b); e == nil {
			t.Fatal("invalid b", b)
		}
	}
}

func Test06517B14Local(t *testing.T) {
	// 3:4 aspect ratio, exact diagonal at each threshold.
	for _, v := range []struct{ d, cap float64 }{{1.499, 1}, {1.5, 1}, {1.501, 1.5}, {5, 1.5}, {5.001, 2}, {10, 2}, {10.001, 2.5}, {15, 2.5}} {
		r, e := snowB14Local(.6*v.d, .8*v.d, 20, 1, true)
		if e != nil {
			t.Fatal(v, e)
		}
		normsNear(t, r.Mu, v.cap)
		normsNear(t, r.Width, math.Min(16, 2*v.d))
		if r.AdditionalStep != (v.d > 5) {
			t.Fatal("additional B.8", v)
		}
	}
	for _, h := range []float64{.399, .4, .401, 1, 2, 2.001} {
		r, e := snowB14Local(3, 4, h, 2, true)
		if e != nil {
			t.Fatal(e)
		}
		if r.MayOmit != (h <= .4) || r.AdditionalStep {
			t.Fatal(h, r)
		}
		normsNear(t, r.Mu, math.Max(1, math.Min(1.5, h)))
	}
	r, e := snowB14Local(6, 8, 2, 2, true)
	if e != nil || r.AdditionalStep {
		t.Fatal(e, r)
	}
	r, e = snowB14Local(6, 8, 2.001, 2, true)
	if e != nil || !r.AdditionalStep {
		t.Fatal(e, r)
	}
	if _, e = snowB14Local(9.01, 12.01, 2, 1, false); e == nil {
		t.Fatal("outside B.14")
	}
}

func Test06517B14PlanStrip(t *testing.T) {
	for _, v := range []struct {
		x, y, beta float64
		want       bool
	}{
		{0, 0, 0, false}, {1, 1, 0, false}, {4, 0, 0, true}, {-4, 0, 0, true}, {5.01, 0, 0, false}, {4, 1.01, 0, false},
		{0, 4, 90, true}, {0, -4, 90, true}, {1.01, 4, 90, false}, {0, 5.01, 90, false},
		{2, 2, 45, true}, {-2, -2, 45, true}, {-2, 2, 45, false},
	} {
		if snowB14ZoneContains(2, 2, 4, v.beta, v.x, v.y) != v.want {
			t.Fatal(v)
		}
	}
}

func Test06517Slide(t *testing.T) {
	if len(snowSlideMaterials) != 10 {
		t.Fatal("table 10.3")
	}
	for _, m := range snowSlideMaterials {
		for _, alpha := range []float64{0, 11.999, 12, 12.001, 30, 45, 60, 89.9} {
			v, e := snowSlide104(2.4, alpha, m.Friction, 6)
			if e != nil {
				t.Fatal(m, alpha, e)
			}
			a := math.Max(12, alpha) * math.Pi / 180
			w := .9 * 2.4 * (math.Sin(a) - m.Friction*math.Cos(a)) * 6
			normsNear(t, v.UsedAngle, math.Max(12, alpha))
			normsNear(t, v.Normative, w)
			normsNear(t, v.Design, w*1.4)
		}
	}
	if _, e := snowSlide104(1, 0, .4, 5); e == nil {
		t.Fatal("unagreed negative formula")
	}
}

func Test06517HangingIntegrated(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "hanging"
	s.Span = 24
	s.Width = 30
	s.HangingWidth = 12
	s.Ground = 2
	s.RightRoof = nil
	s.WarmRoof = true
	v, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	normsNear(t, v.CE, 1)
	normsNear(t, v.CT, 1)
	if len(v.Cases) != 11 {
		t.Fatal(len(v.Cases))
	}
	normsNear(t, v.MaxMu(v.Cases[2]), 2.5)
	for _, m := range []wordReportMode{wordReportBrief, wordReportFull} {
		p := filepath.Join(t.TempDir(), "hanging.docx")
		if e = ExportSnowWordMode(v, p, m); e != nil {
			t.Fatal(e)
		}
		xml := normsDocXML(t, p)
		for _, str := range []string{"Висячее цилиндрическое покрытие", "Ширина центральной зоны b", "Б.10", "Частичные загружения"} {
			if !strings.Contains(xml, str) {
				t.Fatal("missing report text", str)
			}
		}
	}
}
