package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func Test06913WordFormatting(t *testing.T) {
	windTestData(t)
	dir := t.TempDir()
	if p := os.Getenv("EBALA_QA_06913_COMBINED"); p != "" {
		dir = p
		if e := os.MkdirAll(dir, 0755); e != nil {
			t.Fatal(e)
		}
	}
	train := CraneTrain{Name: "Кран 1", WheelXMM: []float64{0, 600}, ForcesKN: []float64{3.35, 3.35}, OverallMM: 600}
	placement, e := CalculateCranePlacements([]float64{6000, 6000}, []CraneTrain{train})
	if e != nil {
		t.Fatal(e)
	}
	if len(placement.Cases) != 14 {
		t.Fatal("expected 14 placements", len(placement.Cases))
	}
	crane := TempSelection{Group: "Краны · ручной ввод", Title: "Кран 1", Source: "Контрольные данные", Wheels: []TempWheel{{XMM: 0, PKN: 3.35, XKnown: true}, {XMM: 600, PKN: 3.35, XKnown: true}}}
	catalog, e := loadTempCatalog(filepath.Join("Catalog", "temporary_loads.json"))
	if e != nil {
		t.Fatal(e)
	}
	var transport, regular TempSelection
	for _, c := range catalog.Records {
		if c.ID == "T-00066" {
			transport = tempSectionFromEntry(c)
		}
		if c.ID == "T-00012" {
			regular = tempSectionFromEntry(c)
		}
	}
	if transport.Title == "" || regular.Title == "" {
		t.Fatal("fixture catalog")
	}
	regular.Params["normative_reduced"] = 1.5
	regular.Params["design_reduced"] = 1.95
	regular.Params["unit"] = "кПа"
	snow, e := SnowCompute(sampleSnow("gable"))
	if e != nil {
		t.Fatal(e)
	}
	ice, e := IceCompute(IceLoadCalc{Region: "IV", BaseMM: 15, Shape: "round", DiameterMM: 50, HeightStart: 5, HeightEnd: 20, HeightStep: 5, HighZone: "ordinary", Wind: IceWindInput{Enabled: true, Zone: "III", Terrain: "B", Drag: 1.2}})
	if e != nil {
		t.Fatal(e)
	}
	i := windDefaultInput("III")
	i.Height = 8
	i.Depth = 30
	i.Rho = 12
	i.RoofRise = 0
	i.PulseMode = "mean"
	wind, e := CalculateWindVariants(i)
	if e != nil {
		t.Fatal(e)
	}
	r := TempReport{Version: 1, SiteLines: []string{"Субъект РФ: Краснодарский край", "Снеговой район IV"}, WeightBlocks: []ProjectWeightBlock{{Title: "Полы", Rows: []ProjectWeightLine{{Name: "Стяжка", Norm: 0.745, Gamma: 1.3, Design: 0.9685}}}}, Snows: []SnowCalc{snow}, SnowTitles: []string{"Кровля"}, Ices: []IceLoadCalc{ice}, IceTitles: []string{"Элемент"}, Winds: []WindCalculation{wind}, WindTitles: []string{"Здание"}, Sections: []TempSelection{regular, transport, crane}, CraneGroups: []CraneReportGroup{{Title: "Набор кранов", Cranes: []TempSelection{crane}, Placements: []CraneReportPlacement{{Title: "Двухпролётная балка", SpansText: "6; 6", Result: placement}}}}}
	for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
		suffix := "full"
		if mode == wordReportBrief {
			suffix = "brief"
		}
		p := filepath.Join(dir, "combined_all_"+suffix+".docx")
		if e = exportTempWordMode(r, p, mode); e != nil {
			t.Fatal(e)
		}
		doc, _ := readSnowWord0655(t, p)
		if strings.Count(doc, ". Опасное положение колёсных нагрузок") != 14 {
			t.Fatal("combined captions")
		}
		for _, s := range []string{"Рисунок 1. Нормативная схема: Рисунок 6.1а СП 35.13330.2011", "Рисунок 1. Распределение гололёдной и ветровой нагрузки по высоте", "Таблица 1. Опасные положения колёсных нагрузок", "Таблица 2. Параметры нагрузочной схемы: Автомобильная нагрузка А11"} {
			if !strings.Contains(doc, s) {
				t.Fatal("combined", s)
			}
		}
		if strings.Contains(doc, "</w:trPr><w:trPr>") {
			t.Fatal("duplicate row properties")
		}
		// Test physical adjacency and keepNext chain at the XML level.
		re := regexp.MustCompile("(?s)<w:p>.*?</w:p>")
		ps := re.FindAllString(doc, -1)
		count := 0
		for k, p := range ps {
			if strings.Contains(p, ". Опасное положение колёсных нагрузок") {
				if k < 2 || !strings.Contains(ps[k-1], "<w:drawing>") || !strings.Contains(ps[k-1], "<w:keepNext/>") || !strings.Contains(ps[k-2], "<w:keepNext/>") || !strings.Contains(p, "w:val=\"center\"") {
					t.Fatal("broken description/image/caption chain")
				}
				count++
			}
		}
		if count != 14 {
			t.Fatal(count)
		}
		p = filepath.Join(t.TempDir(), "crane_placement_"+suffix+".docx")
		if e = exportCranePlacementWordMode(placement, p, mode); e != nil {
			t.Fatal(e)
		}
		doc, _ = readSnowWord0655(t, p)
		if strings.Count(doc, "Длины стрелок пропорциональны") != 14 || strings.Count(doc, "Колёсные нагрузки и координаты") != 14 || strings.Count(doc, "w:tblHeader") != 14 {
			t.Fatal("placement captions/headers")
		}
		if strings.Contains(doc, "</w:trPr><w:trPr>") {
			t.Fatal("duplicate row properties")
		}
		for k := 1; k <= 14; k++ {
			if !strings.Contains(doc, fmt.Sprintf("Рисунок %d. Длины стрелок", k)) || !strings.Contains(doc, fmt.Sprintf("Таблица %d. Колёсные нагрузки", k)) {
				t.Fatal(k)
			}
		}
	}
}
