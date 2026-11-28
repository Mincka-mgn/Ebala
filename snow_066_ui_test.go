package main

import (
	"strings"
	"testing"
)

func Test066LowerCanopyAndProfile(t *testing.T) {
	l := SnowRoofPart{Shape: "gable", Span: 24, RoofHeight: 15, Rise: 4, SlopeMode: "height"}
	r := SnowRoofPart{Shape: "flat", Span: 18, RoofHeight: 12}
	if !snowLowerCanopyForPair(l, r, true, false) || snowLowerCanopyForPair(l, r, false, true) {
		t.Fatal("lower left edge selection")
	}
	r.RoofHeight = 8
	if snowLowerCanopyForPair(l, r, true, false) || !snowLowerCanopyForPair(l, r, false, true) {
		t.Fatal("lower right edge selection")
	}
	r.RoofHeight = 11
	if snowLowerCanopyForPair(l, r, true, true) {
		t.Fatal("equal edges")
	}
	s := defaultSnowCalc()
	s.Shape = "gable"
	s.Span = 24
	s.Width = 30
	s.Angle = 10
	s.RoofHeight = 12
	s.RightRoof = &SnowRoofPart{Shape: "skylight", Span: 18, Width: 36, RoofHeight: 16, Rise: 1.5, SlopeMode: "height", SkylightWidth: 6, LanternHeight: 2, LanternRise: .5}
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	countL, countR := 0, 0
	for _, v := range snowDisplayViews(out) {
		if len(v.Cases) == 0 {
			t.Fatal("empty")
		}
		c := v.Cases[0]
		if c.LocalRoof == nil {
			continue
		}
		if strings.HasPrefix(v.Title, "Загружение L") {
			countL++
		} else if strings.HasPrefix(v.Title, "Загружение R") {
			countR++
		} else {
			t.Fatal(v.Title)
		}
		min, max := 800, 0
		lines := 0
		ok := snowDrawActiveProfile(out, c, 0, 0, 800, 90, func(x1, y1, x2, y2 int, c uint32) {
			if x1 < min {
				min = x1
			}
			if x2 > max {
				max = x2
			}
			if c != 0x222222 {
				t.Fatal("inactive roof in profile")
			}
			lines++
		}, func(int, int, string, uint32) {})
		if !ok || min != 0 || max != 800 || lines < 1 {
			t.Fatal("profile axis", min, max, lines)
		}
	}
	if countL == 0 || countR == 0 {
		t.Fatal("missing side")
	}
}
