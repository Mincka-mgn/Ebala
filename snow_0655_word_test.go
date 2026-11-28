package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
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
	for _, term := range []string{"4 → 1,5", "5,6 → 2,1", "6 → 1,24", "8,4 → 1,73", "Sпониж, кПа", "Размер вдоль снегопереноса L", "Высота парапета h"} {
		if !strings.Contains(a, term) || !strings.Contains(b, term) {
			t.Fatalf("missing shared result %q", term)
		}
	}
	for _, term := range []string{"Нормативное основание:", "По (Б.5):", "По (Б.6):", "В принятой трактовке Б.13(в)"} {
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
