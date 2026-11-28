//go:build windows

package main

import (
	"fmt"
	"strings"
)

const snowB14First = 14420
const snowSlideFirst = 14440

var snowSpecialIDs []int

func snowSpecialCreate() {
	field := func(id int, name string, y int) {
		create("STATIC", name, WS_CHILD|WS_VISIBLE, 24, y, 292, 22, snowFieldLabel(id))
		edit(id, "", 322, y-3, 195, 26)
		snowSpecialIDs = append(snowSpecialIDs, id, snowFieldLabel(id))
	}
	for i, label := range []string{"a основания, м", "b основания, м", "h вертикальной стенки, м", "h₁ подъёма (скат ≥45°), м", "S₀ по 10.1, кПа", "β направления, °"} {
		field(snowB14First+i, label, 412+35*i)
	}
	create("BUTTON", "Надстройка примыкает к парапету", WS_CHILD|WS_VISIBLE|0x00000003, 24, 629, 495, 26, snowB14First+6)
	snowSpecialIDs = append(snowSpecialIDs, snowB14First+6)
	create("STATIC", "Расчёт только местной зоны Б.14. Выберите неблагоприятное направление β.", WS_CHILD|WS_VISIBLE, 24, 670, 495, 62, snowB14First+7)
	snowSpecialIDs = append(snowSpecialIDs, snowB14First+7)
	for i, label := range []string{"S₀ по 10.1, кПа", "Фактический угол α, °", "L сползания в плане, м"} {
		field(snowSlideFirst+i, label, 412+35*i)
	}
	names := []string{}
	for _, m := range snowSlideMaterials {
		names = append(names, m.Name)
	}
	names = append(names, "Другой материал")
	create("STATIC", "Материал покрытия", WS_CHILD|WS_VISIBLE, 24, 518, 495, 22, snowSlideFirst+3)
	snowSpecialIDs = append(snowSpecialIDs, snowSlideFirst+3)
	combo(snowSlideFirst+4, names, 24, 543, 495)
	snowSpecialIDs = append(snowSpecialIDs, snowSlideFirst+4)
	field(snowSlideFirst+5, "ν (для другого материала)", 584)
	field(snowSlideFirst+6, "Источник коэффициента ν", 619)
	create("STATIC", "Нагрузка горизонтальная, кН/м. S₀ — нагрузка на кровлю, не вес снега на земле. γf=1,4.", WS_CHILD|WS_VISIBLE, 24, 666, 495, 70, snowSlideFirst+7)
	snowSpecialIDs = append(snowSpecialIDs, snowSlideFirst+7)
}
func snowSpecialShow(shape string) {
	for _, id := range snowSpecialIDs {
		snowShow(id, false)
	}
	if !snowSpecialShape(shape) {
		return
	}
	for _, id := range []int{snowRoofHeight, snowSpan, snowWidth, snowSkylightA, snowStep, snowLanternRise, snowCount, snowRoofLShape, snowRightRoofCaption, snowRoofLLevel, snowRoofLSpan, snowUpper, snowRoofLMode, snowRoofLValue, snowRoofLModeLabel, snowSlopeMainLabel, snowSlopeMode, snowSlopeValue, snowRightWarm, snowWarm, snowExposed, snowZonePlan, snowZonePlanCaption, snowFieldLabel(snowRoofHeight), snowFieldLabel(snowSpan), snowFieldLabel(snowWidth), snowFieldLabel(snowSkylightA), snowFieldLabel(snowStep), snowFieldLabel(snowLanternRise), snowFieldLabel(snowCount), snowFieldLabel(snowRoofLLevel), snowFieldLabel(snowRoofLSpan), snowFieldLabel(snowUpper)} {
		snowShow(id, false)
	}
	start := snowB14First
	if shape == "snow_slide" {
		start = snowSlideFirst
		set(snowLeftRoofCaption, "СПОЛЗАНИЕ СНЕГА (10.13)")
	} else {
		set(snowLeftRoofCaption, "НАДСТРОЙКА (Б.14)")
	}
	for _, id := range snowSpecialIDs {
		if id >= start && id < start+8 {
			snowShow(id, true)
		}
	}
	for i := 0; i < 8; i++ {
		id := snowFieldLabel(start + i)
		for _, v := range snowSpecialIDs {
			if v == id {
				snowShow(id, true)
			}
		}
	}
}
func snowSpecialFill(s SnowCalc) {
	for i := 0; i < 6; i++ {
		set(snowB14First+i, "")
	}
	snowBox(snowB14First+6, false)
	if g := s.B14; g != nil {
		for i, v := range []float64{g.A, g.B, g.H, g.H1, g.S0, g.Beta} {
			set(snowB14First+i, decimalInput(v, 5))
		}
		snowBox(snowB14First+6, g.AdjacentParapet)
	}
	for i := 0; i < 3; i++ {
		set(snowSlideFirst+i, "")
	}
	snowSetSel(snowSlideFirst+4, 0)
	set(snowSlideFirst+5, "")
	set(snowSlideFirst+6, "")
	if g := s.Slide; g != nil {
		for i, v := range []float64{g.S0, g.Alpha, g.Length} {
			set(snowSlideFirst+i, decimalInput(v, 5))
		}
		snowSetSel(snowSlideFirst+4, g.Material)
		if g.Material == len(snowSlideMaterials) {
			set(snowSlideFirst+5, decimalInput(g.Friction, 5))
			set(snowSlideFirst+6, g.FrictionSource)
		}
	}
}
func snowSpecialRead(s SnowCalc) (SnowCalc, error) {
	s.B14 = nil
	s.Slide = nil
	s.B14Result = nil
	s.SlideResult = nil
	var e error
	if s.Shape == "superstructure" {
		if s.Ground, e = snowReadGroundKpa(); e != nil {
			return s, e
		}
		if s.Gamma, e = snowNumber(snowGamma); e != nil {
			return s, e
		}
		g := SnowB14Input{AdjacentParapet: snowIsChecked(snowB14First + 6)}
		for i, v := range []*float64{&g.A, &g.B, &g.H, &g.H1, &g.S0, &g.Beta} {
			if i == 3 && strings.TrimSpace(get(snowB14First+i)) == "" {
				continue
			}
			*v, e = snowNumber(snowB14First + i)
			if e != nil {
				return s, fmt.Errorf("Б.14: заполните поле %d", i+1)
			}
		}
		s.B14 = &g
	} else {
		g := SnowSlideInput{Material: snowSel(snowSlideFirst + 4)}
		for i, v := range []*float64{&g.S0, &g.Alpha, &g.Length} {
			*v, e = snowNumber(snowSlideFirst + i)
			if e != nil {
				return s, fmt.Errorf("10.13: заполните поле %d", i+1)
			}
		}
		if g.Material == len(snowSlideMaterials) {
			g.Friction, e = snowNumber(snowSlideFirst + 5)
			if e != nil {
				return s, e
			}
			g.FrictionSource = get(snowSlideFirst + 6)
		}
		s.Slide = &g
	}
	s.Units = "kpa"
	return s, nil
}
