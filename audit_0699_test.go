package main

import (
	"math"
	"testing"
)

// Independent tabulation of SP20 table 11.6, not taken from the wind database.
func audit0699Nu(rho, chi float64) float64 {
	xs := []float64{0.1, 5, 10, 20, 40, 80, 160}
	ys := []float64{5, 10, 20, 40, 80, 160, 350}
	tab := [][]float64{
		{.95, .92, .88, .83, .76, .67, .56},
		{.89, .87, .84, .80, .73, .65, .54},
		{.85, .84, .81, .77, .71, .64, .53},
		{.80, .78, .76, .73, .68, .61, .51},
		{.72, .72, .70, .67, .63, .57, .48},
		{.63, .63, .61, .59, .56, .51, .44},
		{.53, .53, .52, .50, .47, .44, .38},
	}
	if rho < xs[0] || chi < ys[0] {
		return 1
	}
	rho = math.Min(rho, xs[len(xs)-1])
	chi = math.Min(chi, ys[len(ys)-1])
	i, j := 0, 0
	for i < len(xs)-2 && rho > xs[i+1] {
		i++
	}
	for j < len(ys)-2 && chi > ys[j+1] {
		j++
	}
	a := (rho - xs[i]) / (xs[i+1] - xs[i])
	b := (chi - ys[j]) / (ys[j+1] - ys[j])
	return (1-a)*((1-b)*tab[i][j]+b*tab[i][j+1]) + a*((1-b)*tab[i+1][j]+b*tab[i+1][j+1])
}
func Test0699WindSideCorrelation(t *testing.T) {
	windTestData(t)
	windNear(t, "audit nu", audit0699Nu(7.2, 50), .7704)
	for _, dims := range [][2]float64{{30, 12}, {12, 30}} {
		in := windDefaultInput("III")
		in.Height = 50
		in.Depth = dims[0]
		in.Rho = dims[1]
		in.RoofRise = 6 * math.Tan(math.Pi/6)
		in.PulseMode = "nonresonant"
		c, e := CalculateWindVariants(in)
		if e != nil {
			t.Fatal(e)
		}
		for _, v := range c.Variants {
			for _, z := range v.Zones {
				if z.Surface == "roof" {
					continue
				}
				rho := z.To - z.From
				if z.Code == "A" || z.Code == "B" || z.Code == "C" {
					rho *= .4
				}
				windNear(t, "rho "+v.ID+z.Code, z.Calculation.Input.Rho, rho)
				windNear(t, "chi", z.Calculation.Input.Chi, 50)
				nu := audit0699Nu(rho, 50)
				for _, p := range z.Calculation.Profile {
					windNear(t, "nu", p.Result.Nu, nu)
					windNear(t, "pulse", p.Result.PulsePa, p.Result.MeanPa*p.Result.Zeta*nu)
					windNear(t, "design", p.Result.DesignPa, (p.Result.MeanPa+p.Result.PulsePa)*in.Gamma)
					if v.ID == "RIDGE" && z.Code == "C" && dims[0] == 30 && p.Result.Ze == 50 {
						windNear(t, "audit mean", p.Result.MeanPa, -228)
						windNear(t, "audit design", p.Result.DesignPa, -508.5519936)
					}
				}
			}
		}
	}
}
func Test0699IceBelowFive(t *testing.T) {
	for _, shape := range []string{"round", "surface_small", "surface_study"} {
		s := defaultIceLoad()
		s.Shape = shape
		s.HeightStart = 0
		s.HeightEnd = 20
		s.HeightStep = 2.5
		c, e := IceCompute(s)
		if e != nil {
			t.Fatal(e)
		}
		want := 15 * .8 * .6 * .9 * 9.81
		if shape == "round" {
			want = math.Pi * 12 * (10 + 12) * .9 * 9.81 * .001
		}
		for i, h := range []float64{0, 2.5, 5} {
			p := c.Points[i]
			windNear(t, "height", p.HeightM, h)
			windNear(t, "k", p.K, .8)
			windNear(t, "ice norm", p.Norm, want)
			windNear(t, "ice design", p.Design, 1.8*want)
		}
		windNear(t, "height end", c.Points[len(c.Points)-1].HeightM, 20)
		windNear(t, "k end", c.Points[len(c.Points)-1].K, 1.2)
	}
}
