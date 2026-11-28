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
		want := []struct{ heading, other string }{
			{"1.1. Зона A", "B и C"},
			{"1.2. Зона B", "A и C"},
			{"1.3. Зона C. По бокам фонаря и сам фонарь", "A и B"},
			{"2.3. Зона C. У боковых стенок фонаря", "A и B"},
		}
		for _, item := range want {
			start := strings.Index(doc, item.heading+"</w:t>")
			if start < 0 {
				t.Errorf("%v: no heading %q", mode, item.heading)
				continue
			}
			after := doc[start+len(item.heading):]
			end := strings.Index(after, "<w:keepNext/>")
			if end >= 0 {
				after = after[:end]
			}
			if !strings.Contains(after, "одновременно с зонами "+item.other+" этого загружения.") {
				t.Errorf("%v: no companion zones immediately after %q", mode, item.heading)
			}
		}
		for _, internal := range []string{"Схема «1C.", "Схема «2C.", "Схема «Зона B»"} {
			if strings.Contains(doc, internal) {
				t.Errorf("%v: internal case title in report: %q", mode, internal)
			}
		}
	}
}
