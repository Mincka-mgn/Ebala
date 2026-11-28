package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func Test065DriftBoundary(t *testing.T) {
	for _, span := range []float64{1, 4, 5, 90} {
		s := sampleSnow("parapet")
		s.Ground, s.H, s.Span, s.Width, s.Angle = 1.5, 2, span, 1, 0
		out, err := SnowCompute(s)
		if err != nil {
			t.Fatal(err)
		}
		c := out.Cases[0]
		cut := math.Min(span, 4)
		count := 1
		if span > 4 {
			count = 2
		}
		if len(c.Intervals) != count || c.Intervals[0].X1 != 0 || c.Intervals[0].X2 != cut || c.Intervals[0].MuEnd == nil {
			t.Fatalf("wrong exact B.13 geometry: span=%g %+v", span, c.Intervals)
		}
		// Independent B.16 ordinates, in kPa: q(0)=4; q(4)=1.5.
		wantEnd := 4 - .625*cut
		if math.Abs(out.Q(c.Intervals[0].endMu())-wantEnd) > 1e-10 || math.Abs(out.Q(snowMuAt(c, cut/2))-(4-.625*cut/2)) > 1e-10 {
			t.Fatalf("wrong B.16 ordinates, span=%g", span)
		}
		if math.Abs(out.QDesign(c.Intervals[0].Mu)-5.6) > 1e-10 {
			t.Fatal("wrong design peak")
		}
		if span > 4 && (c.Intervals[1].X1 != 4 || c.Intervals[1].X2 != span || c.Intervals[1].Mu != 1 || c.Intervals[1].MuEnd != nil) {
			t.Fatal("wrong constant tail")
		}
	}
}

func Test065ParapetB8ReferenceCases(t *testing.T) {
	// Independent numerical references calculated from B.5, B.6, B.8(d,e).
	// 90 m fetch: length cap 6, special B.13(c) cap 4, drift cap 5h=10.
	// Remaining coefficient (90-0.5*4*10)/(90-0.5*10)=14/17.
	s := sampleSnow("parapet")
	s.Ground, s.H, s.Span, s.Width, s.Angle = 1.5, 2, 90, 1, 0
	out, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Cases) != 2 {
		t.Fatalf("cases=%d", len(out.Cases))
	}
	c := out.Cases[1]
	if len(c.Intervals) != 2 || c.Intervals[0].X2 != 10 || math.Abs(c.Intervals[0].Mu-4) > 1e-10 || math.Abs(c.Intervals[0].endMu()-14.0/17) > 1e-10 || math.Abs(c.Intervals[1].Mu-14.0/17) > 1e-10 {
		t.Fatalf("B.8 long fetch: %+v", c)
	}
	if math.Abs(out.QDesign(c.Intervals[0].Mu)-8.4) > 1e-10 {
		t.Fatal("B.8 design peak")
	}
	// Wide roof: 0.4 of 10 m snow transported, h=3, Sg=1.
	// mu_raw=1+4/3; reference=6; b=6; background=1-4/7=3/7.
	s.Ground, s.H, s.Span, s.Width = 1, 3, 10, 30
	out, err = SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	c = out.Cases[1]
	if c.Intervals[0].X2 != 6 || math.Abs(c.Intervals[0].Mu-7.0/3) > 1e-10 || math.Abs(c.Intervals[0].endMu()-3.0/7) > 1e-10 {
		t.Fatalf("B.8 raw below reference: %+v", c)
	}
	// b>l: unscaled truncation, background=1-2*0.4=0.2.
	s.Span = 3
	out, err = SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	c = out.Cases[1]
	if len(c.Intervals) != 1 || c.Intervals[0].X2 != 3 || math.Abs(c.Intervals[0].Mu-1.4) > 1e-10 || math.Abs(c.Intervals[0].endMu()-.8) > 1e-10 {
		t.Fatalf("B.8 clipped: %+v", c)
	}
	// Check strict normative trigger boundaries.
	s.Ground, s.H, s.Span, s.Width = 2, 1.2, 24, 30
	out, err = SnowCompute(s)
	if err != nil || len(out.Cases) != 1 {
		t.Fatalf("B.13(c) equality: %v %d", err, len(out.Cases))
	}
	s.Span = 24.01
	out, err = SnowCompute(s)
	if err != nil || len(out.Cases) != 2 {
		t.Fatalf("B.13(c) length: %v %d", err, len(out.Cases))
	}
	s.Angle = 15
	out, err = SnowCompute(s)
	if err != nil || len(out.Cases) != 1 {
		t.Fatalf("B.13(c) angle: %v %d", err, len(out.Cases))
	}
	s.Angle, s.H = 0, .99
	out, err = SnowCompute(s)
	if err != nil || len(out.Cases) != 1 || !strings.Contains(out.Cases[0].Title, "Дополнительная проверка") || snowParapetWarning(out) != "" {
		t.Fatalf("small height: %v %d %s", err, len(out.Cases), snowParapetWarning(out))
	}
}

