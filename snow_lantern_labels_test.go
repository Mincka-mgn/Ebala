package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSnowLanternZoneLabelsInBothWordModes(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "skylight"
	s.Span, s.Width, s.H, s.SkylightWidth, s.Ground = 24, 30, 2, 6, 2
	calc, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}

	for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
		path := filepath.Join(t.TempDir(), "lantern.docx")
		if err := ExportSnowWordMode(calc, path, mode); err != nil {
			t.Fatal(err)
		}
		doc, _ := readSnowWord0655(t, path)
		want := []string{"1.1. Зоны A и B", "1.2. Зона C. По бокам фонаря и сам фонарь", "2.1. Зона A", "2.2. Зона B", "2.3. Зона C. У боковых стенок фонаря"}
		for _, heading := range want {
			if !strings.Contains(doc, heading+"</w:t>") {
				t.Errorf("%v: no heading %q", mode, heading)
			}
		}
		if strings.Count(doc, "Зоны A, B, C одной схемы по длине фонаря действуют совместно") != 1 {
			t.Error("shared concurrence rule missing or repeated")
		}
		if strings.Contains(doc, "1.2. Зона B</w:t>") {
			t.Error("duplicated identical A/B epure")
		}
		for _, internal := range []string{"Схема «1C.", "Схема «2C.", "Схема «Зона B»"} {
			if strings.Contains(doc, internal) {
				t.Errorf("%v: internal case title in report: %q", mode, internal)
			}
		}
	}
}
