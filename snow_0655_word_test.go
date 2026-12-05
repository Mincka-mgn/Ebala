package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readSnowWord0655(t *testing.T, path string) (string, map[string][]byte) {
	t.Helper()
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var doc string
	img := map[string][]byte{}
	for _, f := range z.File {
		if f.Name != "word/document.xml" && !strings.HasPrefix(f.Name, "word/media/") {
			continue
		}
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(r)
		r.Close()
		if e != nil {
			t.Fatal(e)
		}
		if f.Name == "word/document.xml" {
			doc = string(b)
			dec := xml.NewDecoder(bytes.NewReader(b))
			for {
				_, e := dec.Token()
				if e == io.EOF {
					break
				}
				if e != nil {
					t.Fatal(e)
				}
			}
		} else {
			img[f.Name] = b
		}
	}
	if doc == "" {
		t.Fatal("no document")
	}
	return doc, img
}

func Test0655ParapetWordModes(t *testing.T) {
	s := sampleSnow("parapet")
	s.Span, s.Width, s.H, s.Ground, s.Angle, s.Rise, s.RoofHeight = 90, 1, 2, 1.5, 0, 0, 0
	s.JanuarySet = true
	s.JanuaryTemp = -10
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	if v := os.Getenv("EBALA_QA_WORD"); v != "" {
		dir = v
	}
	short, long := filepath.Join(dir, "parapet_brief.docx"), filepath.Join(dir, "parapet_full.docx")
	if e = ExportSnowWordMode(out, short, wordReportBrief); e != nil {
		t.Fatal(e)
	}
	if e = ExportSnowWordMode(out, long, wordReportFull); e != nil {
		t.Fatal(e)
	}
	a, ai := readSnowWord0655(t, short)
	b, bi := readSnowWord0655(t, long)
	if len(ai) != len(bi) || len(ai) != len(out.Cases)+1 {
		t.Fatal("wrong image count")
	}
	for k, v := range ai {
		if !bytes.Equal(v, bi[k]) {
			t.Fatalf("changed epure %s", k)
		}
	}
	for _, term := range []string{"4 → 1,5", "5,6 → 2,1", "6 → 1,235", "8,4 → 1,729", "Sпониж, кПа", "Размер вдоль снегопереноса L", "Высота парапета h"} {
		if !strings.Contains(a, term) || !strings.Contains(b, term) {
			t.Fatalf("missing shared result %q", term)
		}
	}
	for _, term := range []string{"Нормативное основание:", "По (Б.5):", "Определяем ширину зоны по формуле (Б.6)", "В принятой расчётной трактовке Б.13(в)"} {
		if strings.Contains(a, term) || !strings.Contains(b, term) {
			t.Fatalf("wrong detail %q", term)
		}
	}
	for _, doc := range []string{a, b} {
		if strings.Contains(doc, "Высота до конька H") || strings.Contains(doc, "<w:trPr><w:tblHeader/><w:cantSplit/></w:trPr><w:trPr>") {
			t.Fatal("invalid report content")
		}
	}
	if len(a) >= len(b) {
		t.Fatal("brief report not shorter")
	}
	// A stored older result cannot be silently rederived using current code.
	old := out.Cases[1]
	old.Intervals[0].Mu = 9
	if snowParapetWordCurrent(out, old) {
		t.Fatal("old case accepted as current")
	}
}

func Test0655GeneralSnowWordModes(t *testing.T) {
	s := sampleSnow("gable")
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	aPath, bPath := filepath.Join(dir, "brief.docx"), filepath.Join(dir, "full.docx")
	if e = ExportSnowWordMode(out, aPath, wordReportBrief); e != nil {
		t.Fatal(e)
	}
	if e = ExportSnowWordMode(out, bPath, wordReportFull); e != nil {
		t.Fatal(e)
	}
	a, ai := readSnowWord0655(t, aPath)
	b, bi := readSnowWord0655(t, bPath)
	if len(ai) != len(bi) || len(ai) < 2 {
		t.Fatal("lost figures")
	}
	for k, v := range ai {
		if !bytes.Equal(v, bi[k]) {
			t.Fatal("different figures")
		}
	}
	if strings.Contains(a, "Расчётные формулы и коэффициенты") || !strings.Contains(b, "Расчётные формулы и коэффициенты") {
		t.Fatal("wrong mode")
	}
	if !strings.Contains(a, "Числовые значения по участкам покрытия") {
		t.Fatal("missing loads")
	}
}

func Test068ParapetWordSample(t *testing.T) {
	s := sampleSnow("parapet")
	// The discussion fixes L, h and Sg. B=30 m explicitly selects m2=0.4.
	s.Span, s.Width, s.H, s.Ground, s.Angle, s.Rise, s.RoofHeight = 54, 30, 2.8, 1.5, 0, 0, 0
	s.Region = "III"
	s.JanuarySet = true
	s.JanuaryTemp = -10
	out, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	q := snowParapetB8(out)
	if !word68Close(q.raw, 8.714285714285714) || !word68Close(q.peak, 4.5) || !word68Close(q.width, 13.49433962264151) {
		t.Fatalf("unexpected baseline arithmetic: %+v", q)
	}
	if len(out.Cases) != 2 {
		t.Fatal("expected 2 cases")
	}
	if word68Number(q.raw, 3) != "8,714" || word68Number(q.peak, 3) != "4,5" || word68Number(-0.0000001, 3) == "-0" {
		t.Fatal("numeric presentation")
	}
	a, b := word68Boundary(1.20001, 1.2, 3)
	if a == b {
		t.Fatal("comparison precision")
	}
	dir := t.TempDir()
	if v := os.Getenv("EBALA_QA_068"); v != "" {
		dir = v
	}
	short, long := filepath.Join(dir, "parapet_068_brief.docx"), filepath.Join(dir, "parapet_068_full.docx")
	before := fmt.Sprintf("%#v", out.Cases)
	if err = ExportSnowWordMode(out, short, wordReportBrief); err != nil {
		t.Fatal(err)
	}
	if err = ExportSnowWordMode(out, long, wordReportFull); err != nil {
		t.Fatal(err)
	}
	if before != fmt.Sprintf("%#v", out.Cases) {
		t.Fatal("changed stored cases")
	}
	brief, bi := readSnowWord0655(t, short)
	full, fi := readSnowWord0655(t, long)
	if len(bi) != len(fi) || len(bi) != 3 {
		t.Fatal("missing figure")
	}
	for k, v := range bi {
		if !bytes.Equal(v, fi[k]) {
			t.Fatal("figures differ")
		}
	}
	for _, tag := range []string{"<m:f>", "<m:sSub>", "<m:sSup>", "<m:d>", "<m:oMathPara>"} {
		if !strings.Contains(full, tag) || strings.Contains(brief, tag) {
			t.Fatalf("math structure %s", tag)
		}
	}
	for _, v := range []string{"8,714", "4,5", "5,6", "13,494", "6,75", "9,45"} {
		if !strings.Contains(full, v) {
			t.Fatalf("missing value %s", v)
		}
	}
	if !strings.Contains(word68Math("@r{@f{a}{b}}"), "<m:rad>") {
		t.Fatal("root structure")
	}
	if strings.Count(full, snow692Rounding) != 1 || strings.Count(brief, snow692Rounding) != 1 {
		t.Fatal("rounding note")
	}
	if strings.Contains(brief, "Методика расчёта") {
		t.Fatal("brief expanded")
	}
	t.Logf("full/brief: %s; raw=%v peak=%v width=%v background=%v", dir, q.raw, q.peak, q.width, q.background)
}
