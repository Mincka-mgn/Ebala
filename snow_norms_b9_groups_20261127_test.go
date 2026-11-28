package main

import (
	"archive/zip"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestNorms20261127B9(t *testing.T) {
	left := snowB8Result{applicable: true, b: 6, peak: 3}
	right := snowB8Result{applicable: true, b: 5, peak: 2.5}
	a, e := snowB9Merge(8, .4, left, right)
	if e != nil {
		t.Fatal(e)
	}
	normsNear(t, a.overlap, 3)
	normsNear(t, a.leftAtOverlap, 1.6)
	normsNear(t, a.rightAtOverlap, 1.58)
	if a.envelope || len(a.intervals) != 3 {
		t.Fatal(a)
	}
	normsNear(t, a.intervals[1].X1, 3)
	normsNear(t, a.intervals[1].X2, 6)
	normsNear(t, a.intervals[1].Mu, 1.6)
	normsNear(t, a.intervals[1].endMu(), 1.58)
	for _, l := range []float64{11, 14} {
		v, e := snowB9Merge(l, .4, left, right)
		if e != nil {
			t.Fatal(e)
		}
		if v.envelope || v.overlap > 0 {
			t.Fatal(v)
		}
		if l > 11 {
			normsNear(t, v.intervals[1].Mu, .2)
		}
	}
	left.b = 12
	a, e = snowB9Merge(8, .4, left, right)
	if e != nil || !a.envelope {
		t.Fatal(e, a)
	}
	for _, x := range []float64{.1, 2, 4, 6, 7.9} {
		l := left.peak + (.2-left.peak)*x/12
		r := .2
		if 8-x < 5 {
			r = right.peak + (.2-right.peak)*(8-x)/5
		}
		want := l
		if r > l {
			want = r
		}
		qaRoofMu(t, SnowCase{Intervals: a.intervals}, x, want)
	}
	right.applicable = false
	a, e = snowB9Merge(15, .4, left, right)
	if e != nil || len(a.intervals) != 2 {
		t.Fatal(e, a)
	}
	normsNear(t, a.intervals[1].Mu, .2)
}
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
	s.RightRoof = &SnowRoofPart{Shape: "gable", Span: 24, Width: 30, RoofHeight: 8, Rise: 2, SlopeMode: "angle", Angle: 10}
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
		if strings.Count(xml, exact) != 1 || strings.Count(xml, snowStepConcurrence) != 1 {
			t.Fatal("missing or duplicated rule")
		}
		if !strings.Contains(xml, "Верхнее покрытие") || !strings.Contains(xml, "Нижнее покрытие") {
			t.Fatal("missing groups")
		}
		if strings.Index(xml, exact) > strings.Index(xml, "Исходные данные") {
			t.Fatal("purlin paragraph after calculations")
		}
		if m == wordReportFull && !strings.Contains(xml, "h₅=min(h;8)") {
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
