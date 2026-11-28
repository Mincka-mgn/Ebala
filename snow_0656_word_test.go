package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func Test0656AllSnowWordModes(t *testing.T) {
	items := map[string]SnowCalc{}
	for _, shape := range []string{"flat", "mono", "gable", "vault", "skylight", "cone", "dome", "multi_gable", "multi_vault", "shed", "parapet"} {
		s := sampleSnow(shape)
		s.JanuarySet = true
		s.JanuaryTemp = -10
		if shape == "cone" {
			s.Angle = 25
		}
		if shape == "gable" {
			s.Angle = 20
			s.RidgeEquipment = true
		}
		items[shape] = s
	}
	items["sphere_cone"] = snow048SphereConeSample()
	s := sampleSnow("gable")
	s.RightRoof = &SnowRoofPart{Shape: "vault", Span: 22, Width: 24, Rise: 2.8, SlopeMode: "height", EdgeLevel: 6, RoofHeight: 8.8}
	items["paired"] = s
	dir := t.TempDir()
	if v := os.Getenv("EBALA_QA_WORD"); v != "" {
		dir = v
	}
	// Both modes must retain exactly the same result tables and figures.
	tables := regexp.MustCompile("(?s)<w:tbl>.*?</w:tbl>")
	for name, raw := range items {
		t.Run(name, func(t *testing.T) {
			out, err := SnowCompute(raw)
			if err != nil {
				t.Fatal(err)
			}
			short, long := filepath.Join(dir, name+"_brief.docx"), filepath.Join(dir, name+"_full.docx")
			if err = ExportSnowWordMode(out, short, wordReportBrief); err != nil {
				t.Fatal(err)
			}
			if err = ExportSnowWordMode(out, long, wordReportFull); err != nil {
				t.Fatal(err)
			}
			a, ai := readSnowWord0655(t, short)
			b, bi := readSnowWord0655(t, long)
			if len(ai) < 2 || len(ai) != len(bi) {
				t.Fatalf("figures %d != %d", len(ai), len(bi))
			}
			for k, v := range ai {
				if !bytes.Equal(v, bi[k]) {
					t.Fatalf("different figure %s", k)
				}
			}
			at, bt := tables.FindAllString(a, -1), tables.FindAllString(b, -1)
			if len(at) != len(bt) || len(at) < 3 {
				t.Fatalf("tables %d != %d", len(at), len(bt))
			}
			for i := range at {
				if at[i] != bt[i] {
					t.Fatalf("different table %d", i)
				}
			}
			if len(a) >= len(b) {
				t.Fatal("brief not shorter")
			}
			if strings.Contains(a, "Нормативное основание:") || !strings.Contains(b, "Нормативное основание:") {
				t.Fatal("wrong detail")
			}
			if strings.Contains(b, "в Excel") || strings.Contains(a, "в Excel") {
				t.Fatal("obsolete Excel reference")
			}
		})
	}
}
