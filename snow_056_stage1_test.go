package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

// Independent normative control: S0 is the snow-on-ground Sg in annex B.
// Changing ct cannot change the drift eligibility h>=S0/2.
func Test056B8ApplicabilityIndependentOfCT(t *testing.T) {
	for _, h := range []float64{0.9, 1.1} {
		for _, warm := range []bool{false, true} {
			s := defaultSnowCalc()
			s.Shape = "mono"
			s.Span, s.Width, s.Angle = 12, 12, 5
			s.RoofHeight, s.Ground = 12, 2
			s.WarmRoof = warm
			rise := s.Span * math.Tan(s.Angle*math.Pi/180)
			right := SnowRoofPart{
				Shape: "mono", Span: 12, Width: 12, Angle: 5, Rise: rise,
				RoofHeight: s.RoofHeight + rise - h, WarmRoof: warm,
			}
			s.RightRoof = &right
			got, err := SnowCompute(s)
			if err != nil {
				t.Fatalf("h=%g warm=%v: %v", h, warm, err)
			}
			found := false
			for _, c := range got.Cases {
				if strings.Contains(c.Title, "Занос у перепада") || strings.Contains(c.Title, "У высокой стены / перепада") {
					found = true
				}
			}
			want := h >= 1.0
			if found != want {
				t.Fatalf("h=%g warm=%v ct=%g drift=%v want=%v", h, warm, got.CT, found, want)
			}
			if warm && math.Abs(got.CT-0.8) > 1e-8 {
				t.Fatalf("ct not reduced: %g", got.CT)
			}
		}
	}
}

func Test056HiddenB15aSelectorAndVisibleParapet(t *testing.T) {
	data, err := os.ReadFile("snow_ui_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	source := string(data)
	for _, line := range strings.Split(source, "\n") {
		if strings.HasPrefix(line, "var snowKinds =") || strings.HasPrefix(line, "var snowKindKeys =") {
			if strings.Contains(line, "sphere_cone") || strings.Contains(line, "Сфера с конусом") {
				t.Fatalf("hidden B15a still selectable: %s", line)
			}
			if !strings.Contains(line, "Плоское покрытие с парапетом") && !strings.Contains(line, "parapet") {
				t.Fatalf("parapet vanished: %s", line)
			}
		}
	}
}
