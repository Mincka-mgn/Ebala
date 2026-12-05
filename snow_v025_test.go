package main

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnowV025ExposureAndThermal(t *testing.T) {
	s := sampleSnow("gable")
	s.Angle = 8
	s.RoofHeight = 10
	s.Width = 24
	s.Span = 18
	s.Terrain = "А"
	s.Exposed = true
	s.JanuarySet = true
	s.JanuaryTemp = -10
	s.WinterWindSet = true
	s.WinterWind = 5
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	// LC=22.5, k(A,10m)=1, kv(A,-10C,5m/s)=1.3
	want := (1.3 - .4) * (.8 + .002*22.5)
	if math.Abs(out.CE-want) > 1e-9 {
		t.Fatalf("ce=%f expected=%f", out.CE, want)
	}
	s.JanuaryTemp = -4
	out, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if out.CE != 1 || out.ReducedApplicable() {
		t.Fatal("warm January: reduction is prohibited")
	}
	s.JanuarySet = false
	out, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if out.CE != 1 || out.ReducedApplicable() {
		t.Fatal("unknown temperature must not reduce")
	}
	s.JanuarySet = true
	s.JanuaryTemp = -10
	s.Terrain = "С"
	out, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if out.CE != 1 {
		t.Fatal("urban C: reduction is prohibited")
	}
	s.Terrain = "А"
	s.WarmRoof = true
	s.Angle = 10
	out, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if out.CT != .8 {
		t.Fatal("thermal roof should have ct=.8")
	}
	s.Shape = "flat"
	out, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if out.CT != 1 {
		t.Fatal("flat roof must not have thermal reduction")
	}
	s.Shape = "flat"
	s.RoofHeight = 10
	s.RightRoof = &SnowRoofPart{Shape: "flat", Span: s.Span, Width: s.Width, RoofHeight: 7}
	out, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if out.CE != 1 {
		t.Fatal("roof step: do not apply global wind reduction")
	}
}
func TestSnowV025LanternAndExports(t *testing.T) {
	s := sampleSnow("skylight")
	s.SkylightWidth = 6
	s.H = 2
	s.Span = 18
	s.JanuarySet = true
	s.JanuaryTemp = -10
	s.RoofHeight = 8
	s, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(s.Cases) != 18 || len(snowPresentations(s)) != 6 {
		t.Fatalf("expected 6 groups (18 A/B/C cases), got %d/%d", len(snowPresentations(s)), len(s.Cases))
	}
	if math.Abs(s.MaxMu(s.Cases[3])-2.5) > 1e-9 {
		t.Fatalf("B.3 lantern coefficient %.3f", s.MaxMu(s.Cases[3]))
	}
	dir := t.TempDir()
	word := filepath.Join(dir, "snow.docx")
	if e = ExportSnowWord(s, word); e != nil {
		t.Fatal(e)
	}
	// Word acceptance is independent of the disabled Excel exporter.
	doc := normsDocXML(t, word)
	for _, v := range snowDisplayViews(s) {
		if !strings.Contains(doc, snow692Title(v.Title)) {
			t.Fatal("missing loading heading", v.Title)
		}
	}

	_, images := readSnowWord0655(t, word)
	if len(images) < 2 {
		t.Fatal("empty Word document")
	}
}
