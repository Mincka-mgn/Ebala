package main

import (
	"math"
	"testing"
)

func Test06516ConeExact(t *testing.T) {
	for _, a := range []float64{6.99, 7, 7.01, 20, 20.01, 29.99, 30, 30.01, 45, 59.99, 60, 60.01, 75} {
		s := sampleSnow("cone")
		s.Span = 24
		s.RoofHeight = 60
		s.Angle = a
		s.SlopeMode = "angle"
		s.RightRoof = nil
		v, e := SnowCompute(s)
		if e != nil {
			t.Fatal(e)
		}
		var factual []SnowCase
		for _, c := range v.Cases {
			if len(c.Boundary) == 0 {
				factual = append(factual, c)
			}
		}
		v.Cases = factual
		want := 1.
		if a > 30 {
			want = math.Max(0, (60-a)/30)
		}
		normsNear(t, v.MaxMu(v.Cases[0]), want)
		if a <= 7 || a >= 60 {
			if len(v.Cases) != 1 {
				t.Fatal("unnecessary zero or inapplicable variants", a, len(v.Cases))
			}
			continue
		}
		c := v.Cases[1]
		p := 2.15 * math.Cbrt(a*math.Pi/180)
		if a > 30 {
			p = 1.7 * 30 / a
		}
		normsNear(t, v.MaxMu(c), p)
		if a > 20 {
			quarter := v.Cases[len(v.Cases)-1]
			if quarter.Sector == nil || quarter.Sector.Variant != 2 || !snowNormSameProfile(c.Intervals, quarter.Intervals) {
				t.Fatal("cone drift quarter", a)
			}
			for _, pt := range quarter.Polar {
				w := 0.
				if pt.Beta >= 45 && pt.Beta <= 135 {
					w = p * pt.Radius / 12 * math.Sin(pt.Beta*math.Pi/180)
				}
				normsNear(t, pt.Mu, w)
			}
		}
		if len(c.Intervals) != 2 {
			t.Fatal("linear cone must have two exact intervals", a)
		}
		for j := 0; j < 100; j++ {
			x := 24 * float64(j) / 100
			qaRoofMu(t, c, x, p*math.Max(0, (x-12)/12))
		}
		for _, pt := range c.Polar {
			b := pt.Beta
			w := 0.
			if b > 0 && b < 180 {
				w = p * pt.Radius / 12 * math.Sin(b*math.Pi/180)
			}
			normsNear(t, pt.Mu, w)
		}
	}
}
func Test06516DomeProfiles(t *testing.T) {
	for _, f := range []float64{.01, .05, .050001, .1, .134, .2, .28867513459, .5, .8} {
		s := sampleSnow("dome")
		s.Span = 24
		s.RoofHeight = 60
		s.Rise = s.Span * f
		s.SlopeMode = "height"
		s.DomeObstacles = true
		s.Exposed = true
		s.RightRoof = nil
		v, e := SnowCompute(s)
		if e != nil {
			t.Fatal(e)
		}
		R := s.Span*s.Span/(8*s.Rise) + s.Rise/2
		r := s.Span / 2
		if f > .5 {
			r = R
		}
		cr := 2.55 - math.Exp(.8-14*f)
		basic := 1
		if f > .05 {
			basic = 3
		}
		for i := 0; i < basic; i++ {
			c := v.Cases[i]
			for j := 0; j < 4000; j++ {
				x := 2 * r * float64(j) / 4000
				z := math.Abs(x - r)
				a := math.Asin(math.Min(1, z/R)) * 180 / math.Pi
				w := 0.
				switch i {
				case 0:
					w = math.Min(1, math.Max(0, (60-a)/30))
				case 1:
					if x >= r {
						if a <= 30 {
							w = cr * math.Pow(z/(R*.5), 2)
						} else if a <= 45 {
							w = cr + (a-30)/15*(1.5-cr)
						} else if a < 60 {
							w = 1.5 * (60 - a) / 15
						}
					}
				case 2:
					if x >= r && a < 60 {
						w = 3 * math.Sqrt(2*f) * math.Sin(3*a*math.Pi/180)
					}
				}
				got := snowMuAt(c, x)
				if math.Abs(got-w) > .002 {
					t.Fatalf("f/d=%g case %d x=%g: got=%g want=%g", f, i, x, got, w)
				}
			}
			for _, p := range c.Polar {
				a := math.Asin(math.Min(1, p.Radius/R)) * 180 / math.Pi
				if a >= 60-1e-10 || p.Beta >= 180 || p.Beta == 0 {
					normsNear(t, p.Mu, 0)
				}
			}
			if i == 2 && r >= R/2 {
				normsNear(t, v.MaxMu(c), 3*math.Sqrt(2*f))
			}
		}
	}
	s := sampleSnow("dome")
	s.Span = 24
	s.RoofHeight = 60
	s.Rise = 4
	s.SlopeMode = "height"
	s.DomeObstacles = false
	s.Exposed = false
	v, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(v.Cases) < 3 || v.Cases[2].Polar == nil {
		t.Fatal("protected dome requires variant 3")
	}
}
func Test06516ThermalAndExposure(t *testing.T) {
	for _, shape := range []string{"cone", "dome"} {
		s := sampleSnow(shape)
		s.Span = 40
		s.Rise = 4
		s.Angle = 15
		s.Exposed = true
		s.JanuarySet = true
		s.JanuaryTemp = -10
		s.Terrain = "С"
		v, e := SnowCompute(s)
		if e != nil {
			t.Fatal(e)
		}
		for _, c := range v.Cases {
			normsNear(t, *c.CaseCE, 1)
		}
	}
	s := sampleSnow("gable")
	s.Angle = 5
	s.WarmRoof = true
	s.SlopeMode = "angle"
	s.RightRoof = &SnowRoofPart{Shape: "gable", Span: 18, Width: 24, Angle: 2, SlopeMode: "angle", WarmRoof: true, RoofHeight: 8}
	v, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	normsNear(t, v.CT, .8)
	s.RightRoof.Angle = 1
	v, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	normsNear(t, v.CT, 1)
}

func Test06516ConeRearSectorTable(t *testing.T) {
	s := sampleSnow("cone")
	s.Span = 24
	s.RoofHeight = 60
	s.Angle = 35
	s.SlopeMode = "angle"
	v, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	n := 0
	for _, c := range v.Cases {
		lo, hi, ok := snowPartialSectorBounds(c)
		if !ok || lo < 180 {
			continue
		}
		n++
		positive := false
		for _, row := range snowWordReservoirRows(v, c) {
			if len(row) < 3 {
				t.Fatal(row)
			}
			if row[2] != "0" && row[2] != "0,0000" {
				positive = true
			}
		}
		if !positive {
			t.Fatal("no positive values in rear sector table", lo, hi)
		}
	}
	if n == 0 {
		t.Fatal("missing rear sectors")
	}
}
