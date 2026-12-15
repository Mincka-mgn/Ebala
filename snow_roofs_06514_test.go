package main

import (
	"archive/zip"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func qaRoof(t *testing.T, s SnowCalc) SnowCalc {
	t.Helper()
	a, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	l := s.Span
	if s.Shape == "multi_gable" || s.Shape == "multi_vault" || s.Shape == "shed" {
		l *= float64(s.Count)
	}
	for _, v := range snowPresentations(a) {
		for _, c := range v.Cases {
			x := 0.
			for _, p := range c.Intervals {
				if math.Abs(p.X1-x) > 1e-7*l || p.X2 <= p.X1 || !num(p.Mu) || !num(p.endMu()) || p.Mu < 0 || p.endMu() < 0 {
					t.Fatalf("%s / %s: invalid interval %+v after %g", s.Shape, c.Title, p, x)
				}
				x = p.X2
			}
			if math.Abs(x-l) > 1e-7*l {
				t.Fatalf("%s / %s: end=%g expected %g", s.Shape, c.Title, x, l)
			}
		}
	}
	return a
}
func qaRoofMu(t *testing.T, c SnowCase, x, want float64) {
	t.Helper()
	for _, p := range c.Intervals {
		if x >= p.X1 && x < p.X2 {
			if math.Abs(p.muAt(x)-want) > 1e-9 {
				t.Fatalf("%s x=%g got=%g want=%g", c.Title, x, p.muAt(x), want)
			}
			return
		}
	}
	t.Fatalf("no coverage x=%g in %s", x, c.Title)
}
func qaFindRoofCases(s SnowCalc, part string) []SnowCase {
	a := []SnowCase{}
	for _, c := range s.Cases {
		if strings.Contains(c.Title, part) {
			a = append(a, c)
		}
	}
	return a
}
func Test06514Lantern(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "skylight"
	s.RightRoof = nil
	s.Span = 24
	s.Width = 30
	s.SkylightWidth = 6
	s.H = 2
	s.Ground = 1
	s.Angle = 5
	s.LanternRise = 0
	for _, v := range []struct{ h, f, sg, b1, m2, m3 float64 }{
		{2, 0, 1, 2, 1 + .6/9, 2.5},
		{.6, 1.5, 1, 1.35, 1 + .6/9, 1.8},
		{2, 2, 1, 2, 1 + .6/9, 2.5},
		{20, 0, 1, 9, 1 + .6/9, 1 + 3./9},
		{.5, 0, 4, .5, 1 + .6/9, .375},
		{1, 0, .5, 1, 1 + .6/9, 4},
	} {
		s.H, s.LanternRise, s.Ground = v.h, v.f, v.sg
		p := snowLanternFactors(s)
		if math.Abs(p.b1-v.b1) > 1e-10 || math.Abs(p.mu2-v.m2) > 1e-10 || math.Abs(p.mu3-v.m3) > 1e-10 {
			t.Fatalf("h/f/sg %v -> %+v", v, p)
		}
		got := qaRoof(t, s)
		views := snowPresentations(got)
		expected := 6
		if v.m3 < 1 {
			expected = 9
		}
		if len(views) != expected {
			t.Fatalf("views %d expected %d", len(views), expected)
		}
		for i, vw := range views {
			if len(vw.Cases) != 3 || strings.Join(vw.Zones, "") != "ABC" || !strings.HasPrefix(vw.Title, fmt.Sprintf("Загружение %d.", i+1)) {
				t.Fatal(vw.Title, vw.Zones)
			}
			if i < 2 || i == 6 {
				qaRoofMu(t, vw.Cases[1], 12, 1)
			}
			if i >= 2 && i != 6 {
				left := (i >= 2 && i <= 5 && (i-2)%2 == 0) || i == 7
				for _, c := range vw.Cases {
					qaRoofMu(t, c, 12, 0)
					if left {
						qaRoofMu(t, c, 23, 0)
					} else {
						qaRoofMu(t, c, 1, 0)
					}
				}
			}
		}
		qaRoofMu(t, views[0].Cases[0], 1, 1)
		qaRoofMu(t, views[0].Cases[2], 1, p.mu2)
		qaRoofMu(t, views[0].Cases[2], 12, .8)
		qaRoofMu(t, views[1].Cases[0], 12, p.mu3)
		qaRoofMu(t, views[1].Cases[2], 12, 0)
		qaRoofMu(t, views[1].Cases[2], 9-p.b1/2, p.mu3)
		if v.m3 < 1 {
			qaRoofMu(t, views[6].Cases[0], 12, 1)
			qaRoofMu(t, views[6].Cases[2], 12, 0)
			qaRoofMu(t, views[6].Cases[2], 9-p.b1/2, 1)
			qaRoofMu(t, views[7].Cases[2], 9-p.b1/2, 1)
			qaRoofMu(t, views[8].Cases[2], 15+p.b1/2, 1)
		}
	}
	// Wide flat slope b=24 is a strict boundary for the B.8 alternative.
	s.H = 2
	s.Ground = 1
	s.LanternRise = 0
	s.Angle = 0
	s.Rise = 0
	for _, l := range []float64{53.99, 54, 54.01, 68} {
		s.Span = l
		got := qaRoof(t, s)
		n := len(qaFindRoofCases(got, "Дополнительное местное"))
		want := 0
		if l > 54 {
			want = 2
		}
		if n != want {
			t.Fatal(l, n, want)
		}
	}
}
func Test06514MultiGable(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "multi_gable"
	s.RightRoof = nil
	s.Span = 25
	s.Width = 110
	s.Ground = 1
	for n := 2; n <= 12; n++ {
		s.Count = n
		for _, angle := range []float64{0, 14.99, 15, 15.01, 19.99, 20, 20.01, 29.99, 30, 30.01, 60, 75} {
			s.Angle = angle
			got := qaRoof(t, s)
			var factual []SnowCase
			for _, c := range got.Cases {
				if len(c.Boundary) == 0 {
					factual = append(factual, c)
				}
			}
			got.Cases = factual
			qaRoofMu(t, got.Cases[0], 1, 1)
			uneven := qaFindRoofCases(got, "Неравномерная (вариант")
			if (len(uneven) == 1) != (angle >= 15) {
				t.Fatal(n, angle, "B.8", len(uneven))
			}
			if len(uneven) > 0 {
				for j := 0; j < n; j++ {
					for k := 0; k < 4; k++ {
						want := .6
						if n == 2 {
							if (j == 0 && k >= 2) || (j == 1 && k < 2) {
								want = 1.4
							}
						} else if k == 0 || k == 3 {
							want = 1.4
						}
						qaRoofMu(t, uneven[0], (float64(j)+(float64(k)+.5)/4)*s.Span, want)
					}
				}
			}
			triangles := qaFindRoofCases(got, "Вариант по рисунку Б.9")
			if (len(triangles) == 1) != (angle >= 30) {
				t.Fatal(n, angle, "B.9")
			}
			if len(triangles) > 0 {
				for j := 0; j < n; j++ {
					for k := 0; k < 4; k++ {
						x := float64(j)*s.Span + float64(k)*s.Span/4
						qaRoofMu(t, triangles[0], x, math.Abs(2-float64(k)))
					}
				}
			}
			pair := qaFindRoofCases(got, "два смежных ската")
			phases := minInt(2, n-1)
			full := 1
			if angle >= 15 {
				full++
			}
			if angle >= 30 {
				full++
			}
			if angle > 20 && len(pair) != phases*full {
				t.Fatal(n, angle, "all partial variants", len(pair), phases*full)
			}
			if angle > 20 {
				pair = pair[:phases]
			}
			if angle > 20 {
				if len(pair) != minInt(2, n-1) {
					t.Fatal(n, angle, len(pair))
				}
			} else if len(pair) != 0 {
				t.Fatal(n, angle, "partial")
			}
			for i, c := range pair {
				for j := 0; j < n; j++ {
					for k := 0; k < 2; k++ {
						want := 0.
						for seam := i; seam < n-1; seam += 2 {
							if j == seam && k == 1 || j == seam+1 && k == 0 {
								want = 1
							}
						}
						qaRoofMu(t, c, (float64(j)+float64(k)/2+.25)*s.Span, want)
					}
				}
			}
			large := qaFindRoofCases(got, "по пролётам")
			// Only the alternating titles, not the uniform case.
			count := 0
			for _, c := range large {
				if strings.Contains(c.Title, "0,9") {
					count++
					for j := 0; j < n; j++ {
						want := .9
						if (j+count-1)%2 == 1 {
							want = 1.1
						}
						qaRoofMu(t, c, (float64(j)+.5)*s.Span, want)
					}
				}
			}
			expected := 0
			if n*25 > 100 && angle < 15 {
				expected = 2
			}
			if count != expected {
				t.Fatal(n, angle, count, expected)
			}
		}
	}
	s.Count = 5
	s.Angle = 10
	for _, b := range []float64{99.99, 100, 100.01} {
		s.Width = b
		got := qaRoof(t, s)
		n := len(qaFindRoofCases(got, "0,9/1,1")) + len(qaFindRoofCases(got, "1,1/0,9"))
		want := 0
		if b > 100 {
			want = 2
		}
		if n != want {
			t.Fatal(b, n, want)
		}
	}
}
func Test06514MultiVaultAndShed(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "multi_vault"
	s.RightRoof = nil
	s.Span = 24
	s.Ground = 1
	s.Width = 35
	for n := 2; n <= 12; n++ {
		s.Count = n
		limit := s.Span * (.5 * math.Tan(10*math.Pi/180))
		for _, f := range []float64{limit - .0001, limit, limit + .0001, 2.3999, 2.4, 2.4001, 7, 12} {
			s.Rise = f
			got := qaRoof(t, s)
			ntri := len(qaFindRoofCases(got, "Снег в ендовах"))
			want := 0
			if f > s.Span*.1 {
				want = 1
			}
			if ntri != want {
				t.Fatal(n, f, ntri, want)
			}
			partial := qaFindRoofCases(got, "смежные своды через пролёт")
			want = 0
			if f > limit {
				want = minInt(2, n-1)
			}
			phases := want
			if f > s.Span*.1 {
				want *= 2
			}
			if len(partial) != want {
				t.Fatal(n, f, len(partial), want)
			}
			for i, c := range partial {
				phase := i
				if phases > 0 {
					phase = i % phases
				}
				for j := 0; j < n; j++ {
					for k := 0; k < 2; k++ {
						want := 0.
						for seam := phase; seam < n-1; seam += 2 {
							if j == seam && k == 1 || j == seam+1 && k == 0 {
								want = 1
							}
						}
						// At the centre of either half of the triangular full
						// variant μ=1; also check the quarter of a half below.
						x := (float64(j) + float64(k)/2 + .25) * s.Span
						qaRoofMu(t, c, x, want)
						if i >= phases && want > 0 {
							want2 := 1.5
							if k == 1 {
								want2 = .5
							}
							qaRoofMu(t, c, (float64(j)+float64(k)/2+.125)*s.Span, want2)
						}
					}
				}
			}
		}
	}
	s.Shape = "shed"
	s.Angle = 0
	s.Rise = 0
	for n := 2; n <= 12; n++ {
		s.Count = n
		got := qaRoof(t, s)
		if len(got.Cases) != 2 {
			t.Fatal(n, len(got.Cases))
		}
		for j := 0; j < n; j++ {
			qaRoofMu(t, got.Cases[0], (float64(j)+.25)*s.Span, 1)
			qaRoofMu(t, got.Cases[1], (float64(j)+.25)*s.Span, 1.4)
			qaRoofMu(t, got.Cases[1], (float64(j)+.75)*s.Span, .6)
		}
	}
}
func Test06514Word(t *testing.T) {
	dir := t.TempDir()
	if d := os.Getenv("EBALA_QA_WORD"); d != "" {
		dir = d
		if e := os.MkdirAll(dir, 0755); e != nil {
			t.Fatal(e)
		}
	}
	for _, kind := range []string{"skylight", "multi_gable", "multi_vault", "shed"} {
		s := defaultSnowCalc()
		s.Shape = kind
		s.Count = 5
		s.Span = 24
		s.Width = 36
		s.Ground = 1
		s.Rise = 3
		s.Angle = 30
		s.H = .6
		s.LanternRise = 1.5
		s.SkylightWidth = 6
		s.RoofHeight = 20
		s.RightRoof = nil
		got := qaRoof(t, s)
		for _, mode := range []string{"brief", "full"} {
			path := filepath.Join(dir, kind+"_"+mode+".docx")
			m := wordReportBrief
			if mode == "full" {
				m = wordReportFull
			}
			if e := ExportSnowWordMode(got, path, m); e != nil {
				t.Fatal(e)
			}
			zr, e := zip.OpenReader(path)
			if e != nil {
				t.Fatal(e)
			}
			doc := ""
			for _, f := range zr.File {
				if f.Name == "word/document.xml" {
					r, e := f.Open()
					if e != nil {
						t.Fatal(e)
					}
					b, e := io.ReadAll(r)
					r.Close()
					if e != nil {
						t.Fatal(e)
					}
					doc = string(b)
				}
			}
			zr.Close()
			for i := range snowDisplayViews(got) {
				if !strings.Contains(doc, fmt.Sprintf("Загружение %d.", i+1)) {
					t.Fatal(kind, mode, "missing numbered heading", i)
				}
			}
			if kind == "skylight" && (!strings.Contains(doc, "Зоны A, B, C одного загружения действуют одновременно") || !strings.Contains(doc, "Подъём покрытия фонаря")) {
				t.Fatal("lantern report missing geometry or concurrence")
			}
			if mode == "full" && kind == "multi_vault" && (strings.Contains(doc, "Симметричная схема Б.2") || !strings.Contains(doc, "Б.6, рисунок Б.9")) {
				t.Fatal("wrong vault report formulas")
			}
		}
	}
}
