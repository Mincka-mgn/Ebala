package main

import (
	"archive/zip"
	"io"
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func normsDocXML(t *testing.T, path string) string {
	t.Helper()
	zr, e := zip.OpenReader(path)
	if e != nil {
		t.Fatal(e)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			r, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			defer r.Close()
			b, e := io.ReadAll(r)
			if e != nil {
				t.Fatal(e)
			}
			return string(b)
		}
	}
	t.Fatal("document.xml missing")
	return ""
}
func TestNorms20261127StepGroupsAndWord(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "gable"
	s.Span = 24
	s.Width = 30
	s.RoofHeight = 18
	s.Angle = 25
	s.Ground = 2
	s.RightRoof = &SnowRoofPart{Shape: "gable", Span: 24, Width: 30, RoofHeight: 8, Rise: 12 * math.Tan(10*math.Pi/180), SlopeMode: "angle", Angle: 10}
	s.StepGap = 1.5
	v, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	n1, n2, drift := 0, 0, 0
	for _, x := range snowPresentations(v) {
		if x.RoofGroup == "Верхнее покрытие" {
			n1++
		} else if x.RoofGroup == "Нижнее покрытие" {
			n2++
		} else {
			t.Fatal("missing group", x.Title)
		}
		for _, c := range x.Cases {
			if c.LocalRoof == nil {
				t.Fatal("missing local geometry")
			}
			if c.StepDrift {
				drift++
			}
			normsNear(t, c.Intervals[0].X1, 0)
			normsNear(t, c.Intervals[len(c.Intervals)-1].X2, 24)
		}
	}
	if n1 == 0 || n2 == 0 || drift != 1 {
		t.Fatal(n1, n2, drift)
	}
	exact := "Приведённые в отчёте эпюры снеговых нагрузок предназначены для расчёта несущих конструкций здания. При локальных проверках прогонов покрытия на равномерно распределённую снеговую нагрузку, значения эпюр следует дополнительно умножать на коэффициент 1,1, учитывающий местную неравномерность снегоотложений (требование примечания 4 к п. 10.4 СП 20.13330.2016)."
	for _, m := range []wordReportMode{wordReportBrief, wordReportFull} {
		path := filepath.Join(t.TempDir(), "snow.docx")
		if e := ExportSnowWordMode(v, path, m); e != nil {
			t.Fatal(e)
		}
		xml := normsDocXML(t, path)
		if strings.Count(xml, exact) != 1 {
			t.Error("missing or duplicated purlin rule")
		}
		if strings.Count(xml, snowPairReportNote0664) != 1 {
			t.Error("missing or duplicated ordinary paired-load rule")
		}
		if !strings.Contains(xml, "Местная эпюра снегового мешка является самостоятельным вариантом нижнего покрытия и не прибавляется к его обычным эпюрам.") {
			t.Error("missing explicit B.8 alternative rule")
		}
		if !strings.Contains(xml, "Левый пролёт") || !strings.Contains(xml, "Правый пролёт") {
			t.Fatal("missing groups")
		}
		if strings.Index(xml, exact) > strings.Index(xml, "Исходные данные") {
			t.Fatal("purlin paragraph after calculations")
		}
		if m == wordReportFull && (!strings.Contains(xml, "<m:sSub><m:e><m:r><m:t xml:space=\"preserve\">h</m:t></m:r></m:e><m:sub><m:r><m:t xml:space=\"preserve\">5</m:t></m:r></m:sub></m:sSub>") || !strings.Contains(xml, "<m:d><m:e><m:r><m:t xml:space=\"preserve\">h;8</m:t></m:r></m:e></m:d>")) {
			t.Fatal("missing trace")
		}
	}
	s.StepGap = 1.51
	v, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range v.Cases {
		if c.StepDrift || !strings.Contains(c.RoofGroup, "независимое") {
			t.Fatal(c.Title, c.RoofGroup)
		}
	}
}
