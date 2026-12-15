//go:build ebala_test_artifacts

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnow032ReportArtifacts(t *testing.T) {
	out := os.Getenv("EBALA_QA_OUT")
	if out == "" {
		return
	}
	if err := os.MkdirAll(out, 0755); err != nil {
		t.Fatal(err)
	}
	samples := map[string]SnowCalc{}
	a := sampleSnow("gable")
	a.Angle = 10
	a.RightRoof = &SnowRoofPart{Shape: "vault", Span: 22, Rise: 2.8, SlopeMode: "height", EdgeLevel: 6}
	samples["paired"] = a
	d := sampleSnow("dome")
	d.Span = 24
	d.Rise = 3.5
	d.DomeObstacles = true
	samples["dome"] = d
	c := sampleSnow("cone")
	c.Span = 24
	c.Angle = 14
	samples["cone"] = c
	for k, s := range samples {
		s.Region = "III"
		s.Ground = 1.5
		s.JanuarySet = true
		s.JanuaryTemp = -12
		s.WinterWindSet = true
		s.WinterWind = 4.5
		got, err := SnowCompute(s)
		if err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		if err = ExportSnowWord(got, filepath.Join(out, k+".docx")); err != nil {
			t.Fatal(err)
		}
		if err = ExportSnowExcel(got, filepath.Join(out, k+".xlsx")); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSnow035QAImage(t *testing.T) {
	dest := os.Getenv("SNOW_035_FIG_OUT")
	if dest == "" {
		return
	}
	s := defaultSnowCalc()
	s.Shape = "skylight"
	s.Ground = 1
	s.Span = 18
	s.Width = 24
	s.H = 2
	s.SkylightWidth = 6
	s.RoofHeight = 8
	s.Rise = .27
	s.SlopeMode = "height"
	s.RightRoof = &SnowRoofPart{Shape: "skylight", Span: 18, Width: 24, SkylightWidth: 6, LanternHeight: 2, RoofHeight: 8, Rise: .27, SlopeMode: "height"}
	out, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range out.Cases {
		if c.LanternZone == "C" && strings.Contains(c.LanternGroup, "Вариант 1") && strings.Contains(c.LanternGroup, "полное загружение") {
			b, e := snowImage(out, c)
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(dest, b, 0644); e != nil {
				t.Fatal(e)
			}
			return
		}
	}
	t.Fatal("C+C example not generated")
}
func TestSnow035QAWord(t *testing.T) {
	dest := os.Getenv("SNOW_035_WORD_OUT")
	if dest == "" {
		return
	}
	s := defaultSnowCalc()
	s.Shape = "skylight"
	s.Ground = 1
	s.Span = 18
	s.Width = 24
	s.H = 2
	s.SkylightWidth = 6
	s.RoofHeight = 8
	s.Rise = .27
	s.SlopeMode = "height"
	s.RightRoof = &SnowRoofPart{Shape: "skylight", Span: 18, Width: 24, SkylightWidth: 6, LanternHeight: 2, RoofHeight: 8, Rise: .27, SlopeMode: "height"}
	out, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	if err = ExportSnowWord(out, dest); err != nil {
		t.Fatal(err)
	}
}
