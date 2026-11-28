package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test06510ParapetComposition(t *testing.T) {
	for _, v := range []struct {
		name         string
		l, b, h, sg  float64
		local, extra bool
		reason       string
	}{
		{"none_short", 24, 30, .4, 1, false, false, "не выполнено ни одно"},
		{"none_peak", 48, 30, .5, 1.5, false, false, "не превышает 1,0"},
		{"local", 24, 30, .6, 1, true, false, "не выполнено ни одно"},
		{"extra", 48, 30, .49, 1, false, true, "дополнительный снеговой мешок учитывается"},
		{"both", 48, 30, 2, 1, true, true, "дополнительный снеговой мешок учитывается"},
		{"unusable", 25, 30, 25, 1, true, false, "Формулы не дают допустимой эпюры"},
		{"negative_d", 48, 1.3125, .37, 1, false, true, "согласованное инженерное продолжение"},
		{"zero_d", 48, 1.3125, .375, 1, false, true, "предельный переход"},
	} {
		t.Run(v.name, func(t *testing.T) {
			s := sampleSnow("parapet")
			s.Span, s.Width, s.H, s.Ground, s.Angle = v.l, v.b, v.h, v.sg, 0
			out, e := SnowCompute(s)
			if e != nil {
				t.Fatal(e)
			}
			count := 0
			if v.local {
				count++
			}
			if v.extra {
				count++
			}
			if count == 0 {
				count = 1
			}
			if len(out.Cases) != count || len(snowPresentations(out)) != count || snowParapetWarning(out) != "" {
				t.Fatal("composition", out.Cases, snowParapetWarning(out))
			}
			local, extra, uniform := false, false, false
			for i, c := range out.Cases {
				if !strings.HasPrefix(c.Title, string(rune('1'+i))+".") {
					t.Fatal(c.Title)
				}
				local = local || snowParapetLocalCase(out, c)
				extra = extra || strings.Contains(c.Title, "Дополнительная проверка")
				uniform = uniform || strings.Contains(c.Title, "Основная нагрузка")
				if _, e := snowImage(out, c); e != nil {
					t.Fatal(e)
				}
			}
			no := !v.local && !v.extra
			if local != v.local || extra != v.extra || uniform != no || (snowParapetStatus(out) == snowParapetNoDriftMessage) != no {
				t.Fatal("wrong status", out.Cases, snowParapetStatus(out))
			}
			dir := t.TempDir()
			if p := os.Getenv("EBALA_QA_PARAPET"); p != "" && v.b >= 3 && v.name != "unusable" {
				dir = p
			}
			for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
				name := v.name + "_brief.docx"
				if mode == wordReportFull {
					name = v.name + "_full.docx"
				}
				path := filepath.Join(dir, name)
				if e = ExportSnowWordMode(out, path, mode); e != nil {
					t.Fatal(e)
				}
				doc, images := readSnowWord0655(t, path)
				if len(images) != count+1 || strings.Contains(doc, snowParapetNoDriftMessage) != no || strings.Contains(doc, "Основная нагрузка") != no || strings.Contains(doc, "расчёт неполный") {
					t.Fatal("wrong report", v.name)
				}
				if mode == wordReportFull && !strings.Contains(doc, v.reason) {
					t.Fatal("missing justification", v.reason)
				}
			}
		})
	}
}
func Test06510ParapetWidthBranches(t *testing.T) {
	for _, v := range []struct {
		l, b, h, sg, width float64
		method             string
	}{
		{48, 1.3125, .37, 1, 1.85, "nonpositive"},
		{48, 1.3125, .375, 1, 1.875, "nonpositive"},
		{48, 1.3125, .37500000001, 1, 1.87500000005, "capped"},
		{48, 1.3125, .38, 1, 1.9, "capped"},
		{48, 30, 2, 1, 10, "capped"},
		{72, 30, 4, 4, 16, "capped"},
		{10, 30, 2, 1.5, 168. / 37, "quotient"},
		{10, 30, 3, 1, 6, "2h"},
		{48, 30, 10, 1, 16, "2h"},
	} {
		s := sampleSnow("parapet")
		s.Span, s.Width, s.H, s.Ground, s.Angle = v.l, v.b, v.h, v.sg, 0
		p := snowParapetB8(s)
		if p.issue != "" || p.noDrift || p.widthMethod != v.method || math.Abs(p.width-v.width) > 1e-10 || !num(p.background) || p.background > p.peak {
			t.Fatalf("%+v got %+v", v, p)
		}
		if v.h == .375 && p.denominator != 0 {
			t.Fatal("exact zero", p)
		}
		if v.h == .37 && p.denominator >= 0 {
			t.Fatal("negative", p)
		}
	}
}
