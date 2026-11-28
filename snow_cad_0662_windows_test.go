//go:build windows

package main

import (
	"bytes"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test0662CADTemplates(t *testing.T) {
	shapes := map[string]int{"flat": 3, "mono": 5, "gable": 5, "vault": 4, "skylight": 8, "shed": 4, "multi_gable": 6, "multi_vault": 5, "parapet": 3, "dome": 3, "cone": 4}
	for shape, n := range shapes {
		p := snowCADTemplate(shape)
		if len(p) != 5 || len(strings.Split(p[4], ";")) != n {
			t.Fatalf("%s missing dimensions", shape)
		}
		for _, part := range p[1:4] {
			for _, pts := range snowCADPaths(part) {
				for _, a := range pts {
					if a.X < 0 || a.X >= 1400 || a.Y < 0 || a.Y >= 780 {
						t.Fatalf("%s point %v", shape, a)
					}
				}
			}
		}
		v := snowInputSketch{shape: shape, height: "12", span: "24", width: "30", slope: "15", a: "6", hf: "2", ff: "0,5", count: "3", angle: true}
		if shape == "vault" || shape == "multi_vault" || shape == "dome" {
			v.angle = false
			v.slope = "4"
		}
		b, e := snowInputGeometryImage(v)
		if e != nil {
			t.Fatal(shape, e)
		}
		im, e := png.Decode(bytes.NewReader(b))
		if e != nil || im.Bounds().Dx() != map[bool]int{true: 1480, false: 1400}[shape == "skylight"] || im.Bounds().Dy() != 780 {
			t.Fatal(shape, e)
		}
		if dir := os.Getenv("EBALA_CAD_PREVIEWS"); dir != "" {
			if e = os.WriteFile(filepath.Join(dir, shape+".png"), b, 0644); e != nil {
				t.Fatal(e)
			}
		}
	}
	l := snowInputSketch{shape: "skylight", height: "12", span: "24", slope: "20", a: "6", hf: "2", ff: "1", angle: true}
	r := snowInputSketch{shape: "vault", height: "9", span: "18", slope: "3"}
	b, e := snowCADPairOverview(l, r, "2")
	if e != nil {
		t.Fatal(e)
	}
	if dir := os.Getenv("EBALA_CAD_PREVIEWS"); dir != "" {
		if e = os.WriteFile(filepath.Join(dir, "pair.png"), b, 0644); e != nil {
			t.Fatal(e)
		}
	}
}
func Test0662LanternGeometry(t *testing.T) {
	s := SnowCalc{Shape: "skylight", Span: 24, SkylightWidth: 6, RoofHeight: 12, Angle: 20, SlopeMode: "angle", H: 2, LanternRise: 1}
	snowResolveSlope(&s)
	want := 12 * math.Tan(20*math.Pi/180)
	if math.Abs(s.Rise-want) > 1e-8 {
		t.Fatal(s.Rise, want)
	}
	p := SnowRoofPart{Shape: "skylight", Span: s.Span, SkylightWidth: s.SkylightWidth, RoofHeight: s.RoofHeight, Rise: s.Rise, SlopeMode: "height", LanternHeight: s.H, LanternRise: s.LanternRise}
	if math.Abs(p.resolvedAngle()-20) > 1e-8 {
		t.Fatal(p.resolvedAngle())
	}
	if math.Abs(snowEdgeAtAbutment(p, true)-(12-want)) > 1e-8 {
		t.Fatal("edge")
	}
	q := snowContextProfile(p)
	if len(q) != 7 {
		t.Fatal(q)
	}
	v := snowInputSketch{shape: "skylight", span: "24", slope: "20", a: "6", hf: "2", ff: "1", angle: true}
	if !strings.HasPrefix(snowCADLabel(v, "h"), "f = 4,368") {
		t.Fatal(snowCADLabel(v, "h"))
	}
}
