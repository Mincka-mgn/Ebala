package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func Test06914IceWordModes(t *testing.T) {
	base := IceLoadCalc{Region: "IV", BaseMM: 15, Shape: "round", DiameterMM: 55, HeightStart: 7.5, HeightEnd: 25, HeightStep: 5, HighZone: "ordinary"}
	cases := []IceLoadCalc{base}
	v := base
	v.HeightStart = 2
	v.Wind = IceWindInput{Enabled: true, Zone: "III", Terrain: "B", Drag: 1.2}
	cases = append(cases, v)
	v = base
	v.Shape = "surface_small"
	cases = append(cases, v)
	v.Shape = "surface_study"
	v.Mu2 = .4
	v.Wind = IceWindInput{Enabled: true, Zone: "III", Terrain: "A", Drag: 1.2, DragIced: 1.3, PulseVerified: true, PulseRatio: .4, PulseSource: "Контрольное значение"}
	cases = append(cases, v)
	v = base
	v.HeightStart = 130
	v.HeightEnd = 230
	v.HeightStep = 30
	cases = append(cases, v)
	v = base
	v.Shape = "round_wire"
	v.HeightStart = 250
	v.HeightEnd = 400
	v.HeightStep = 50
	cases = append(cases, v)
	v = base
	v.HeightStart = 400
	v.HeightEnd = 400
	cases = append(cases, v)
	for j, s := range cases {
		t.Run(fmt.Sprint(j), func(t *testing.T) {
			s, e := IceCompute(s)
			if e != nil {
				t.Fatal(e)
			}
			dir := t.TempDir()
			paths := []string{filepath.Join(dir, "brief.docx"), filepath.Join(dir, "full.docx")}
			for k, m := range []wordReportMode{wordReportBrief, wordReportFull} {
				if e = ExportIceWordMode(s, paths[k], m); e != nil {
					t.Fatal(e)
				}
			}
			brief, _ := readSnowWord0655(t, paths[0])
			full, _ := readSnowWord0655(t, paths[1])
			if strings.Contains(brief, "<m:oMath>") || strings.Contains(brief, "Методика расчёта") {
				t.Fatal("brief method")
			}
			if !strings.Contains(full, "<m:oMath>") || !strings.Contains(full, "Пример численной подстановки") {
				t.Fatal("full method")
			}
			if strings.Contains(full, "по формуле (12.1)") != s.IsRound() || strings.Contains(full, "по формуле (12.2)") == s.IsRound() {
				t.Fatal("wrong normative formula")
			}
			if strings.Contains(full, "Ветровая нагрузка</w:t>") != s.Wind.Enabled {
				t.Fatal("wind method")
			}
			if s.Wind.Enabled && !s.Wind.PulseVerified && !strings.Contains(brief, "учтена только средняя составляющая") {
				t.Fatal("missing completeness")
			}
			if s.Wind.PulseVerified && !strings.Contains(full, "1+r") {
				t.Fatal("pulse method")
			}
			for _, n := range []float64{s.Points[0].Norm, s.Points[0].Design} {
				if !strings.Contains(full, "="+word68Number(n, 3)+" "+s.NormUnit()) {
					t.Fatal("numeric substitution", n)
				}
			}
		})
	}
}

func Test06914WordPresentation(t *testing.T) {
	if word06914Trim("110 кН; 1,50; 165,0; 13,75; 6,000; СП 35.13330.2011") != "110 кН; 1,5; 165; 13,75; 6; СП 35.13330.2011" {
		t.Fatal("decimal presentation")
	}
	s := TempSelection{Group: "СП 35 · транспорт", Title: "Автомобильная нагрузка А11", Params: map[string]interface{}{"K": 11.0}}
	_, n, g, c := word06914Transport(s)
	if !strings.Contains(n, "110 кН") || !strings.Contains(n, "11 кН/м") || !strings.Contains(c, "165 кН") || !strings.Contains(c, "13,75 кН/м") || g != "Тележка: 1,5; Распределённая часть: 1,25" {
		t.Fatal(n, g, c)
	}
	for _, x := range []struct {
		r, t, c int
		name    string
	}{{1, 0, 0, "ВРЕМЕННЫЕ НАГРУЗКИ"}, {0, 1, 0, "ТРАНСПОРТНЫЕ НАГРУЗКИ"}, {0, 0, 1, "МОСТОВЫЕ КРАНЫ. КОЛЁСНЫЕ НАГРУЗКИ"}, {1, 1, 1, "ОБЩАЯ ВЕДОМОСТЬ НАГРУЗОК"}} {
		if word06914Title(TempReport{}, x.r, x.t, x.c) != x.name {
			t.Fatal(x)
		}
	}
}
