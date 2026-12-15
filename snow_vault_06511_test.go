package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test06511VaultFormula(t *testing.T) {
	for _, L := range []float64{3, 24, 100} {
		for _, a := range []float64{.01, 5, 10, 19.99, 20, 20.01, 29.99, 30, 30.01, 45, 59.99, 60, 60.01, 75, 90} {
			s := sampleSnow("vault")
			s.Span = L
			s.Rise = L * .5 * math.Tan(a*math.Pi/360)
			s.SlopeMode = "height"
			if a == 20 {
				s.Rise = L * (.5 * math.Tan(10*math.Pi/180))
			}
			if a == 90 {
				s.Rise = L / 2
			}
			got, e := SnowCompute(s)
			if e != nil {
				t.Fatal(L, a, e)
			}
			n := 3
			if a > 20 {
				n = 5
			}
			if len(got.Cases) != n {
				t.Fatalf("L=%g edge=%g cases=%d expected %d", L, a, len(got.Cases), n)
			}
			c := got.Cases[0]
			if got.MaxMu(c) != 1 || len(c.Intervals) > 64 {
				t.Fatalf("peak/size L=%g a=%g n=%d", L, a, len(c.Intervals))
			}
			R := L*L/(8*s.Rise) + s.Rise/2
			exact := func(x float64) float64 {
				t := math.Min(1, math.Abs(x-L/2)/R)
				alpha := math.Asin(t)
				if alpha >= math.Pi/3 {
					return 0
				}
				return math.Cos(1.5 * alpha)
			}
			for i, v := range c.Intervals {
				if v.X2 <= v.X1 || v.Mu < 0 || v.endMu() < 0 || i > 0 && math.Abs(v.X1-c.Intervals[i-1].X2) > 1e-10*L {
					t.Fatal("interval", v)
				}
				for _, x := range []float64{v.X1, v.X2} {
					if math.Abs(v.muAt(x)-exact(x)) > 1e-10 {
						t.Fatal("node", L, a, x, v)
					}
				}
			}
			for i := 0; i <= 4000; i++ {
				x := L * float64(i) / 4000
				if math.Abs(snowMuAt(c, x)-exact(x)) > snowVaultMuTolerance+1e-10 {
					t.Fatal("tolerance", L, a, x)
				}
				if n == 5 && i != 2000 {
					left, right := snowMuAt(got.Cases[1], x), snowMuAt(got.Cases[2], x)
					if math.Abs(left+right-snowMuAt(c, x)) > 1e-10 || i < 2000 && right != 0 || i > 2000 && left != 0 {
						t.Fatal("partial", L, a, x, left, right)
					}
				}
			}
			if a > 60 {
				z := L/2 - R*math.Sin(math.Pi/3)
				if math.Abs(snowMuAt(c, z)) > 1e-10 || snowMuAt(c, z/2) != 0 || snowMuAt(c, L-z/2) != 0 {
					t.Fatal("zero region", a, z)
				}
			}
			if n == 5 {
				if got.MaxMu(got.Cases[1]) != 1 || got.MaxMu(got.Cases[2]) != 1 {
					t.Fatal("partial peaks")
				}
			}
			b, e := json.Marshal(got)
			if e != nil {
				t.Fatal(e)
			}
			var restored SnowCalc
			if e = json.Unmarshal(b, &restored); e != nil || restored.MaxMu(restored.Cases[0]) != 1 {
				t.Fatal("json", e)
			}
		}
	}
}
func Test06511VaultWord(t *testing.T) {
	for _, a := range []float64{10, 45, 75} {
		s := sampleSnow("vault")
		s.Span = 24
		s.Width = 30
		s.Rise = 12 * math.Tan(a*math.Pi/360)
		s.SlopeMode = "height"
		out, e := SnowCompute(s)
		if e != nil {
			t.Fatal(e)
		}
		views := snowPresentations(out)
		want := 2
		if a > 20 {
			want = 3
		}
		if len(views) != want {
			t.Fatal("views", a, len(views))
		}
		if a > 20 && !strings.Contains(views[1].Note, "зеркальном") {
			t.Fatal("mirror note")
		}
		dir := t.TempDir()
		if v := os.Getenv("EBALA_QA_VAULT"); v != "" {
			dir = v
		}
		for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
			name := decimalInput(a, 0) + "_brief.docx"
			if mode == wordReportFull {
				name = decimalInput(a, 0) + "_full.docx"
			}
			path := filepath.Join(dir, name)
			if e = ExportSnowWordMode(out, path, mode); e != nil {
				t.Fatal(e)
			}
			doc, images := readSnowWord0655(t, path)
			reportViews, maskTable := snowCompactReport(out, snowReportViews(out))
			if len(images) != len(reportViews)+1 || !strings.Contains(doc, "зеркальном") || (len(reportViews) < len(views) && maskTable == "") {
				t.Fatal("report", a, len(images))
			}
		}
	}
}
