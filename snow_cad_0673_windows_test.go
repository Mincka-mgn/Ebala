//go:build windows

package main

import (
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"testing"
)

func Test0673CADLabelClearance(t *testing.T) {
	for _, shape := range []string{"flat", "mono", "gable", "vault", "skylight", "shed", "multi_gable", "multi_vault", "parapet", "dome", "cone"} {
		t.Run(shape, func(t *testing.T) {
			v := snowInputSketch{shape: shape, height: "27,389", span: "123,456", width: "234,567", slope: "19,876", a: "12,345", hf: "2,678", ff: "4,368", count: "12", angle: true, suffix: "₂"}
			if shape == "vault" || shape == "dome" || shape == "multi_vault" {
				v.angle = false
				v.slope = "4,368"
			}
			f, err := snowCADFigure0673(v)
			if err != nil {
				t.Fatal(err)
			}
			// Rasterise captions on white independently. A three-pixel
			// safety strip around actual glyphs must contain no CAD ink.
			b := f.img.Bounds()
			captions := image.NewRGBA(b)
			draw.Draw(captions, b, &image.Uniform{color.White}, image.Point{}, draw.Src)
			if err = snowRenderPlatformText(captions, f.captions); err != nil {
				t.Fatal(err)
			}
			for y := 0; y < b.Dy(); y++ {
				for x := 0; x < b.Dx(); x++ {
					p := captions.RGBAAt(x, y)
					if p.R == 255 && p.G == 255 && p.B == 255 {
						continue
					}
					for dy := -3; dy <= 3; dy++ {
						for dx := -3; dx <= 3; dx++ {
							q := image.Pt(x+dx, y+dy)
							if !q.In(b) {
								t.Fatalf("clipped glyph %v", q)
							}
							c := f.img.RGBAAt(q.X, q.Y)
							if c.R != 255 || c.G != 255 || c.B != 255 {
								t.Fatalf("caption touches line at %v", q)
							}
						}
					}
				}
			}
			if dir := os.Getenv("EBALA_CAD_PREVIEWS"); dir != "" {
				png, err := f.png()
				if err != nil {
					t.Fatal(err)
				}
				if err = os.WriteFile(filepath.Join(dir, shape+"_long.png"), png, 0644); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
