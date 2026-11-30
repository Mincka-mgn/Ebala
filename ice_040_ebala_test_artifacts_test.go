//go:build ebala_test_artifacts

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test040ArtifactsForOffice(t *testing.T) {
	dir := os.Getenv("EBALA040_QA_DIR")
	if dir == "" {
		t.Skip("QA export not requested")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, d := range []float64{5, 20, 70} {
		s := defaultIceLoad()
		s.Region = "III"
		s.BaseMM = 10
		s.Shape = "round_wire"
		s.DiameterMM = d
		s.HeightStart = 5
		s.HeightEnd = 300
		s.HeightStep = 5
		s.Wind = IceWindInput{Enabled: true, Zone: "II", Terrain: "B", Drag: 1.2, PulseVerified: true, PulseRatio: .32, PulseSource: "Контрольный независимый расчёт"}
		out, err := IceCompute(s)
		if err != nil {
			t.Fatal(err)
		}
		name := fmt.Sprintf("ice_d%.0f", d)
		if err = ExportIceExcel(out, filepath.Join(dir, name+".xlsx")); err != nil {
			t.Fatal(err)
		}
		if err = ExportIceWord(out, filepath.Join(dir, name+".docx")); err != nil {
			t.Fatal(err)
		}
		var csv strings.Builder
		csv.WriteString("h;norm;design;wind_norm;wind_design;wind_leading\n")
		for _, p := range out.Points {
			fmt.Fprintf(&csv, "%.9f;%.9f;%.9f;%.9f;%.9f;%.9f\n", p.HeightM, p.Norm, p.Design, p.WindNorm, p.WindDesign, p.WindLeading)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".csv"), []byte(csv.String()), 0644); err != nil {
			t.Fatal(err)
		}
	}
}
