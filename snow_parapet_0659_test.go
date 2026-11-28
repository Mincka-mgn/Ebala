package main

import (
	"encoding/json"
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func Test0659ParapetSmallHeight(t *testing.T) {
	for _, v := range []struct {
		h, sg, b, l float64
		required    bool
		cases       int
		issue       string
	}{
		{.49, 1, 30, 48, true, 1, ""}, {.5, 1, 30, 48, true, 1, ""}, {.51, 1, 30, 48, true, 2, ""},
		{.09, 1, 30, 48, true, 1, ""}, {.1, 1, 30, 48, true, 1, ""}, {.10000001, 1, 30, 48, true, 1, ""},
		{.99, 3, 30, 48, true, 1, ""}, {1, 3, 30, 48, true, 1, ""}, {1.000001, 3, 30, 48, true, 1, ""},
		{.38, 1, 1, 48, true, 1, ""}, {.4, 1, 1, 48, true, 1, ""},
		{.4, 1, 30, 24, false, 1, ""}, {1.2, 3, 30, 24, false, 1, ""}, {1.200001, 3, 30, 24, true, 1, ""},
	} {
		s := sampleSnow("parapet")
		s.H, s.Ground, s.Width, s.Span, s.Angle = v.h, v.sg, v.b, v.l, 0
		out, e := SnowCompute(s)
		if e != nil {
			t.Fatal(v, e)
		}
		if snowParapetExtraApplicable(out) != v.required || len(out.Cases) != v.cases {
			t.Fatalf("%+v got %d cases, %s", v, len(out.Cases), snowParapetWarning(out))
		}
		w := snowParapetWarning(out)
		if v.issue == "" && w != "" || v.issue != "" && (!strings.Contains(w, v.issue) || !strings.Contains(w, "расчёт неполный")) {
			t.Fatalf("%+v warning %s", v, w)
		}
		for i, c := range out.Cases {
			if !strings.HasPrefix(c.Title, string(rune('1'+i))+".") {
				t.Fatal("numbering", c.Title)
			}
			for _, p := range c.Intervals {
				if !num(p.X1) || !num(p.X2) || !num(p.Mu) || !num(p.endMu()) || p.X2 <= p.X1 || p.Mu < 0 || p.endMu() < 0 {
					t.Fatal(v, p)
				}
			}
		}
		if v.issue == "" && v.required && !snowParapetB8(out).noDrift {
			p := snowParapetB8(out)
			if p.peak <= 1 || p.background > p.peak || p.width <= 0 {
				t.Fatal(v, p)
			}
			if v.h == .49 {
				if math.Abs(p.peak-1.47) > 1e-12 || math.Abs(p.width-2.45) > 1e-12 || math.Abs(p.background-(48-.5*1.47*2.45)/(48-.5*2.45)) > 1e-12 {
					t.Fatal(p)
				}
			}
		}
		b, e := json.Marshal(out)
		if e != nil {
			t.Fatal(e)
		}
		var restored SnowCalc
		if e = json.Unmarshal(b, &restored); e != nil || snowParapetWarning(restored) != w {
			t.Fatal("warning lost on reload", e)
		}
	}
}
func Test0659ParapetReportWarnings(t *testing.T) {
	s := sampleSnow("parapet")
	s.Span, s.Width, s.H, s.Ground, s.Angle = 48, 30, .1, 1, 0
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
		path := filepath.Join(t.TempDir(), "warn.docx")
		if e = ExportSnowWordMode(out, path, mode); e != nil {
			t.Fatal(e)
		}
		doc, images := readSnowWord0655(t, path)
		if strings.Contains(doc, "расчёт неполный") || !strings.Contains(doc, snowParapetNoDriftMessage) || len(images) != 2 {
			t.Fatal("wrong normal no-drift status")
		}
		if strings.Contains(doc, "дополнительный вариант не требуется") {
			t.Fatal("false non-applicability")
		}
	}
	s.H = .49
	out, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	old := out
	old.Cases = snowParapetCases(SnowCalc{Shape: "parapet", Span: 48, Width: 30, H: .1, Ground: 1})
	if !strings.Contains(snowParapetWarning(old), "повторный расчёт") {
		t.Fatal("legacy missing case")
	}
	path := filepath.Join(t.TempDir(), "valid.docx")
	if e = ExportSnowWordMode(out, path, wordReportFull); e != nil {
		t.Fatal(e)
	}
	doc, images := readSnowWord0655(t, path)
	if !strings.Contains(doc, "к парапету не применяется") || !strings.Contains(doc, "1. Дополнительная проверка") || strings.Contains(doc, "расчёт неполный") || len(images) != 2 {
		t.Fatal("incorrect valid report")
	}
}
func Test0659ParapetContinuity(t *testing.T) {
	s := sampleSnow("parapet")
	s.Span, s.Width, s.Ground, s.Angle = 48, 30, 1, 0
	// Above the limiting peak 1 the background approaches 1 from below.
	for _, h := range []float64{1./3 + 1e-8, .49999999, .5, .50000001} {
		s.H = h
		p := snowParapetB8(s)
		if p.issue != "" || p.background > p.peak || !num(p.width) {
			t.Fatal(h, p)
		}
		if h < .34 && math.Abs(p.background-1) > 1e-6 {
			t.Fatal(p)
		}
	}
}

func Test0659ParapetBackgroundDenominator(t *testing.T) {
	s := sampleSnow("parapet")
	s.Span, s.Width, s.H, s.Ground, s.Angle = 25, 30, 25, 1, 0
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(out.Cases) != 1 || snowParapetWarning(out) != "" || !strings.Contains(snowParapetB8(out).issue, "L − h ≤ 0") {
		t.Fatal("invalid background denominator not blocked", snowParapetWarning(out))
	}
}
