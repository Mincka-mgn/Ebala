package main

import (
	"archive/zip"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sampleSnow(shape string) SnowCalc {
	s := defaultSnowCalc()
	s.Shape = shape
	s.Ground = 1.0
	s.Region = "II"
	return s
}
func TestSnowBasicAndVariation(t *testing.T) {
	s, e := SnowCompute(sampleSnow("gable"))
	if e != nil {
		t.Fatal(e)
	}
	if len(s.Cases) != 3 || !strings.Contains(s.Cases[2].Title, "зеркальная") || math.Abs(s.Cases[0].Intervals[0].Mu-1) > 1e-8 || !strings.Contains(s.Cases[1].Title, "Проверочная") {
		t.Fatalf("base and optional uneven loading missing %#v", s.Cases)
	}
	s.Angle = 20
	s.RidgeEquipment = true
	s, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(s.Cases) < 4 {
		t.Errorf("missing snow variation, got %d", len(s.Cases))
	}
	if math.Abs(s.QDesign(1)-1.4) > 1e-10 {
		t.Fatal("design snow should be 1.4 kPa")
	}
	s.Angle = 45
	s.RidgeEquipment = false
	s, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if math.Abs(s.MaxMu(s.Cases[0])-.5) > 1e-8 {
		t.Fatal("slope interpolation failed")
	}
}
func TestSnowStepAndVault(t *testing.T) {
	s := sampleSnow("vault")
	ss, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if len(ss.Cases) != 3 || math.Abs(ss.MaxMu(ss.Cases[0])-1) > 1e-12 {
		t.Fatalf("vault: %v", ss.Cases)
	}
}
func TestSnowReservoirLimits(t *testing.T) {
	s := sampleSnow("cone")
	s.Angle = 6
	if _, e := SnowCompute(s); e != nil {
		t.Fatal(e)
	}
	s.Angle = 9
	if got, e := SnowCompute(s); e != nil || len(got.Cases) < 2 || len(got.Cases[1].Polar) == 0 {
		t.Fatalf("cone: %#v %v", got.Cases, e)
	}
	s = sampleSnow("dome")
	s.Rise = .5
	s.Span = 20
	if _, e := SnowCompute(s); e != nil {
		t.Fatal(e)
	}
	s.Rise = 2
	if got, e := SnowCompute(s); e != nil || len(got.Cases) < 2 || len(got.Cases[1].Polar) == 0 {
		t.Fatalf("dome spatial variants: %d %v", len(got.Cases), e)
	}
	s.DomeObstacles = true
	if got, e := SnowCompute(s); e != nil || len(got.Cases) < 3 || len(got.Cases[2].Polar) == 0 {
		t.Fatalf("dome obstacle variant: %d %v", len(got.Cases), e)
	}
}
func TestSnowExports(t *testing.T) {
	dir := t.TempDir()
	s := sampleSnow("gable")
	s.Angle = 20
	var e error
	s, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	for _, ext := range []string{"docx"} {
		path := filepath.Join(dir, "snow."+ext)
		e = ExportSnowWord(s, path)
		if e != nil {
			t.Fatal(e)
		}
		r, e := zip.OpenReader(path)
		if e != nil {
			t.Fatal(e)
		}
		images, found := 0, false
		for _, f := range r.File {
			if strings.HasSuffix(f.Name, ".png") {
				images++
			}

			if strings.HasSuffix(f.Name, "document.xml") {
				handle, er := f.Open()
				if er != nil {
					t.Fatal(er)
				}
				b := make([]byte, f.UncompressedSize64)
				_, _ = handle.Read(b)
				handle.Close()
				if strings.Contains(string(b), "Снеговые нагрузки") || strings.Contains(string(b), "СНЕГОВЫЕ НАГРУЗКИ") || strings.Contains(string(b), "РАСЧЁТ СНЕГОВЫХ НАГРУЗОК") {
					found = true
				}
			}
		}
		r.Close()
		// Word carries static epures; Excel contains only geometry PNG and formula-driven charts.
		if !found || images != len(snowDisplayViews(s))+1 {
			t.Fatalf("%s: images=%d, cases=%d, found=%v", ext, images, len(s.Cases), found)
		}
		fi, _ := os.Stat(path)
		if fi.Size() < 3000 {
			t.Fatalf("report too small: %s", path)
		}
	}
}

func TestSnowAuditGroup1Regression(t *testing.T) {
	// SN-003, SN-013: unsupported geometric fields must not change loads.
	for _, shape := range []string{"flat", "shed", "parapet"} {
		s := sampleSnow(shape)
		s.Span, s.Width, s.H, s.Ground = 54, 10, 2.8, 2
		s.Exposed = false
		s.Angle, s.Rise, s.WarmRoof = 0, 0, false
		want, err := SnowCompute(s)
		if err != nil {
			t.Fatal(shape, err)
		}
		for _, mode := range []string{"angle", "height"} {
			s.SlopeMode, s.Angle, s.Rise, s.WarmRoof = mode, 45, 2, true
			got, err := SnowCompute(s)
			if err != nil || got.Angle != 0 || got.Rise != 0 || got.CT != 1 || len(got.Cases) != len(want.Cases) {
				t.Fatalf("%s/%s: unsupported slope changed model: angle=%g rise=%g ct=%g cases=%d err=%v", shape, mode, got.Angle, got.Rise, got.CT, len(got.Cases), err)
			}
			for i, c := range got.Cases {
				if math.Abs(got.MaxMu(c)-want.MaxMu(want.Cases[i])) > 1e-12 {
					t.Fatalf("%s: changed peak in case %d", shape, i)
				}
			}
			if shape == "flat" && got.QDesign(got.MaxMu(got.Cases[0])) != 2.8 {
				t.Fatal("horizontal roof must have mu=1")
			}
		}
	}
	// SN-004: the last table entry is valid at 300 m, not above it.
	s := sampleSnow("flat")
	s.Span, s.Width, s.Ground = 100, 100, 2
	s.Terrain, s.Exposed = "А", true
	s.JanuarySet, s.JanuaryTemp = true, -10
	s.WinterWindSet, s.WinterWind = true, 3.5
	s.RoofHeight = 300
	got, err := SnowCompute(s)
	if err != nil || math.Abs(got.CE-(1.4-.4*math.Sqrt(2.75))) > 1e-12 || snowHighRoofWarning(got) != "" {
		t.Fatalf("H=300: ce=%g err=%v", got.CE, err)
	}
	s.RoofHeight = 301
	got, err = SnowCompute(s)
	if err != nil || got.CE != 1 || snowHighRoofWarning(got) == "" {
		t.Fatalf("H>300: ce=%g warning=%q err=%v", got.CE, snowHighRoofWarning(got), err)
	}
	// SN-011: exact threshold and both sides of each tested boundary.
	for _, a := range []float64{7, 10, 15, 20, 30, 40, 60} {
		for _, d := range []float64{5.1, 5.6, 10, 100.001} {
			for _, da := range []float64{-.001, 0, .001} {
				want := a + da
				got := snowAngleFromRise(d/2*math.Tan(want*math.Pi/180), d/2)
				if math.Abs(got-want) > 1e-12 || da == 0 && got != a || da < 0 && got >= a || da > 0 && got <= a {
					t.Fatalf("boundary %g, d=%g, delta=%g: got %.17g", a, d, da, got)
				}
			}
		}
	}
	s = sampleSnow("multi_vault")
	s.Span, s.Rise, s.WarmRoof = 5.1, .0765, true
	got, err = SnowCompute(s)
	if err != nil || got.CT != 1 {
		t.Fatalf("exact 3%%: ct=%g err=%v", got.CT, err)
	}
	s.Rise += .000001
	got, err = SnowCompute(s)
	if err != nil || got.CT != .8 {
		t.Fatalf("above 3%%: ct=%g err=%v", got.CT, err)
	}
	// SN-015: negative mono slope remains signed when a step is generated.
	s = sampleSnow("flat")
	s.Ground, s.Span, s.Width, s.RoofHeight = 2, 12, 10, 13
	s.Angle, s.Rise, s.Exposed = 0, 0, false
	s.RightRoof = &SnowRoofPart{Shape: "mono", Span: 18, Width: 10, RoofHeight: 10, Angle: -25, SlopeMode: "angle"}
	got, err = SnowCompute(s)
	if err != nil {
		t.Fatal("signed mono step:", err)
	}
	drift := false
	for _, c := range got.Cases {
		if c.StepDrift {
			drift = true
			if c.LocalRoof == nil || c.LocalRoof.resolvedAngle() != -25 {
				t.Fatal("step lost the sign of the mono slope")
			}
		}
	}
	if !drift {
		t.Fatal("missing B.8 drift")
	}
	s = sampleSnow("gable")
	s.Angle = -25
	if _, err := SnowCompute(s); err == nil {
		t.Fatal("negative gable angle must be rejected")
	}
	// SN-017: only the third B.8e background branch has a zero floor.
	s = sampleSnow("step")
	s.H, s.Ground, s.Width = 30, .5, 11.8125
	s.UpperRoof = SnowRoofPart{Shape: "flat", Span: 48, Width: 30}
	s.LowerRoof = SnowRoofPart{Shape: "flat", Span: 48, Width: 11.8125, Transport: &SnowTransportGeometry{Parapet: true}}
	for _, b := range []float64{11.812499, 11.8125, 11.812501, 20.999} {
		s.LowerRoof.Width = b
		v, err := snowB8Compute(s)
		m2 := .5 * math.Sqrt(b/21)
		want := math.Max(0, 1-m2*48/18)
		if err != nil || math.Abs(v.bg-want) > 1e-12 || v.b != 16 || v.peak != 4 {
			t.Fatalf("B.8e B=%g: bg=%g want=%g peak=%g b=%g err=%v", b, v.bg, want, v.peak, v.b, err)
		}
	}
	s.LowerRoof.Span, s.LowerRoof.Width = 30, 21
	if _, err := snowB8Compute(s); err == nil || !strings.Contains(err.Error(), "l′₂−h") {
		t.Fatalf("zero denominator must be rejected: %v", err)
	}
}