func Test065ParapetLinearJSON(t *testing.T) {
	c := snowCase("test", "", "", snowLinearInterval(0, 4, 2, 0))
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var restored SnowCase
	if err = json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Intervals[0].MuEnd == nil || snowMuAt(restored, 2) != 1 || snowMuAt(restored, 4) != 0 {
		t.Fatalf("lost endpoint: %s", data)
	}
	if err = json.Unmarshal([]byte(`{"intervals":[{"x1":0,"x2":4,"mu":2}]}`), &restored); err != nil {
		t.Fatal(err)
	}
	// Decode into a fresh object, like project load.
	var legacy SnowCase
	if err = json.Unmarshal([]byte(`{"intervals":[{"x1":0,"x2":4,"mu":2}]}`), &legacy); err != nil {
		t.Fatal(err)
	}
	if legacy.Intervals[0].MuEnd != nil || snowMuAt(legacy, 4) != 2 {
		t.Fatal("legacy interval changed")
	}
}

func Test065ParapetExcelGrid(t *testing.T) {
	s := sampleSnow("parapet")
	s.Span = 90
	s.Width = 1
	s.Ground = 1.5
	s.H = 2
	out, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	nodes := snowExcelSampleNodes(out)
	if len(nodes) != 4 || !strings.Contains(nodes[1], "16") || !strings.Contains(nodes[2], "$B$15") {
		t.Fatalf("bad nodes %v", nodes)
	}
	for i, c := range out.Cases {
		data := snowExcelVariantDataWithStatus(out, c, i, "Да")
		if !strings.Contains(data, "*16/16") {
			t.Fatal("missing exact grid boundary")
		}
		if strings.Contains(c.Title, "Дополнительная проверка") {
			f, _ := snowExcelMuFormula(out, c, SnowInterval{}, 5)
			if !strings.Contains(f, "SQRT") || !strings.Contains(f, "MIN(8,") {
				t.Fatalf("wrong B.8 expression %s", f)
			}
		}
	}
}

func Test065ParapetB8UncappedWidth(t *testing.T) {
	s := sampleSnow("parapet")
	s.Ground, s.H, s.Span, s.Width, s.Angle = 1.5, 2, 10, 30, 0
	out, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	c := out.Cases[1]
	// raw=3; ref=8/3; m2=.4. b=(3-1+.8)/(8/3-1+.8)*4=168/37.
	// With peak=3, background=(10-1.5*b)/(10-.5*b)=59/143.
	if math.Abs(c.Intervals[0].X2-168.0/37) > 1e-10 || math.Abs(c.Intervals[0].Mu-3) > 1e-10 || math.Abs(c.Intervals[0].endMu()-59.0/143) > 1e-10 {
		t.Fatalf("B.6 intermediate width: %+v", c)
	}
	// Width a=1 is transverse. m2=.5*sqrt(1/21), raw<2h/Sg.
	s.Width = 1
	out, err = SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	c = out.Cases[1]
	if c.Intervals[0].X2 != 4 || math.Abs(c.Intervals[0].Mu-1.545544725589981) > 1e-10 || math.Abs(c.Intervals[0].endMu()-.863613818602505) > 1e-10 {
		t.Fatalf("narrow roof: %+v", c)
	}
	// Climate conditions that permit wind reduction on ordinary roofs
	// do not reduce the parapet calculation (10.9b).
	s.JanuarySet, s.WinterWindSet, s.Exposed = true, true, true
	s.JanuaryTemp, s.WinterWind, s.RoofHeight = -15, 6, 10
	out, err = SnowCompute(s)
	if err != nil || out.CE != 1 || out.CT != 1 || out.Gamma != 1.4 {
		t.Fatalf("coefficients %v %g %g %g", err, out.CE, out.CT, out.Gamma)
	}
	if math.Abs(out.QReduced(8.0/3)-2) > 1e-10 {
		t.Fatal("reduced load per 10.11")
	}
}

// Agreed independent B.13 / B.8 reference case, 48 x 30 m.
func Test0657Parapet48m(t *testing.T) {
	s := sampleSnow("parapet")
	s.Span, s.Width, s.H, s.Ground, s.Angle, s.Rise = 48, 30, 2, 1, 0, 0
	out, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(out.Cases) != 2 || out.CE != 1 || out.CT != 1 {
		t.Fatal("missing independent alternatives or wrong coefficients")
	}
	p := snowParapetB8(out)
	a, b := out.Cases[0], out.Cases[1]
	close := func(got, want float64) bool { return math.Abs(got-want) < 1e-10 }
	if !close(a.Intervals[0].Mu, 3) || !close(a.Intervals[0].X2, 4) || !close(a.Intervals[1].Mu, 1) || !close(p.raw, 10.6) || !close(p.width, 10) || !close(p.peak, 4) || !close(p.background, 28./43) {
		t.Fatal("reference ordinates", a, b, p)
	}
	area := func(c SnowCase) float64 {
		v := 0.
		for _, i := range c.Intervals {
			v += (i.X2 - i.X1) * (out.Q(i.Mu) + out.Q(i.endMu())) / 2
		}
		return v
	}
	x := p.width * (p.peak - 1) / (p.peak - p.background)
	if !close(area(a), 52) || !close(area(b), 48) || !close(x, 8.958333333333333) || !close(snowMuAt(a, x), snowMuAt(b, x)) {
		t.Fatal("reference area/intersection")
	}
}
