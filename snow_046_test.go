package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test046ShedNormativeVariantsAndHeight(t *testing.T) {
	s := sampleSnow("shed")
	s.Count = 3
	s.Span = 12
	s.Width = 40
	s.RoofHeight = 9
	s.JanuarySet = true
	s.JanuaryTemp = -17
	s.WinterWindSet = true
	s.WinterWind = 5
	first, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(first.Cases) != 2 || len(first.Cases[1].Intervals) != 6 {
		t.Fatalf("Б.7: %d cases, %d parts", len(first.Cases), len(first.Cases[1].Intervals))
	}
	for i, a := range first.Cases[1].Intervals {
		want := 1.4
		if i%2 == 1 {
			want = .6
		}
		if math.Abs(a.Mu-want) > 1e-12 {
			t.Fatalf("interval %d: got %.3g need %.3g", i, a.Mu, want)
		}
	}
	if math.Abs(first.CE-1) > 1e-12 {
		t.Fatalf("Б.4 should not misuse ordinary wind reduction: ce=%g", first.CE)
	}
	s.RoofHeight = 18
	second, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if math.Abs(first.Q(1.4)-second.Q(1.4)) > 1e-12 {
		t.Fatal("ordinary B.4 load changed just because ridge is taller")
	}
}
func Test046ParapetGeometryAndDrift(t *testing.T) {
	// Independent B.13(b) and agreed B.13(c) reference ordinates.
	// L=10, B=18, h=2, Sg=2: m2=0.462910049886,
	// mu*=3.314550249431; peak=3; b=6.730369777710; background=.2.
	for _, tc := range []struct {
		name            string
		l, b, h, sg     float64
		local, extra    bool
		peak, width, bg float64
	}{
		{"both", 10, 18, 2, 2, true, true, 3, 6.730369777710043, .2},
		{"neither", 10, 18, .8, 2, false, false, 0, 0, 1},
		{"height trigger only", 10, 30, 1.5, 4, false, true, 1.125, 7.5, .925},
		{"length trigger only", 30, 30, .8, 2, false, true, 1.2, 4, .9857142857142858},
		{"strict height", 24, 30, 1.2, 2, true, false, 0, 0, 1},
		{"no increased peak", 30, 30, .5, 2, false, false, 0, 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := sampleSnow("parapet")
			s.Ground = tc.sg
			s.H = tc.h
			s.Span = tc.l
			s.Width = tc.b
			s.Angle = 0
			z, e := SnowCompute(s)
			if e != nil {
				t.Fatal(e)
			}
			b, c, uniform := 0, 0, 0
			for _, q := range z.Cases {
				if strings.Contains(q.Source, "Б.13(в)") {
					c++
					if len(q.Intervals) != 2 || math.Abs(q.Intervals[0].Mu-tc.peak) > 1e-10 || math.Abs(q.Intervals[0].X2-tc.width) > 1e-10 || math.Abs(q.Intervals[0].endMu()-tc.bg) > 1e-10 || math.Abs(q.Intervals[1].Mu-tc.bg) > 1e-10 {
						t.Fatal("B.13(c) ordinates", q.Intervals)
					}
				} else if strings.Contains(q.Title, "Местная нагрузка у парапета") && strings.Contains(q.Source, "Б.13") {
					b++
					want := math.Min(3, 2*tc.h/tc.sg)
					if len(q.Intervals) != 2 || math.Abs(q.Intervals[0].Mu-want) > 1e-10 || math.Abs(q.Intervals[0].X2-2*tc.h) > 1e-10 || q.Intervals[0].endMu() != 1 || q.Intervals[1].Mu != 1 {
						t.Fatal("B.13(b) ordinates", q.Intervals)
					}
				} else if strings.Contains(q.Title, "Основная нагрузка") && strings.Contains(q.Source, "Б.13") {
					uniform++
					if len(q.Intervals) != 1 || q.Intervals[0].Mu != 1 || q.Intervals[0].X2 != tc.l {
						t.Fatal("uniform", q.Intervals)
					}
				} else {
					t.Fatal("unexpected scheme", q)
				}
			}
			if (b == 1) != tc.local || (c == 1) != tc.extra || b > 1 || c > 1 || ((uniform == 1) != (!tc.local && !tc.extra)) {
				t.Fatal("wrong scheme applicability", b, c, uniform)
			}
		})
	}
}
func Test046ApprovedSnowAssets(t *testing.T) {
	for _, f := range []string{"snow_B13_parapet.png", "snow_B14_full.png", "snow_B15_full.png", "snow_B3_lantern_zones_preview.png", "snow_B_shed_roof_H_final_preview.png"} {
		b, e := os.ReadFile(filepath.Join("Resources", "SnowRoofs", f))
		if e != nil || len(b) == 0 {
			t.Fatalf("%s: %v", f, e)
		}
	}
}

func Test046ExportShedAndParapet(t *testing.T) {
	for _, kind := range []string{"shed", "parapet"} {
		s := sampleSnow(kind)
		s.Span = 20
		s.Width = 18
		s.RoofHeight = 12
		s.H = 2
		s.Count = 3
		result, e := SnowCompute(s)
		if e != nil {
			t.Fatal(kind, e)
		}
		dir := t.TempDir()
		doc := filepath.Join(dir, "report.docx")
		if e := ExportSnowWord(result, doc); e != nil {
			t.Fatalf("%s Word: %v", kind, e)
		}
		for _, path := range []string{doc} {
			f, e := os.Stat(path)
			if e != nil || f.Size() < 1000 {
				t.Fatalf("%s output %v", path, e)
			}
		}
	}
}

func Test046WideSkylightDrift(t *testing.T) {
	s := sampleSnow("skylight")
	s.Span = 68
	s.SkylightWidth = 6
	s.Width = 20
	s.H = 2
	s.Angle = 0
	s.Rise = 0
	result, e := SnowCompute(s)
	if e != nil {
		t.Fatalf("wide flat skylight must calculate B.8 variant, not block: %v", e)
	}
	n := 0
	for _, c := range result.Cases {
		if strings.Contains(c.Title, "Дополнительное местное") {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("expected two additional spillover directions, got %d of %d", n, len(result.Cases))
	}
}
