package main

import (
	"bytes"
	"encoding/json"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test067LetterNotes(t *testing.T) {
	// Geometry and climate inputs from the tester's 8 November project.
	s := sampleSnow("gable")
	s.Span, s.Width, s.Angle, s.RoofHeight = 110, 110, 21, 10
	s.Ground, s.Region, s.Terrain = 1.5, "III", "В"
	s.JanuarySet, s.JanuaryTemp = true, -13.6
	s.WinterWindSet, s.WinterWind = true, 2.8
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	before, e := json.Marshal(out.Cases)
	if e != nil {
		t.Fatal(e)
	}
	views := snowDisplayViews(out)
	found := false
	for _, v := range views {
		for _, c := range v.Cases {
			if strings.Contains(c.Source, "Б.1, примечание 1") {
				found = true
				if !strings.Contains(v.Note, "Б.1, примечание 1 СП 20.13330.2016") {
					t.Fatal("missing presentation reference")
				}
			}
		}
	}
	if !found {
		t.Fatal("missing B.1 note 1 case")
	}
	notice := snowLargeRoofNotice(out)
	if !strings.Contains(notice, "110 × 110") || !strings.Contains(notice, "исключение п. 10.4") || snowLargeRoofWarning(out) != "" {
		t.Fatal(notice)
	}
	for _, m := range []wordReportMode{wordReportBrief, wordReportFull} {
		dir := t.TempDir()
		if d := os.Getenv("EBALA_067_LETTER_WORD"); d != "" {
			dir = d
		}
		name := "tester_brief.docx"
		if m == wordReportFull {
			name = "tester_full.docx"
		}
		path := filepath.Join(dir, name)
		if e := ExportSnowWordMode(out, path, m); e != nil {
			t.Fatal(e)
		}
		xml, _ := readSnowWord0655(t, path)
		if !strings.Contains(xml, "Б.1, примечание 1 СП 20.13330.2016") || !strings.Contains(xml, notice) {
			t.Fatal("missing letter reference")
		}
		if strings.Count(xml, "требование примечания 4 к п. 10.4 СП 20.13330.2016") != 1 {
			t.Fatal("missing or repeated purlin note")
		}
	}
	after, e := json.Marshal(out.Cases)
	if e != nil || !bytes.Equal(before, after) {
		t.Fatal("display changed calculation")
	}
	s.Width = 100
	if snowLargeRoofNotice(s) != "" {
		t.Fatal("exact 100 m is not >100")
	}
	s.Shape, s.Span, s.Width, s.Count = "multi_gable", 40, 120, 3
	if !strings.Contains(snowLargeRoofNotice(s), "Б.5") {
		t.Fatal("total multi-span size")
	}
	s.Shape = "vault"
	s.Span = 110
	if snowLargeRoofNotice(s) != snowLargeRoofWarning(s) || snowLargeRoofNotice(s) == "" {
		t.Fatal("missing nonexception warning")
	}
}

func Test067LetterParapet(t *testing.T) {
	// 8 November screenshot: h=1, Sg=1.5, b=2h=2 m.
	// L=10 is an explicit test length, not recovered from the image.
	s := sampleSnow("parapet")
	s.Span, s.Width, s.H, s.Ground, s.Angle, s.Rise = 10, 30, 1, 1.5, 0, 0
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(out.Cases) != 1 {
		t.Fatal("expected one local bag", len(out.Cases))
	}
	c := out.Cases[0]
	if len(c.Intervals) != 2 || c.Intervals[0].X2 != 2 || c.Intervals[1].X1 != 2 || c.Intervals[1].X2 != 10 {
		t.Fatal("wrong bag coordinates", c.Intervals)
	}
	p, e := snowParapetPlotLayout(out, c)
	if e != nil {
		t.Fatal(e)
	}
	if len(p.points) != 3 || p.points[1].X != 2 {
		t.Fatal("plot disagrees with calculation", p.points)
	}
	rows, headers, _ := snowWordParapetRows(out, c)
	if len(rows) != 2 || rows[0][1] != "2" || rows[1][0] != "2" {
		t.Fatal("Word rows disagree", rows)
	}
	if strings.Join(headers, "|") != "x1, м|x2, м|μ|Sн, кПа|Sр, кПа" && !strings.Contains(strings.Join(headers, "|"), "x1, м|x2, м|μ|Sн, кПа|Sр, кПа") {
		t.Fatal(headers)
	}
	for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
		dir := t.TempDir()
		if d := os.Getenv("EBALA_067_LETTER_WORD"); d != "" {
			dir = d
		}
		name := "parapet_h1_brief.docx"
		if mode == wordReportFull {
			name = "parapet_h1_full.docx"
		}
		path := filepath.Join(dir, name)
		if e := ExportSnowWordMode(out, path, mode); e != nil {
			t.Fatal(e)
		}
		xml, _ := readSnowWord0655(t, path)
		for _, term := range []string{"x1, м", "x2, м", "Sн, кПа", "Sр, кПа"} {
			if !strings.Contains(xml, term) {
				t.Fatal("missing header", term)
			}
		}
		for _, bad := range []string{"Нормативная Sₙ", "Расчётная Sᵣ", "x₁, м", "x₂, м", "�"} {
			if strings.Contains(xml, bad) {
				t.Fatal("old unsupported table label", bad)
			}
		}
	}
}

func Test067LetterMapAssets(t *testing.T) {
	// Check original large-resolution assets, not their displayed thumbnails.
	for _, p := range []string{"Maps/Snow/1.png", "Maps/Wind/2.png", "Maps/Ice/3.png"} {
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		cfg, kind, e := image.DecodeConfig(f)
		f.Close()
		if e != nil || kind != "png" || cfg.Width < 2000 || cfg.Height < 1000 {
			t.Fatal("map resolution", p, cfg, e)
		}
		t.Logf("%s: %dx%d", p, cfg.Width, cfg.Height)
	}
}
