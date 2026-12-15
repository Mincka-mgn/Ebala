package main

import (
	"image/png"
	"math"
	"os"
	"strings"
	"testing"
)

func TestSnow035BothLanternsCZone(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "skylight"
	s.Span = 18
	s.Width = 24
	s.Ground = 1
	s.H = 2
	s.SkylightWidth = 6
	s.RoofHeight = 8
	s.SlopeMode = "height"
	s.Rise = 0.27
	s.RightRoof = &SnowRoofPart{Shape: "skylight", Span: 18, Width: 24, SkylightWidth: 6, LanternHeight: 2, RoofHeight: 8, SlopeMode: "height", Rise: 0.27}
	result, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, v := range result.Cases {
		if v.LanternZone != "C" || !strings.Contains(v.LanternGroup, "Вариант 1") || !strings.Contains(v.LanternGroup, "полное загружение") {
			continue
		}
		if math.Abs(snowMuAt(v, 3)-1.1) > 1e-7 || math.Abs(snowMuAt(v, 21)-1.1) > 1e-7 {
			t.Fatalf("both lanterns should use mu2=1.1: %v", v.Intervals)
		}
		found = true
	}
	if !found {
		t.Fatal("missing simultaneous C+C case")
	}
}
func TestSnow035SmoothFigure(t *testing.T) {
	s := defaultSnowCalc()
	s.Ground = 1
	s.Shape = "flat"
	s.Span = 18
	result, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	data, err := snowImage(result, result.Cases[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 5000 {
		t.Fatalf("figure unexpectedly small %d", len(data))
	}
	im, e := png.Decode(strings.NewReader(string(data)))
	if e != nil {
		t.Fatal(e)
	}
	if im.Bounds().Dx() != 1400 {
		t.Fatal("wrong image width")
	}
	if _, err := os.Stat("Resources/SnowRoofs/number_glyphs.png"); err != nil {
		t.Fatal(err)
	}
}
