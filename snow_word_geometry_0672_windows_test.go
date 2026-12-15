//go:build windows

package main

import (
	"bytes"
	"image"
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func Test0672WordInputGeometry(t *testing.T) {
	s := sampleSnow("gable")
	s.Span, s.Width, s.RoofHeight, s.Angle, s.SlopeMode = 24, 30, 18, 15, "angle"
	s.RightRoof = &SnowRoofPart{Shape: "gable", Span: 18, Width: 30, RoofHeight: 8, Angle: 15, Rise: 9 * math.Tan(15*math.Pi/180), SlopeMode: "angle"}
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	f, e := snowWordInputGeometry(out)
	if e != nil || len(f) != 3 {
		t.Fatal("expected overview and two geometry pictures", e)
	}
	for i, fig := range f {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(fig.data))
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 && cfg.Height != 235 || i > 0 && cfg.Height != 780 {
			t.Fatalf("wrong image size %+v", cfg)
		}
	}
	path := filepath.Join(t.TempDir(), "paired.docx")
	if e = ExportSnowWordMode(out, path, wordReportFull); e != nil {
		t.Fatal(e)
	}
	xml, media := readSnowWord0655(t, path)
	if !strings.Contains(xml, "Левый пролёт: обозначения размеров") || !strings.Contains(xml, "Правый пролёт: обозначения размеров") {
		t.Fatal("missing captions")
	}
	for _, fig := range f {
		found := false
		for _, data := range media {
			if bytes.Equal(data, fig.data) {
				found = true
				break
			}
		}
		if !found {
			t.Fatal("missing geometry figure in DOCX")
		}
	}
	out.RightRoof = nil
	data, e := snowWordInputGeometrySingle(out)
	want, we := snowInputGeometryImage(snowWordSketch(out, ""))
	if e != nil || we != nil || !bytes.Equal(data, want) {
		t.Fatal("single report geometry not current input drawing", e, we)
	}
}
