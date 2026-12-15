package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func Test06912SnowReportSequence(t *testing.T) {
	export := func(s SnowCalc, mode wordReportMode) string {
		t.Helper()
		z, e := SnowCompute(s)
		if e != nil {
			t.Fatal(e)
		}
		path := filepath.Join(t.TempDir(), "out.docx")
		if e = ExportSnowWordMode(z, path, mode); e != nil {
			t.Fatal(e)
		}
		doc, _ := readSnowWord0655(t, path)
		if strings.Contains(doc, "μ (расчёт нагрузок)") || strings.Contains(doc, "SNOW68_FORMULA") {
			t.Fatal("obsolete table or placeholder")
		}
		return doc
	}
	s := sampleSnow("flat")
	s.Span = 24
	s.Width = 30
	s.RoofHeight = 10
	s.Exposed = false
	s.Ground = 1.5
	s.Region = "III"
	s.JanuarySet = true
	s.JanuaryTemp = -8
	doc := export(s, wordReportFull)
	origin := strings.Index(doc, "Определяем базовый коэффициент формы")
	sub := strings.Index(doc, "Определяем снеговые нагрузки по полученному коэффициенту формы.")
	table := strings.Index(doc, "Числовые значения по участкам покрытия")
	if origin < 0 || sub <= origin || table <= sub || strings.Contains(doc, "Пример определения нагрузок:") {
		t.Fatal("flat load sequence", origin, sub, table)
	}
	s.Shape = "multi_gable"
	s.Count = 3
	s.Span = 12
	s.Angle = 30
	s.SlopeMode = "angle"
	doc = export(s, wordReportFull)
	tri := strings.Index(doc, "В исходном варианте 2 рисунка Б.9")
	if tri < 0 || !strings.Contains(doc, "Коэффициенты принимаем по Б.5, рисунок Б.9") {
		t.Fatal("B.9 origin")
	}
	if strings.Count(doc, "Пример определения нагрузок:") != 1 {
		t.Fatal("one substitution")
	}
	s.Shape = "parapet"
	s.Span = 54
	s.Width = 30
	s.H = 2.8
	s.Angle = 0
	s.RoofHeight = 10
	doc = export(s, wordReportFull)
	if strings.Contains(doc, "Источник температуры января") || strings.Contains(doc, "ce / ct / γf") {
		t.Fatal("parapet climate")
	}
	for _, term := range []string{"Коэффициент сноса снега ce", "Термический коэффициент ct", "Коэффициент надёжности по нагрузке γf"} {
		if !strings.Contains(doc, term) {
			t.Fatal(term)
		}
	}
	// Main equations use the shared numbered OMML marker. Substitutions do not.
	nums := regexp.MustCompile("    \\(([0-9]+)\\)</m:t>").FindAllStringSubmatch(doc, -1)
	if len(nums) < 10 {
		t.Fatal("not enough numbered equations", len(nums))
	}
	for i, v := range nums {
		if v[1] != strconv.Itoa(i+1) {
			t.Fatal("equation numbering", v, i)
		}
	}
	s.Shape = "flat"
	s.H = 0
	s.Span = 30
	s.RoofHeight = 15
	s.RightRoof = &SnowRoofPart{Shape: "flat", Span: 24, Width: 30, RoofHeight: 10, SlopeMode: "angle"}
	for _, gap := range []float64{0, 1, 2} {
		s.StepGap = gap
		for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
			doc = export(s, mode)
			if gap == 2 {
				if !strings.Contains(doc, "Разрыв δ=2 м превышает 1,5 м") || !strings.Contains(doc, "снеговой мешок у перепада вследствие такого переноса не образуется") {
					t.Fatal("gap reason")
				}
			} else if strings.Contains(doc, "превышает 1,5 м") {
				t.Fatal("wrong gap note", gap)
			}
			if mode == wordReportFull && gap == 1 && !strings.Contains(doc, "Разрыв не входит в площадь нижнего покрытия") {
				t.Fatal("gap area")
			}
			if mode == wordReportFull && gap < 1.5 && !strings.Contains(doc, "h₅ — высоту перепада, ограниченную 8 м") {
				t.Fatal(fmt.Sprintf("B.5 notation, gap=%g", gap))
			}
		}
	}
}
