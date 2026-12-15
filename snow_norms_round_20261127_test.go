package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNorms20261127DomeSectors(t *testing.T) {
	for _, f := range []float64{.01, .5 * math.Tan(10*math.Pi/180), .5*math.Tan(10*math.Pi/180) + .00001, .2, .5, .75} {
		for _, obstacles := range []bool{false, true} {
			s := defaultSnowCalc()
			s.Shape = "dome"
			s.Span = 80
			s.Width = 80
			s.Rise = s.Span * f
			s.RoofHeight = 80
			s.DomeObstacles = obstacles
			s.RightRoof = nil
			s.JanuarySet = true
			s.JanuaryTemp = -10
			s.Exposed = true
			v, e := SnowCompute(s)
			if e != nil {
				t.Fatal(e)
			}
			basic := 1
			if f > .05 {
				basic++
				if obstacles {
					basic++
				}
			}
			partial := 0
			if s.Rise > s.Span*(.5*math.Tan(10*math.Pi/180)) {
				partial = basic + 1
			}
			if len(v.Cases) != basic+partial {
				t.Fatalf("f/D=%g obstacles=%t cases=%d want=%d", f, obstacles, len(v.Cases), basic+partial)
			}
			wantCE := .925
			if 2*math.Atan(2*f) > math.Pi/6 {
				wantCE = 1
			}
			normsNear(t, *v.Cases[0].CaseCE, wantCE)
			for i, c := range v.Cases {
				if i > 0 {
					normsNear(t, *c.CaseCE, 1)
				}
				if i < basic {
					if c.Sector != nil {
						t.Fatal("full has sector")
					}
					continue
				}
				if c.Sector == nil {
					t.Fatal("missing sector")
				}
				source := v.Cases[c.Sector.Variant-1]
				if c.Sector.End-c.Sector.Start != 90 && c.Sector.End-c.Sector.Start != 180 {
					t.Fatal(c.Sector)
				}
				_, D, _ := snowCaseBounds(source)
				for _, p := range c.Polar {
					if (p.Beta < c.Sector.Start || p.Beta > c.Sector.End) && !(p.Beta == 360 && c.Sector.Start == 0) {
						normsNear(t, p.Mu, 0)
						continue
					}
					if c.Sector.Variant == 1 {
						normsNear(t, p.Mu, snowMuAt(source, D/2+p.Radius))
						continue
					}
					for _, b := range source.Polar {
						if b.Beta == p.Beta && b.Radius == p.Radius {
							normsNear(t, p.Mu, b.Mu)
							break
						}
					}
				}
				if c.Sector.Variant > 1 {
					if !snowNormSameProfile(c.Intervals, source.Intervals) {
						t.Fatal("meridional cut changed")
					}
					for _, beta := range []float64{44, 45, 90, 135, 136} {
						found := false
						for _, p := range c.Polar {
							if p.Beta == beta {
								found = true
								break
							}
						}
						if !found {
							t.Fatal("angular sample missing", beta)
						}
					}
				}
			}
			data, e := json.Marshal(v)
			if e != nil {
				t.Fatal(e)
			}
			var restored SnowCalc
			if e = json.Unmarshal(data, &restored); e != nil {
				t.Fatal(e)
			}
			normsNear(t, *restored.Cases[0].CaseCE, wantCE)
		}
	}
}
func TestNorms20261127RoundCE(t *testing.T) {
	for _, shape := range []string{"cone", "dome"} {
		for i, d := range []float64{40, 60, 80, 100, 120} {
			for _, temp := range []float64{-10, -5, -4.99} {
				s := defaultSnowCalc()
				s.Shape = shape
				s.Span = d
				s.Width = d
				s.Rise = d * .2
				s.RoofHeight = d
				s.Angle = 35
				s.DomeObstacles = true
				s.JanuarySet = true
				s.JanuaryTemp = temp
				s.Exposed = true
				s.RightRoof = nil
				v, e := SnowCompute(s)
				if e != nil {
					t.Fatal(e)
				}
				want := []float64{.85, .85, .925, 1, 1}[i]
				if temp > -5 || shape == "dome" {
					want = 1
				}
				for j, c := range v.Cases {
					ce := 1.
					if j == 0 {
						ce = want
					}
					if c.CaseCE == nil {
						t.Fatal("missing case CE")
					}
					normsNear(t, *c.CaseCE, ce)
					local := snowCaseCalc(v, c)
					normsNear(t, local.Q(1), v.Ground*v.CT*ce)
					normsNear(t, local.QReduced(1), .5*v.Ground)
					normsNear(t, local.QDesign(1), v.Ground*v.CT*ce*v.Gamma)
				}
			}
		}
	}
}
func TestNorms20261127RoundWord(t *testing.T) {
	s := defaultSnowCalc()
	s.Shape = "dome"
	s.Span = 80
	s.Width = 80
	s.Rise = 8
	s.RoofHeight = 24
	s.DomeObstacles = true
	s.JanuarySet = true
	s.JanuaryTemp = -10
	s.Exposed = true
	s.RightRoof = nil
	v, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	if p := os.Getenv("EBALA_NORMS_WORD"); p != "" {
		dir = p
		if e = os.MkdirAll(dir, 0755); e != nil {
			t.Fatal(e)
		}
	}
	for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
		p := filepath.Join(dir, fmt.Sprintf("dome_%v.docx", mode))
		if e = ExportSnowWordMode(v, p, mode); e != nil {
			t.Fatal(e)
		}
		x := normsDocXML(t, p)
		if !strings.Contains(x, "0,925") || !strings.Contains(x, "ce=1") {
			t.Fatal("case factors missing")
		}
		if strings.Contains(x, "Коэффициент сноса для данного загружения") {
			t.Fatal("repeated per-case CE")
		}
		if mode == wordReportFull && !strings.Contains(x, "0,00375") {
			t.Fatal("missing interpolation")
		}
		if mode == wordReportBrief && !strings.Contains(x, "для остальных загружений ce=1") {
			t.Fatal("missing common factor explanation")
		}
		if !strings.Contains(x, "45°–135°") || !strings.Contains(x, "β=90°") {
			t.Fatal("missing angular description")
		}
		// Independent symmetric polar table uses the reduced full-case factor.
		for i, c := range v.Cases {
			rows := snowWordReservoirRows(v, c)
			if len(rows) == 0 {
				t.Fatal("missing table")
			}
			for _, r := range rows {
				if r[2] == "1" {
					want := v.Ground * v.CT
					if i == 0 {
						want *= .925
					}
					if r[3] != snowWordLoad(want) {
						t.Fatal("incorrect table factor", i, r, want)
					}
				}
			}
		}
	}
}

