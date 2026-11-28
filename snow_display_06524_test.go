package main

import (
	"bytes"
	"encoding/json"
	"image/png"
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func Test06524DisplayOnly(t *testing.T) {
	calc := func(shape string) SnowCalc {
		s := defaultSnowCalc()
		s.Shape = shape
		s.Span = 24
		s.Width = 30
		s.Angle = 25
		s.RoofHeight = 14
		s.Ground = 2
		s.RidgeEquipment = true
		s.Exposed = false
		if shape == "vault" || shape == "dome" {
			s.Rise = 4
			s.SlopeMode = "height"
		}
		if shape == "skylight" {
			s.SkylightWidth = 6
			s.H = 2
			s.LanternRise = .5
			s.Angle = 10
		}
		out, e := SnowCompute(s)
		if e != nil {
			t.Fatal(shape, e)
		}
		return out
	}
	for _, shape := range []string{"gable", "cone", "skylight", "dome", "vault", "multi_gable", "multi_vault"} {
		s := calc(shape)
		raw, _ := json.Marshal(s)
		views := snowDisplayViews(s)
		t.Logf("%s: raw=%d presentations=%d display=%d", shape, len(s.Cases), len(snowPresentations(s)), len(views))
		if len(views) == 0 {
			t.Fatal("no views", shape)
		}
		if shape == "gable" || shape == "cone" || shape == "skylight" {
			if len(views) >= len(snowPresentations(s)) {
				t.Fatal("duplicates not reduced", shape)
			}
		}
		for _, v := range views {
			if len(v.Cases) == 0 {
				t.Fatal("empty view")
			}
		}
		now, _ := json.Marshal(s)
		if !bytes.Equal(raw, now) {
			t.Fatal("core result mutated")
		}
		if shape == "cone" {
			half, quarter := 0, 0
			for _, v := range views {
				if lo, hi, ok := snowPartialSectorBounds(v.Cases[0]); ok {
					if hi-lo == 180 {
						half++
						if !strings.Contains(v.Note, "обеих половин") {
							t.Fatal(v.Note)
						}
					}
					if hi-lo == 90 {
						quarter++
						if !strings.Contains(v.Note, "четырёх квадрантах") {
							t.Fatal(v.Note)
						}
					}
				}
			}
			// Uniform half and quarter, plus the genuinely different
			// quarter of the nonuniform drift.
			if half != 1 || quarter != 2 {
				t.Fatal("cone sector classes", half, quarter)
			}
		}
	}
	s := calc("gable")
	var c SnowCase
	for _, v := range s.Cases {
		if strings.Contains(v.Title, "Накопление у конька") && strings.Contains(v.Title, "зеркальн") {
			c = v
			break
		}
	}
	dims := snowDisplayDimensions(s, c)
	if len(dims) != 4 || math.Abs(dims[1]-6) > 1e-8 || math.Abs(dims[2]-12) > 1e-8 || dims[3] != 24 {
		t.Fatal("ridge dimension chain", dims)
	}
	a := snowCase("a", "test", "", snowMuInterval(0, 12, .7), snowMuInterval(12, 24, 1.2))
	b := snowCase("b", "test", "", snowMuInterval(0, 12, 1.2), snowMuInterval(12, 24, .8))
	if snowDisplayEquivalent(s, SnowLoadView{Cases: []SnowCase{a}}, SnowLoadView{Cases: []SnowCase{b}}) != "" {
		t.Fatal("unequal loads merged")
	}
	b.Intervals[1].Mu = .7
	if snowDisplayEquivalent(s, SnowLoadView{Cases: []SnowCase{a}}, SnowLoadView{Cases: []SnowCase{b}}) == "" {
		t.Fatal("exact mirror not recognized")
	}
}
func Test06524ContextAndWord(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "gable"
	s.Span = 24
	s.Width = 30
	s.Angle = 10
	s.RoofHeight = 12
	s.RightRoof = &SnowRoofPart{Shape: "skylight", Span: 18, Width: 30, RoofHeight: 16, Rise: 1.5, SlopeMode: "height", SkylightWidth: 6, LanternHeight: 2, LanternRise: .5}
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	var upper, lower SnowCase
	for _, c := range out.Cases {
		if strings.HasPrefix(c.RoofGroup, "Верхнее") {
			upper = c
		}
		if strings.HasPrefix(c.RoofGroup, "Нижнее") {
			lower = c
		}
	}
	if upper.LocalRoof == nil || lower.LocalRoof == nil {
		t.Fatal("expected step roof groups")
	}
	p := snowContextParts(out, upper)
	if len(p) != 2 || p[0].Active || !p[1].Active {
		t.Fatal("upper active", p)
	}
	p = snowContextParts(out, lower)
	if len(p) != 2 || !p[0].Active || p[1].Active {
		t.Fatal("lower active", p)
	}
	rp := snowContextProfile(p[1].Roof)
	if len(rp) != 7 || math.Abs(rp[2].Z-rp[1].Z-2) > 1e-9 {
		t.Fatal("lantern profile", rp)
	}
	left := snowContextProfile(p[0].Roof)
	dh := math.Abs(left[len(left)-1].Z - rp[0].Z)
	if dh <= 0 {
		t.Fatal("missing step")
	}
	labels := []string{}
	gray, black := 0, 0
	ok := snowDrawContext(out, upper, 0, 0, 800, 180, true, func(x1, y1, x2, y2 int, c uint32) {
		if c == 0xb8b8b8 {
			gray++
		}
		if c == 0x222222 {
			black++
		}
	}, func(x, y int, text string, c uint32) { labels = append(labels, text) })
	if !ok || gray == 0 || black == 0 || !strings.Contains(strings.Join(labels, " "), "h="+decimalInput(dh, 2)) {
		t.Fatal("context colors or height", gray, black, labels)
	}
	data, e := snowImage(out, upper)
	if e != nil {
		t.Fatal(e)
	}
	data, h, e := snowWordContextImage(out, upper, data)
	if e != nil {
		t.Fatal(e)
	}
	img, e := png.Decode(bytes.NewReader(data))
	if e != nil || h != 615 || img.Bounds().Dy() != h {
		t.Fatal("word context", h, e)
	}
	for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
		path := filepath.Join(t.TempDir(), "pair.docx")
		if e := ExportSnowWordMode(out, path, mode); e != nil {
			t.Fatal(e)
		}
		doc, _ := readSnowWord0655(t, path)
		if !strings.Contains(doc, "Загружение") {
			t.Fatal("no report headings")
		}
	}
}
