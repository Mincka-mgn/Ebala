package main

import (
	"bytes"
	"fmt"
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
			views := snowReportViews(out)
			reportViews, maskTable := snowCompactReport(out, snow693NumberViews(out, views))
			count := fmt.Sprintf("Число вариантов снегового загружения: %d.", len(views))
			if out.RightRoof != nil && out.RightRoof.Shape != "none" {
				count = "Расчётные загружения"
			}
			for docIndex, doc := range []string{a, b} {
				root := []string{"3", "4"}[docIndex]
				for _, head := range []string{"1. Общие положения", "2. Исходные данные", root + ". Результаты расчёта"} {
					if !strings.Contains(doc, ">"+tempXML(head)+"</w:t>") {
						t.Fatalf("missing section %q", head)
					}
				}
				if (docIndex == 1) != strings.Contains(doc, ">3. Методика расчёта</w:t>") {
					t.Fatal("wrong report detail structure")
				}
				if !strings.Contains(doc, count) {
					t.Fatalf("missing load count %q", count)
				}
				start := strings.Index(doc, count)
				var groupCounts [3]int
				for i, view := range views {
					expected := fmt.Sprintf("Загружение %d. ", i+1)
					if out.RightRoof != nil && len(view.Cases) > 0 {
						group := snowContextActive(out, view.Cases[0])
						if group > 0 && group < 3 {
							groupCounts[group]++
							expected = fmt.Sprintf("Загружение %s%d. ", []string{"", "L", "R"}[group], groupCounts[group])
						}
					}
					if !strings.HasPrefix(view.Title, expected) {
						t.Fatalf("wrong load number: %q", view.Title)
					}
				}
				if maskTable != "" {
					// The Word writer normalizes table/cell formatting. Verify
					// every original text value, not identical raw OOXML tags.
					for _, cell := range regexp.MustCompile(`(?s)<w:t(?: [^>]*)?>(.*?)</w:t>`).FindAllStringSubmatch(maskTable, -1) {
						if cell[1] != "" && !strings.Contains(cell[1], "SNOW68_TABLE") && !strings.Contains(doc, cell[1]) {
							t.Fatal("missing partial-load table text", cell[1])
						}
					}
				}
				sections, _ := snow693Sections(out, reportViews, root)
				for _, section := range sections {
					if section.GroupHeading != "" {
						if !strings.Contains(doc[start:], ">"+tempXML(section.GroupHeading)+"</w:t>") {
							t.Fatalf("missing group heading %q", section.GroupHeading)
						}
					}
					title := section.Number + ". " + snow692Title(section.View.Title)
					next := strings.Index(doc[start:], ">"+tempXML(title)+"</w:t>")
					if next < 0 {
						t.Fatalf("missing Word load heading %q", title)
					}
					start += next + 1
				}
			}
			if len(ai) < 2 || len(ai) != len(bi) {
				t.Fatalf("figures %d != %d", len(ai), len(bi))
			}
			for k, v := range ai {
				if !bytes.Equal(v, bi[k]) {
					t.Fatalf("different figure %s", k)
				}
			}
			at, bt := tables.FindAllString(a, -1), snow692ResultTables(tables.FindAllString(b, -1))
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

func TestSnowTwoSpanWordInputs(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape, s.Span, s.Width, s.RoofHeight = "flat", 18, 40, 8
	s.RightRoof = &SnowRoofPart{Shape: "flat", Span: 12, Width: 40, RoofHeight: 8}
	calc, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
		path := filepath.Join(t.TempDir(), "two_spans.docx")
		if err := ExportSnowWordMode(calc, path, mode); err != nil {
			t.Fatal(err)
		}
		doc, _ := readSnowWord0655(t, path)
		left, right, common := strings.Index(doc, "Левое покрытие</w:t>"), strings.Index(doc, "Правое покрытие</w:t>"), strings.Index(doc, "Общие параметры</w:t>")
		if !strings.Contains(doc, "Двухпролётное покрытие</w:t>") || left < 0 || right <= left || common <= right {
			t.Fatalf("%v: missing title or separated span sections", mode)
		}
		if !strings.Contains(doc[left:right], "Пролёт L1, м") || !strings.Contains(doc[right:common], "Пролёт L2, м") {
			t.Errorf("%v: span dimensions are not in their own sections", mode)
		}
	}
}

func Test068B1LiteralCoefficientsAndReport(t *testing.T) {
	dir := t.TempDir()
	if v := os.Getenv("EBALA_QA_B1"); v != "" {
		dir = v
	}
	for _, tc := range []struct {
		name, shape string
		angle, L, B float64
	}{
		{"flat", "flat", 0, 18, 40},
		{"mono45", "mono", 45, 18, 40},
		{"mono65", "mono", 65, 18, 40},
		{"mono45large", "mono", 45, 110, 120},
		{"gable45", "gable", 45, 18, 40},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := sampleSnow(tc.shape)
			s.Angle = tc.angle
			s.Span = tc.L
			s.Width = tc.B
			if tc.shape != "gable" {
				s.LongitudinalSteps = []float64{tc.B * .4, tc.B * .6}
			}
			s.SlopeMode = "angle"
			s.JanuarySet = true
			s.JanuaryTemp = -10
			c, e := SnowCompute(s)
			if e != nil {
				t.Fatal(e)
			}
			found := 0
			for _, v := range c.Cases {
				if !strings.Contains(v.Source, "Б.1, примечание") {
					continue
				}
				found++
				var a, b float64
				if tc.shape == "gable" {
					if len(v.Intervals) != 2 {
						t.Fatalf("expected 2 regions: %+v", v)
					}
					a, b = v.Intervals[0].Mu, v.Intervals[1].Mu
				} else {
					if len(v.PlanRegions) != 2 {
						t.Fatalf("expected 2 actual longitudinal regions: %+v", v)
					}
					a, b = v.PlanRegions[0].Mu, v.PlanRegions[1].Mu
				}
				if !(a == .9 && b == 1.1 || a == 1.1 && b == .9) {
					t.Fatalf("B.1 notes prescribe literal coefficients: %g %g", a, b)
				}
			}
			if found == 0 {
				t.Fatal("missing B.1 check")
			}
			for _, mode := range []wordReportMode{wordReportFull, wordReportBrief} {
				name := tc.name + "_full.docx"
				if mode == wordReportBrief {
					name = tc.name + "_brief.docx"
				}
				path := filepath.Join(dir, name)
				if e := ExportSnowWordMode(c, path, mode); e != nil {
					t.Fatal(e)
				}
				doc, _ := readSnowWord0655(t, path)
				for _, bad := range []string{"Для примера определяем нагрузку", "Дополнительные условия выбранной схемы", "В принятой расчётной методике значения 0,9", "Базовый коэффициент μ0 =", "SNOW68_"} {
					if strings.Contains(doc, bad) {
						t.Errorf("legacy report text: %s", bad)
					}
				}
				if tc.shape != "gable" && strings.Contains(doc, snowPartialReportNote0664) {
					t.Fatal("irrelevant partial load note")
				}
				if mode == wordReportFull {
					if !strings.Contains(doc, "непосредственно по примечанию 1 к Б.1") || !strings.Contains(doc, ">0,9</w:t>") || !strings.Contains(doc, ">1,1</w:t>") || strings.Count(doc, "Пример определения нагрузок:") != 1 {
						t.Fatal("missing coefficient origin or load substitution")
					}
				}
			}
		})
	}
}