func Test06916RoundCEUniformity(t *testing.T) {
	for _, d := range []float64{40, 60, 80, 100, 120} {
		for _, f := range []float64{.05, .10, .20} {
			for _, temp := range []float64{-10, -4} {
				for _, exposed := range []bool{true, false} {
					s := defaultSnowCalc()
					s.Shape = "dome"
					s.Span = d
					s.Width = d
					s.Rise = f * d
					s.RoofHeight = d
					s.JanuarySet = true
					s.JanuaryTemp = temp
					s.Exposed = exposed
					s.RightRoof = nil
					s.Terrain = "А"
					z, e := SnowCompute(s)
					if e != nil {
						t.Fatal(e)
					}
					want := 1.
					// Independent geometry: alpha at edge = 2 atan(2f/D).
					// B.2 has mu=1 only up to 30 degrees.
					if 2*math.Atan(2*f) <= math.Pi/6 && temp <= -5 && exposed {
						want = .85 + .00375*math.Max(0, math.Min(40, d-60))
					}
					for j, c := range z.Cases {
						ce := 1.
						if j == 0 {
							ce = want
						}
						if c.CaseCE == nil {
							t.Fatal("missing case coefficient")
						}
						normsNear(t, *c.CaseCE, ce)
						local := snowCaseCalc(z, c)
						normsNear(t, local.Q(1), z.Ground*z.CT*ce)
					}
				}
			}
		}
	}
}
