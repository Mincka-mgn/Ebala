package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test06911WindReportScope(t *testing.T) {
	windTestData(t)
	for _, tc := range []struct {
		h, beta float64
		pulse   string
		wall    bool
	}{
		{8, 0, "mean", false}, {20, 0, "nonresonant", false}, {20, 14.6, "mean", false}, {20, 30.4, "mean", false}, {50, 30.04, "nonresonant", false}, {5, 0, "mean", true}, {5, 0, "nonresonant", true},
	} {
		i := windDefaultInput("III")
		i.Height = tc.h
		i.Depth = 30
		i.Rho = 12
		i.RoofRise = i.Rho / 2 * math.Tan(tc.beta*math.Pi/180)
		i.PulseMode = tc.pulse
		i.Frequency = 0
		if tc.wall {
			i.Geometry = "free_wall"
			i.Rho = 40
			i.Depth = 0
		}
		c, e := CalculateWindVariants(i)
		if e != nil {
			t.Fatal(e)
		}
		for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
			doc, e := windWordGroup(c, "Ветровая нагрузка", nil, nil, nil, mode)
			if e != nil {
				t.Fatal(e)
			}
			if !tc.wall && tc.beta == 0 {
				if strings.Contains(strings.ToLower(doc), "коньк") || !strings.Contains(doc, "Ветер вдоль стороны B") || !strings.Contains(doc, "Ветер вдоль стороны L") {
					t.Fatal("flat roof naming")
				}
			}
			if !tc.wall && strings.Contains(doc, "торцевая стена") {
				t.Fatal("end wall name")
			}
			if tc.wall {
				if strings.Contains(doc, "Стрелка в таблице") || strings.Contains(doc, "На границах скачка") || strings.Contains(doc, "Для кровли") || strings.Contains(doc, "боковых зон") {
					t.Fatal("inapplicable wall explanation")
				}
			}
			if tc.pulse == "mean" {
				if !strings.Contains(doc, "Рассчитана только средняя составляющая") || strings.Contains(doc, "Суммарная расчётная,") {
					t.Fatal("mean-only scope")
				}
			} else {
				if strings.Count(doc, "Коэффициент пространственной корреляции ν определяем") != 1 || !strings.Contains(doc, "не подтверждено имеющимися исходными данными") {
					t.Fatal("correlation or applicability")
				}
				if tc.h == 50 && mode == wordReportFull && !strings.Contains(doc, "неприменимо по высоте") {
					t.Fatal("tall applicability")
				}
			}
			if !tc.wall && (tc.beta == 14.6 || tc.beta == 30.4 || tc.beta == 30.04) {
				if !strings.Contains(doc, "±0,5°") || !strings.Contains(doc, "граничного угла") || !strings.Contains(doc, "Основное загружение:") {
					t.Fatal("boundary origin", tc.beta)
				}
			}
		}
	}
	// Swod uses the same Word groups, but verify the actual combined document too.
	i := windDefaultInput("III")
	i.Height = 20
	i.Depth = 30
	i.Rho = 12
	i.RoofRise = 2
	i.PulseMode = "mean"
	c, e := CalculateWindVariants(i)
	if e != nil {
		t.Fatal(e)
	}
	i.Geometry = "free_wall"
	i.Height = 5
	i.Rho = 40
	i.PulseMode = "nonresonant"
	w, e := CalculateWindVariants(i)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	if p := os.Getenv("EBALA_QA_06911_COMBINED"); p != "" {
		dir = p
		if e = os.MkdirAll(dir, 0755); e != nil {
			t.Fatal(e)
		}
	}
	for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
		name := "combined_full.docx"
		if mode == wordReportBrief {
			name = "combined_brief.docx"
		}
		path := filepath.Join(dir, name)
		if e = exportTempWordMode(TempReport{Version: 1, Winds: []WindCalculation{c, w}, WindTitles: []string{"Здание", "Стена"}}, path, mode); e != nil {
			t.Fatal(e)
		}
		doc, _ := readSnowWord0655(t, path)
		if strings.Count(doc, "Рассчитана только средняя составляющая") != 1 || strings.Count(doc, "Коэффициент пространственной корреляции ν определяем") != 1 {
			t.Fatal("combined scope")
		}
	}
}
func Test06911SnowReportScope(t *testing.T) {
	text := snow06911BoundaryText([]SnowBoundaryAngle{{Side: 0, Actual: 14.6, Limit: 15}, {Side: 1, Actual: -30.4, Limit: -30}})
	for _, want := range []string{"14,6°", "15°", "-30,4°", "-30°", "граничному углу", "фактической геометрии"} {
		if !strings.Contains(text, want) {
			t.Fatal(text, want)
		}
	}
	s := sampleSnow("gable")
	s.Angle = 14.6
	s.SlopeMode = "angle"
	s.RoofHeight = 20
	z, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	if !snow06911HasBoundary(z) {
		t.Fatal("boundary fixture")
	}
	for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
		p := filepath.Join(t.TempDir(), "gable.docx")
		if e = ExportSnowWordMode(z, p, mode); e != nil {
			t.Fatal(e)
		}
		doc, _ := readSnowWord0655(t, p)
		if !strings.Contains(doc, "±0,5°") || !strings.Contains(doc, "граничный угол для определения коэффициентов 15°") {
			t.Fatal("missing boundary context")
		}
		if mode == wordReportFull && !strings.Contains(doc, "Граничный угол, использованный для данного загружения α=15°") {
			t.Fatal("incorrect B.1 angle")
		}
	}
	s = sampleSnow("dome")
	// Variant 1 is axisymmetric inside its mask, regardless of the stored legacy note.
	c := SnowCase{Note: "Вариант 1: сектор 0°–180° включительно; за сектором μ=0. Исходное распределение сохранено; sin β не перенормирован. Направление максимума β=90°. Сечение по диаметру через β=90°."}
	// A real sector is verified in API acceptance; test the existing saved field.
	z, e = SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	for _, q := range z.Cases {
		if q.Sector != nil && q.Sector.Variant == 1 {
			c.Sector = q.Sector
			break
		}
	}
	if c.Sector != nil {
		note := snow06911CaseNote(s, c)
		if strings.Contains(note, "sin β") || !strings.Contains(note, "ординаты не зависят от β") {
			t.Fatal(note)
		}
	}
}
