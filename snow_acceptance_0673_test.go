package main

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func Test0673JointCasesAndWord(t *testing.T) {
	for _, heights := range [][2]float64{{18, 8}, {8, 18}} {
		for _, width := range []float64{30, 42} {
			t.Run(fmt.Sprintf("%v_%v", heights, width), func(t *testing.T) {
				s := sampleSnow("gable")
				s.Span, s.Width, s.RoofHeight, s.Angle, s.SlopeMode = 24, 30, heights[0], 20, "angle"
				s.RightRoof = &SnowRoofPart{Shape: "gable", Span: 24, Width: width, RoofHeight: heights[1], Angle: 20, Rise: 12 * math.Tan(20*math.Pi/180), SlopeMode: "angle"}
				calc, err := SnowCompute(s)
				if err != nil {
					t.Fatal(err)
				}
				views := snowDisplayViews(calc)
				affected := 0
				for _, v := range views {
					drift := false
					for _, c := range v.Cases {
						drift = drift || c.StepDrift
					}
					if v.MultiSpan != drift {
						t.Fatalf("wrong influence marker %s", v.Title)
					}
					if strings.Contains(v.Title, "(обусловлено многопролётностью)") != drift {
						t.Fatal(v.Title)
					}
					if (v.JointNote != "") != (drift && width != s.Width) {
						t.Fatal("wrong local note", v.Title)
					}
					if drift {
						affected++
					}
				}
				if affected == 0 {
					t.Fatal("missing step cases")
				}
				for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
					root := snowWordResultSection0673(mode)
					reportViews, maskTable := snowCompactReport(calc, snow693NumberViews(calc, snowReportViews(calc)))
					sections, _ := snow693Sections(calc, reportViews, root)
					path := filepath.Join(t.TempDir(), "step.docx")
					if err = ExportSnowWordMode(calc, path, mode); err != nil {
						t.Fatal(err)
					}
					xml, _ := readSnowWord0655(t, path)
					if maskTable != "" && !strings.Contains(xml, "Частичные загружения") {
						t.Fatal("missing partial-load section")
					}
					for _, group := range []string{root + ".1. Левый пролёт", root + ".2. Правый пролёт"} {
						if !strings.Contains(xml, ">"+tempXML(group)+"</w:t>") {
							t.Fatal("missing group", group)
						}
					}
					wantCount := 0
					if width != s.Width {
						wantCount = affected
					}
					if strings.Count(xml, tempXML(snowJointNote0673)) != wantCount {
						t.Fatal("wrong note count")
					}
					for i, section := range sections {
						head := section.Number + ". " + section.View.Title
						start := strings.Index(xml, ">"+tempXML(head)+"</w:t>")
						if start < 0 {
							t.Fatal("missing heading", head)
						}
						end := len(xml)
						if i+1 < len(sections) {
							next := sections[i+1]
							end = strings.Index(xml, ">"+tempXML(next.Number+". "+next.View.Title)+"</w:t>")
						}
						if end <= start {
							t.Fatal("wrong ordering", head)
						}
						body := xml[start:end]
						notePos := strings.Index(body, tempXML(snowJointNote0673))
						if (notePos >= 0) != (section.View.JointNote != "") {
							t.Fatal("wrong note placement", head)
						}
						if notePos >= 0 && !strings.Contains(body[:notePos], "<w:drawing>") {
							t.Fatal("note must follow the diagram", head)
						}
					}
				}
			})
		}
	}
}

func Test0673OrdinaryEquivalentAndLanternCases(t *testing.T) {
	s := defaultSnowCalc()
	p := SnowRoofPart{Shape: "flat", Span: 18, Width: 30, RoofHeight: 8}
	s.Width = 42
	s.RightRoof = &p
	base := snowCase("ordinary", "Б.1", "", snowMuInterval(0, 18, 1))
	base.LocalRoof = &p
	base.RoofGroup = "Нижнее покрытие"
	drift := base
	drift.StepDrift = true
	drift.Title = "drift"
	s.Cases = []SnowCase{base, drift}
	if snowPairInfluence0673(s, SnowLoadView{Cases: []SnowCase{drift}}) {
		t.Fatal("ordinary-equivalent epure marked")
	}
	s.Shape = "skylight"
	s.RightRoof = &SnowRoofPart{Shape: "skylight", Span: 24, Width: 30, RoofHeight: 12, SkylightWidth: 6, LanternHeight: 2, LanternRise: .5}
	s.Span, s.Width, s.RoofHeight, s.SkylightWidth, s.H, s.LanternRise = 24, 30, 12, 6, 2, .5
	s.Angle, s.SlopeMode = 0, "angle"
	calc, err := SnowCompute(s)
	if err != nil {
		t.Fatal(err)
	}
	marked, normal := 0, 0
	for _, v := range snowDisplayViews(calc) {
		if v.JointNote != "" {
			t.Fatal("equal lengths must not have local note")
		}
		if v.MultiSpan {
			marked++
		} else {
			normal++
		}
	}
	if marked == 0 || normal == 0 {
		t.Fatal("joint masks or ordinary schemes missing", marked, normal)
	}
}

func Test0673DefaultRidgeFlags(t *testing.T) {
	if defaultSnowCalc().RidgeEquipment || snowBlankDraft().RidgeEquipment ||
		(SnowRoofPart{}).RidgeEquipment {
		t.Fatal("ridge devices enabled in new calculation")
	}
}
