package main

import (
	"math"
	"strings"
	"testing"
)

func Test0658ExactB2(t *testing.T) {
	for _, f := range []float64{1, 3, 5, 10} {
		s := sampleSnow("vault")
		s.Span = 20
		s.Rise = f
		out, e := SnowCompute(s)
		if e != nil {
			t.Fatal(e)
		}
		var a, b SnowCase
		for _, c := range out.Cases {
			if strings.HasPrefix(c.Title, "2. Несимметричная") {
				a = c
			}
			if strings.HasPrefix(c.Title, "3. Несимметричная") {
				b = c
			}
		}
		if len(a.Intervals) > 6 || len(a.Intervals) < 2 || len(b.Intervals) != len(a.Intervals) {
			t.Fatalf("f=%g %+v", f, a)
		}
		R := s.Span*s.Span/(8*f) + f/2
		near := func(g, w float64) {
			if math.Abs(g-w) > 1e-9 {
				t.Fatalf("f=%g got %.12g want %.12g", f, g, w)
			}
		}
		if R*.5 < s.Span/2 {
			near(snowMuAt(a, s.Span/2-R*.5), 2)
			near(snowMuAt(a, s.Span/2+R*.5), 1)
			near(out.MaxMu(a), 2)
		}
		if R*math.Sin(math.Pi/3) < s.Span/2 {
			near(snowMuAt(a, s.Span/2-R*math.Sin(math.Pi/3)), 0)
		}
		near(snowMuAt(a, s.Span/2), 0)
		for i := 0; i <= 100; i++ {
			x := s.Span * float64(i) / 100
			near(snowMuAt(a, x), snowMuAt(b, s.Span-x))
		}
		if _, ok := snowExactProfile(a); !ok {
			t.Fatal("no exact profile")
		}
	}
}
func Test0658ExactB9(t *testing.T) {
	for _, shape := range []string{"multi_gable", "multi_vault"} {
		s := sampleSnow(shape)
		s.Span = 20
		s.Count = 3
		s.Angle = 30
		s.Rise = 3
		out, e := SnowCompute(s)
		if e != nil {
			t.Fatal(e)
		}
		found := false
		for _, c := range out.Cases {
			if strings.Contains(c.Title, "Вариант по рисунку Б.9") || strings.Contains(c.Title, "Снег в ендовах") {
				found = true
				if len(c.Intervals) != 6 || out.MaxMu(c) != 2 {
					t.Fatal(c)
				}
				for i := 0; i < 3; i++ {
					x := 20 * float64(i)
					if snowMuAt(c, x) != 2 || snowMuAt(c, x+5) != 1 || snowMuAt(c, x+10) != 0 || snowMuAt(c, x+15) != 1 {
						t.Fatal(c)
					}
				}
			}
		}
		if !found {
			t.Fatal(shape)
		}
	}
}
func Test0658B1AndLargeWarning(t *testing.T) {
	s := sampleSnow("gable")
	s.Span = 120
	s.Width = 101
	s.Angle = 5
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(out.Cases) < 3 || !strings.Contains(out.Cases[1].Title, "Обязательная") || out.Cases[1].Intervals[0].Mu != .75 || out.Cases[1].Intervals[1].Mu != 1.25 {
		t.Fatal(out.Cases)
	}
	s.Span = 20
	s.Width = 30
	s.Angle = 45
	out, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	found := 0
	for _, c := range out.Cases {
		if strings.Contains(c.Title, "0,9/1,1") {
			found++
			if math.Abs(c.Intervals[0].Mu+c.Intervals[1].Mu-2) > 1e-12 {
				t.Fatal(c)
			}
		}
	}
	if found != 2 {
		t.Fatal(found)
	}
	s.Angle = 20
	s.RidgeEquipment = true
	out, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	found = 0
	for _, c := range out.Cases {
		if strings.Contains(c.Title, "Накопление у конька") {
			found++
			if snowMuAt(c, s.Span/2-.1) == 1.4 && snowMuAt(c, s.Span/2+.1) == 1.4 {
				t.Fatal(c)
			}
		}
	}
	if found != 2 {
		t.Fatal(found)
	}
	s.Shape = "multi_vault"
	s.Count = 6
	s.Width = 101
	if snowLargeRoofWarning(s) == "" {
		t.Fatal("total dimensions")
	}
	s.Width = 100
	if snowLargeRoofWarning(s) != "" {
		t.Fatal("strict limit")
	}
	s.Shape = "cone"
	s.Span = 101
	s.Width = 1
	if snowLargeRoofWarning(s) == "" {
		t.Fatal("round plan")
	}
	s.Shape = "gable"
	if snowLargeRoofWarning(s) != "" {
		t.Fatal("B.1 exception")
	}
}
