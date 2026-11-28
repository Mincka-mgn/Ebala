package main

import (
	"archive/zip"
	"bytes"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test0654ParapetFigures(t *testing.T) {
	for _, l := range []float64{1, 4, 4.01, 90, 1000} {
		s := sampleSnow("parapet")
		s.Span, s.Width, s.H, s.Ground, s.Angle, s.Rise, s.RoofHeight = l, 1, 2, 1.5, 0, 0, 0
		result, err := SnowCompute(s)
		if err != nil {
			t.Fatal(err)
		}
		geom, err := snowRoofImage(result)
		if err != nil {
			t.Fatal(err)
		}
		im, err := png.Decode(bytes.NewReader(geom))
		if err != nil || im.Bounds().Dx() != 1400 {
			t.Fatalf("geometry %v", err)
		}
		for i, c := range result.Cases {
			p, err := snowParapetPlotLayout(result, c)
			if err != nil {
				t.Fatal(err)
			}
			if len(p.points) > 3 || len(p.points) < 2 || p.points[0].X != 0 || p.points[len(p.points)-1].X != l || p.x[0] != 100 || p.x[len(p.x)-1] != 1300 {
				t.Fatalf("layout L=%g case %d: %+v", l, i, p)
			}
			if len(p.points) == 3 && (p.x[1] < 500 || p.x[1] > 900) {
				t.Fatal("short zone not enlarged")
			}
			for j, pt := range p.points {
				if math.Abs(snowMuAt(c, pt.X)-pt.Mu) > 1e-8 {
					t.Fatalf("ordinate changed at %g", pt.X)
				}
				if j > 0 && pt.X <= p.points[j-1].X {
					t.Fatal("duplicate physical point")
				}
			}
			b, err := snowParapetEpureImage(result, c, 1, "кПа")
			if err != nil {
				t.Fatal(err)
			}
			im, err = png.Decode(bytes.NewReader(b))
			if err != nil || im.Bounds().Dy() != 470 {
				t.Fatalf("epure %v", err)
			}
			if l == 90 && os.Getenv("EBALA_QA_PREVIEW") != "" {
				dir := os.Getenv("EBALA_QA_PREVIEW")
				if err = os.WriteFile(filepath.Join(dir, "geometry.png"), geom, 0644); err != nil {
					t.Fatal(err)
				}
				if err = os.WriteFile(filepath.Join(dir, "epure_"+decimalInput(float64(i+1), 0)+".png"), b, 0644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func Test0654ParapetWordNoRoofHeight(t *testing.T) {
	s := sampleSnow("parapet")
	s.Span, s.Width, s.H, s.Ground, s.Angle, s.Rise, s.RoofHeight = 90, 1, 2, 1.5, 0, 0, 0
	out, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "parapet.docx")
	if err = ExportSnowWord(out, path); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	for _, f := range z.File {
		if f.Name != "word/document.xml" {
			continue
		}
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		xml := string(b)
		if strings.Contains(xml, "Высота до конька H") || !strings.Contains(xml, "Размер вдоль снегопереноса L") || !strings.Contains(xml, "Размер поперёк снегопереноса B") {
			t.Fatal("wrong geometry fields")
		}
		return
	}
	t.Fatal("missing document.xml")
}
