package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func Test0691DetailedSnowReports(t *testing.T) {
	type item struct {
		name     string
		raw      SnowCalc
		required []string
	}
	var items []item
	base := func(shape string) SnowCalc {
		s := sampleSnow(shape)
		s.JanuarySet = true
		s.JanuaryTemp = -20
		s.WinterWindSet = true
		s.WinterWind = 5.5
		s.Terrain = "А"
		s.Ground = 2
		s.Region = "IV"
		s.RoofHeight = 15
		return s
	}
	s := base("flat")
	s.Span = 120
	s.Width = 120
	s.LongitudinalSteps = []float64{30, 40, 50}
	items = append(items, item{"01 Плоская кровля - снос снега и план загружений", s, []string{"10.7"}})
	s = base("gable")
	s.Angle = 25
	s.RidgeEquipment = true
	items = append(items, item{"02 Двускатная - неравномерные и частичные", s, nil})
	s = base("vault")
	s.Span = 30
	s.Rise = 6
	s.SlopeMode = "height"
	items = append(items, item{"03 Свод - криволинейная эпюра", s, []string{"контрольных сечениях"}})
	s = base("multi_gable")
	s.Count = 3
	s.Angle = 35
	items = append(items, item{"04 Три двускатных пролёта", s, nil})
	s = base("multi_vault")
	s.Count = 3
	s.Span = 24
	s.Rise = 4
	s.SlopeMode = "height"
	items = append(items, item{"05 Три сводчатых пролёта", s, nil})
	s = base("skylight")
	s.Span = 70
	s.Width = 35
	s.SkylightWidth = 8
	s.H = 3
	s.LanternRise = 1
	s.Angle = 5
	items = append(items, item{"06 Широкая кровля с фонарём - местный занос", s, []string{"Снег с фонаря в этом варианте не переносим", "предварительного коэффициента"}})
	s = base("skylight")
	s.Span = 24
	s.Width = 30
	s.SkylightWidth = 6
	s.H = .5
	s.Ground = 3
	s.GroundLocal = true
	s.Angle = 5
	items = append(items, item{"07 Низкий фонарь - альтернативные схемы", s, nil})
	s = base("cone")
	s.RoofHeight = 24
	s.Span = 80
	s.Width = 80
	s.Angle = 25
	items = append(items, item{"08 Коническая крыша - пространственное загружение", s, []string{"10.8"}})
	s = base("dome")
	s.RoofHeight = 24
	s.Span = 80
	s.Width = 80
	s.Rise = 18
	s.SlopeMode = "height"
	s.DomeObstacles = true
	items = append(items, item{"09 Купол - неосесимметричные и частичные", s, []string{"(Б.11)"}})
	s = base("parapet")
	s.Span = 48
	s.Width = 30
	s.H = 2
	s.Ground = 1
	s.GroundLocal = true
	items = append(items, item{"10 Парапет - местный снеговой мешок", s, nil})
	s = base("gable")
	s.Angle = 30
	s.Span = 10
	s.Width = 20
	s.RoofHeight = 10
	s.RightRoof = &SnowRoofPart{Shape: "gable", Span: 10, Width: 20, RoofHeight: 12, Angle: 30, SlopeMode: "angle"}
	items = append(items, item{"11 Перепад двух двускатных кровель", s, []string{"предварительного коэффициента", "Ширину мешка"}})
	s = base("gable")
	s.Ground = 2
	s.Angle = 5
	s.Span = 40
	s.Width = 30
	s.RoofHeight = 10
	s.RightRoof = &SnowRoofPart{Shape: "skylight", Span: 40, Width: 30, RoofHeight: 10, Angle: 5, SlopeMode: "angle", SkylightWidth: 16, LanternHeight: 4}
	items = append(items, item{"12 Два пролёта с фонарём - Б.7", s, []string{"длина снегопереноса со стороны смежного пролёта"}})
	s = base("flat")
	s.Span = 18
	s.Width = 20
	s.RoofHeight = 12
	s.RightRoof = &SnowRoofPart{Shape: "flat", Span: 24, Width: 20, RoofHeight: 7}
	s.StepGap = .75
	items = append(items, item{"13 Перепад плоских кровель - разрыв", s, []string{"Разрыв не входит", "Ширину мешка"}})
	dir := t.TempDir()
	if v := os.Getenv("EBALA_QA_0691"); v != "" {
		dir = v
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	tables := regexp.MustCompile("(?s)<w:tbl>.*?</w:tbl>")
	var index strings.Builder
	for _, it := range items {
		t.Run(it.name, func(t *testing.T) {
			c, e := SnowCompute(it.raw)
			if e != nil {
				t.Fatal(e)
			}
			before, _ := json.Marshal(c)
			short, long := filepath.Join(dir, it.name+" - краткий.docx"), filepath.Join(dir, it.name+" - полный.docx")
			if e = ExportSnowWordMode(c, short, wordReportBrief); e != nil {
				t.Fatal(e)
			}
			if e = ExportSnowWordMode(c, long, wordReportFull); e != nil {
				t.Fatal(e)
			}
			after, _ := json.Marshal(c)
			if !bytes.Equal(before, after) {
				t.Fatal("report changed saved calculation")
			}
			a, ai := readSnowWord0655(t, short)
			b, bi := readSnowWord0655(t, long)
			if len(ai) != len(bi) {
				t.Fatal("different image count")
			}
			for k, v := range ai {
				if !bytes.Equal(v, bi[k]) {
					t.Fatal("different epure", k)
				}
			}
			at, bt := tables.FindAllString(a, -1), snow692ResultTables(tables.FindAllString(b, -1))
			if len(at) != len(bt) {
				t.Fatal("different table count", len(at), len(bt))
			}
			for i := range at {
				if at[i] != bt[i] {
					t.Fatal("different table", i)
				}
			}
			if strings.Contains(a, "<m:oMath>") {
				t.Fatal("brief contains calculations")
			}
			if !strings.Contains(b, "<m:oMath>") {
				t.Fatal("full lacks editable equations")
			}
			for _, v := range it.required {
				if !strings.Contains(b, tempXML(v)) {
					t.Fatalf("missing derivation %q", v)
				}
			}
			if strings.Contains(b, "требуется повторный расчёт") || strings.Contains(b, "сопоставление с действующей геометрией не подтверждено") {
				t.Fatal("fresh calculation has mismatched trace")
			}
			fmt.Fprintf(&index, "%s: %d исходных загружений, %d таблиц, %d рисунков, %d формул в полном отчёте.\r\n", it.name, len(c.Cases), len(bt), len(bi), strings.Count(b, "<m:oMath>"))
		})
	}
	if os.Getenv("EBALA_QA_0691") != "" {
		if e := os.WriteFile(filepath.Join(dir, "Содержание.txt"), []byte("\xef\xbb\xbf"+index.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}

func snow692ResultTables(a []string) []string {
	var b []string
	for _, v := range a {
		if !strings.Contains(v, "μ (расчёт нагрузок)") {
			b = append(b, v)
		}
	}
	return b
}

func Test0692ReportAudit(t *testing.T) {
	for _, shape := range []string{"cone", "dome"} {
		s := sampleSnow(shape)
		s.Span = 80
		s.Width = 80
		s.Angle = 25
		s.Rise = 18
		s.SlopeMode = "height"
		s.RoofHeight = 10
		if _, e := SnowCompute(s); e == nil {
			t.Fatal(shape, "accepted H<f")
		}
		s.RoofHeight = 30
		if _, e := SnowCompute(s); e != nil {
			t.Fatal(shape, e)
		}
	}
	s := sampleSnow("flat")
	s.Region = "IV"
	s.Ground = 1
	s.GroundLocal = true
	r := snow692GroundRows(s)
	if len(r) != 1 || r[0][1] != "2" {
		t.Fatal(r)
	}
	s.GroundLocal = false
	if !strings.Contains(snow692GroundRows(s)[1][1], "не сохранено") {
		t.Fatal("invented source")
	}
	s.Ground = 2
	if !strings.Contains(snow692GroundRows(s)[1][1], "Соответствует") {
		t.Fatal("regional source")
	}
	s = sampleSnow("multi_gable")
	s.Count = 3
	s.Angle = 35
	s.SlopeMode = "angle"
	z, e := SnowCompute(s)
	if e != nil {
		t.Fatal(e)
	}
	v := snowReportViews(z)
	w, mask := snowCompactReport(z, v)
	if len(w) >= len(v) || mask == "" {
		t.Fatal("partial compaction failed")
	}
	for _, p := range v {
		if !strings.Contains(strings.ToLower(p.Title), "частичн") {
			continue
		}
		for _, base := range w {
			if m, ok := snow692Mask(z, base, p); ok {
				for i, c := range p.Cases {
					if !snowNormSameProfile(c.Intervals, snowNormMaskedProfile(base.Cases[i].Intervals, m)) {
						t.Fatal("mask does not recover source")
					}
				}
				break
			}
		}
	}
	b := snow692LoadMethod(z, v)
	if strings.Count(b, "Пример определения нагрузок:") != 1 || !strings.Contains(b, ">0</w:t>") {
		t.Fatal("one nonzero substitution and zero load row required")
	}
	if snow693EquationResult("μ=0,123456") != "μ=0,123" || snow693EquationResult("μ≤0,123456") != "μ≤0,123456" {
		t.Fatal("display rounding")
	}
	numbered := snow693NumberViews(z, v)
	kept, masks := snowCompactReport(z, numbered)
	if masks == "" {
		t.Fatal("missing numbered partial references")
	}
	sections, _ := snow693Sections(z, kept, "4")
	for i, sec := range sections {
		if !strings.HasPrefix(sec.View.Title, fmt.Sprintf("Загружение %d. ", i+1)) {
			t.Fatal("nonconsecutive report numbering", sec.View.Title)
		}
	}
	if strings.Contains(b, "=0·") || strings.Contains(b, "≈") {
		t.Fatal("zero substitution or approximate sign")
	}
	// Check formatted, actually exported Word text, including a signed
	// mixed pair, a high-precision angle and a derived circular roof angle.
	dir := t.TempDir()
	for _, shape := range []string{"mono", "dome", "cone", "vault"} {
		raw := sampleSnow(shape)
		raw.Span = 12
		raw.Width = 24
		raw.RoofHeight = 20
		raw.Exposed = false
		raw.Angle = 40.1234
		raw.Rise = 2.34567
		if shape == "mono" {
			raw.Angle = -40.1234
			raw.RoofHeight = 10 + 12*math.Tan(40.1234*math.Pi/180)
			raw.RightRoof = &SnowRoofPart{Shape: "mono", Span: 12, Width: 24, Angle: -20.23456, SlopeMode: "angle", RoofHeight: 10}
		}
		if shape == "dome" || shape == "vault" {
			raw.SlopeMode = "height"
		}
		z, e := SnowCompute(raw)
		if e != nil {
			t.Fatal(e)
		}
		for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
			p := filepath.Join(dir, fmt.Sprintf("%s_%v.docx", shape, mode))
			if e = ExportSnowWordMode(z, p, mode); e != nil {
				t.Fatal(e)
			}
			doc, _ := readSnowWord0655(t, p)
			if m := regexp.MustCompile(`[0-9]+[,.][0-9]{2,}\s*°`).FindString(doc); m != "" {
				t.Fatal("angle precision in Word", shape, m)
			}
			if shape == "mono" && (!strings.Contains(doc, ">-40,1</w:t>") || !strings.Contains(doc, ">-20,2</w:t>")) {
				t.Fatal("angle table not rounded")
			}
		}
	}
}

func Test0694BoundaryLoads(t *testing.T) {
	for _, tc := range []struct {
		shape string
		angle float64
		extra bool
	}{
		{"mono", -30.4, true}, {"mono", 29.6, false}, {"mono", 59.7, false}, {"mono", 60.2, false},
		{"gable", 14.7, true}, {"gable", 15.3, false}, {"gable", 40.3, true}, {"multi_gable", 29.7, true}, {"cone", 29.7, true},
	} {
		t.Run(fmt.Sprintf("%s_%g", tc.shape, tc.angle), func(t *testing.T) {
			s := sampleSnow(tc.shape)
			s.Angle = tc.angle
			s.SlopeMode = "angle"
			s.Span = 18
			s.Width = 24
			s.RoofHeight = 40
			s.Count = 3
			s.Exposed = false
			s.WarmRoof = false
			s.JanuarySet = true
			s.JanuaryTemp = -10
			base, e := snowComputeBase(s)
			if e != nil {
				t.Fatal(e)
			}
			z, e := SnowCompute(s)
			if e != nil {
				t.Fatal(e)
			}
			if len(z.BoundaryWarnings) > 0 {
				t.Fatal(z.BoundaryWarnings)
			}
			if z.Angle != base.Angle || z.Rise != base.Rise || len(z.Cases) < len(base.Cases) || !reflect.DeepEqual(z.Cases[:len(base.Cases)], base.Cases) {
				t.Fatal("actual calculation modified")
			}
			if (len(z.Cases) > len(base.Cases)) != tc.extra {
				t.Fatalf("base %d total %d; expected extra %v", len(base.Cases), len(z.Cases), tc.extra)
			}
			for _, c := range z.Cases[len(base.Cases):] {
				if len(c.Boundary) == 0 || !snow694Positive(c) {
					t.Fatal("invalid additional case")
				}
				for _, a := range c.Boundary {
					if math.Abs(a.Actual-a.Limit) > .5000001 {
						t.Fatal(a)
					}
				}
			}
			if tc.shape == "mono" && tc.angle == -30.4 && math.Abs(z.MaxMu(z.Cases[len(base.Cases)])-1) > 1e-8 {
				t.Fatal("boundary mu should be 1")
			}
			if tc.shape == "gable" && tc.angle == 14.7 {
				found := false
				for _, c := range z.Cases[len(base.Cases):] {
					if math.Abs(z.MaxMu(c)-1.25) < 1e-8 {
						found = true
					}
				}
				if !found {
					t.Fatal("boundary variant 2 absent")
				}
			}
		})
	}
}

func Test0694SignedAndReports(t *testing.T) {
	dir := t.TempDir()
	if v := os.Getenv("EBALA_QA_0694"); v != "" {
		dir = v
	}
	export := func(name string, s SnowCalc, zero, boundary bool) {
		t.Helper()
		z, e := SnowCompute(s)
		if e != nil {
			t.Fatal(e)
		}
		if len(z.BoundaryWarnings) > 0 {
			t.Fatal(z.BoundaryWarnings)
		}
		var briefDoc string
		var briefImgs map[string][]byte
		for _, mode := range []wordReportMode{wordReportBrief, wordReportFull} {
			suffix := "_full"
			if mode == wordReportBrief {
				suffix = "_brief"
			}
			p := filepath.Join(dir, name+suffix+".docx")
			if e = ExportSnowWordMode(z, p, mode); e != nil {
				t.Fatal(e)
			}
			doc, imgs := readSnowWord0655(t, p)
			if mode == wordReportBrief {
				briefDoc, briefImgs = doc, imgs
			} else {
				tables := regexp.MustCompile("(?s)<w:tbl>.*?</w:tbl>")
				if !reflect.DeepEqual(briefImgs, imgs) || !reflect.DeepEqual(tables.FindAllString(briefDoc, -1), snow692ResultTables(tables.FindAllString(doc, -1))) {
					t.Fatal("different brief and full results")
				}
			}
			if strings.Contains(doc, "Для правый пролёта") || strings.Contains(doc, "Для левый пролёта") || strings.Contains(doc, "Для Односкатное покрытие") {
				t.Fatal("incorrect grammar")
			}
			if name == "mono_pair_negative40" {
				if !strings.Contains(doc, ">-40</w:t>") || !strings.Contains(doc, ">0,667</w:t>") {
					t.Fatal("missing signed angle or mu")
				}
				if mode == wordReportFull && !strings.Contains(doc, "μ0=(60−40)/30=0,667") {
					t.Fatal("incorrect signed-angle derivation")
				}
			}
			if strings.Contains(doc, "Число вариантов снегового загружения:") || strings.Contains(doc, "Расчётные загружения и правила их совместного применения") {
				t.Fatal("obsolete report summary")
			}
			if zero {
				if len(imgs) != 0 || strings.Contains(doc, "<m:oMath") || !strings.Contains(doc, "Снеговая нагрузка на покрытие не учитывается") {
					t.Fatal("invalid zero roof report")
				}
			}
			if boundary {
				if !strings.Contains(doc, "граничный уклон") || !strings.Contains(doc, "рекомендуется проверить") || strings.Contains(doc, "требуется повторный расчёт") {
					t.Fatal("invalid boundary report")
				}
			}
		}
	}
	for _, a := range []float64{-20, 20} {
		for _, b := range []float64{-20, 20} {
			s := sampleSnow("mono")
			s.Angle = a
			s.SlopeMode = "angle"
			s.Span = 6
			s.Width = 24
			s.RoofHeight = 10
			s.Exposed = false
			rise := 6 * math.Tan(20*math.Pi/180)
			if a < 0 {
				s.RoofHeight += rise
			}
			rh := 10.
			if b > 0 {
				rh += rise
			}
			s.RightRoof = &SnowRoofPart{Shape: "mono", Span: 6, Width: 24, Angle: b, SlopeMode: "angle", RoofHeight: rh}
			z, e := SnowCompute(s)
			if e != nil {
				t.Fatal(e)
			}
			l, r := snowPairParts(z)
			if l.resolvedAngle() != a || r.resolvedAngle() != b || math.Abs(snowEdgeAtAbutment(l, true)-10) > 1e-8 || math.Abs(snowEdgeAtAbutment(r, false)-10) > 1e-8 {
				t.Fatalf("incorrect signed geometry: %+v %+v", l, r)
			}
			export(fmt.Sprintf("mono_pair_%g_%g", a, b), s, false, false)
		}
	}
	s := sampleSnow("mono")
	s.Angle = -30.4
	s.SlopeMode = "angle"
	s.RoofHeight = 40
	s.Exposed = false
	export("mono_negative_boundary", s, false, true)
	s.Angle = 60.2
	s.RoofHeight = 40
	export("mono_zero", s, true, false)
	for _, a := range []float64{-40, -30.4} {
		s := sampleSnow("mono")
		s.Angle = a
		s.SlopeMode = "angle"
		s.Span = 6
		s.Width = 24
		s.Exposed = false
		s.Ground = 2
		s.RoofHeight = 10 + 6*math.Tan(math.Abs(a)*math.Pi/180)
		s.RightRoof = &SnowRoofPart{Shape: "mono", Span: 6, Width: 24, Angle: -20, RoofHeight: 10, SlopeMode: "angle"}
		name := "mono_pair_negative40"
		if a == -30.4 {
			name = "mono_pair_boundary"
		}
		export(name, s, false, a == -30.4)
	}
	s = sampleSnow("gable")
	s.Angle = 30
	s.Span = 12
	s.Width = 24
	s.Ground = 2
	s.RoofHeight = 10 + 6*math.Tan(math.Pi/6)
	s.RightRoof = &SnowRoofPart{Shape: "skylight", Span: 18, Width: 24, Angle: 5, SlopeMode: "angle", RoofHeight: 10 + 9*math.Tan(5*math.Pi/180), SkylightWidth: 6, LanternHeight: 2}
	export("b7_triangle", s, false, false)
}
