//go:build windows

package main

import (
	"fmt"
	"math"
	"strings"
)

const snowB9First = 14320
const snowB9Canopy = 14350

var snowB9Handles []int

func snowB9ID(col, row int) int { return snowB9First + col*8 + row }
func snowB9Create() {
	for i, name := range []string{"Левое верхнее", "Пониженное", "Правое верхнее"} {
		x := 24 + i*165
		id := snowB9ID(i, 0)
		create("STATIC", name, WS_CHILD|WS_VISIBLE, x, 407, 158, 22, id)
		snowB9Handles = append(snowB9Handles, id)
		shapes := []string{"Плоская", "Двускатная", "Сводчатая", "Односкатная"}
		if i == 1 {
			shapes = shapes[:3]
		}
		id = snowB9ID(i, 1)
		combo(id, shapes, x, 432, 155)
		snowB9Handles = append(snowB9Handles, id)
		snowSetSel(id, 0)
		for j, label := range []string{"L, м", "B, м", "Z кромки, м", "α, ° / f, м"} {
			id = snowB9ID(i, j+2)
			y := 470 + j*34
			create("STATIC", label, WS_CHILD|WS_VISIBLE, x, y, 94, 22, snowFieldLabel(id))
			edit(id, "", x+97, y-3, 58, 26)
			snowB9Handles = append(snowB9Handles, id, snowFieldLabel(id))
		}
		id = snowB9ID(i, 6)
		create("STATIC", "Шаги вдоль B, м (через ;)", WS_CHILD, x, 654, 155, 22, snowFieldLabel(id))
		edit(id, "", x, 677, 155, 26)
		snowB9Handles = append(snowB9Handles, id, snowFieldLabel(id))
	}
	create("BUTTON", "Пониженное покрытие — навес", WS_CHILD|WS_VISIBLE|0x00000003, 24, 620, 495, 25, snowB9Canopy)
	snowB9Handles = append(snowB9Handles, snowB9Canopy)
}
func snowB9Show(on bool) {
	for _, id := range snowB9Handles {
		snowShow(id, on)
	}
	if !on {
		return
	}
	for _, id := range []int{snowRightRoofCaption, snowRoofLShape, snowRoofHeight, snowSpan, snowWidth, snowSlopeMainLabel, snowSlopeMode, snowSlopeValue, snowRoofLSpan, snowRoofLLevel, snowRoofLMode, snowRoofLValue, snowRoofLModeLabel, snowUpper, snowWarm, snowRightWarm, snowExposed, snowFieldLabel(snowRoofHeight), snowFieldLabel(snowSpan), snowFieldLabel(snowWidth), snowFieldLabel(snowRoofLSpan), snowFieldLabel(snowRoofLLevel), snowFieldLabel(snowUpper), snowZonePlan, snowZonePlanCaption, snowRightGap, snowFieldLabel(snowRightGap)} {
		snowShow(id, false)
	}
	set(snowLeftRoofCaption, "СХЕМА Б.9")
	for i := 0; i < 3; i++ {
		shape := snowSel(snowB9ID(i, 1))
		id := snowB9ID(i, 5)
		caption := "α, °"
		if shape == 2 {
			caption = "f, м"
		}
		set(snowFieldLabel(id), caption)
		snowShow(id, shape > 0)
		snowShow(snowFieldLabel(id), shape > 0)
		snowShow(snowB9ID(i, 6), shape == 0 || shape == 3)
		snowShow(snowFieldLabel(snowB9ID(i, 6)), shape == 0 || shape == 3)
	}
}
func snowB9Fill(s SnowCalc) {
	if s.DoubleStep == nil {
		for i := 0; i < 3; i++ {
			snowSetSel(snowB9ID(i, 1), 0)
			for j := 2; j <= 6; j++ {
				set(snowB9ID(i, j), "")
			}
		}
		snowBox(snowB9Canopy, false)
		return
	}
	g := s.DoubleStep
	for i, p := range []SnowRoofPart{g.Left, g.Middle, g.Right} {
		sh := 0
		switch p.Shape {
		case "gable":
			sh = 1
		case "vault":
			sh = 2
		case "mono":
			sh = 3
		}
		snowSetSel(snowB9ID(i, 1), sh)
		set(snowB9ID(i, 6), snowLongitudinalStepsText(p.LongitudinalSteps))
		v := p.resolvedAngle()
		if sh == 2 {
			v = p.Rise
		}
		for j, n := range []float64{p.Span, p.Width, p.EdgeLevel, v} {
			set(snowB9ID(i, j+2), decimalInput(n, 3))
		}
	}
	snowBox(snowB9Canopy, g.MiddleCanopy)
}
func snowB9ReadGeometry() (SnowDoubleStep, error) {
	g := SnowDoubleStep{MiddleCanopy: snowIsChecked(snowB9Canopy)}
	for i, p := range []*SnowRoofPart{&g.Left, &g.Middle, &g.Right} {
		j := snowSel(snowB9ID(i, 1))
		if j < 0 || j > 3 || i == 1 && j == 3 {
			return g, fmt.Errorf("Укажите профиль покрытия %d", i+1)
		}
		p.Shape = []string{"flat", "gable", "vault", "mono"}[j]
		if snowUsesLongitudinalSteps(p.Shape) {
			var e error
			p.LongitudinalSteps, e = snowParseLongitudinalSteps(get(snowB9ID(i, 6)))
			if e != nil {
				return g, fmt.Errorf("Покрытие %d: %w", i+1, e)
			}
			if len(p.LongitudinalSteps) > 0 {
				p.Width, e = snowLongitudinalWidth(p.LongitudinalSteps)
				if e != nil {
					return g, e
				}
			}
		}
		for k, dst := range []*float64{&p.Span, &p.Width, &p.EdgeLevel} {
			if k == 1 && len(p.LongitudinalSteps) > 0 {
				continue
			}
			v, e := snowNumber(snowB9ID(i, k+2))
			if e != nil || v <= 0 {
				return g, fmt.Errorf("Покрытие %d: укажите положительные L, B, Z", i+1)
			}
			*dst = v
		}
		p.SlopeMode = "angle"
		if j > 0 {
			v, e := snowNumber(snowB9ID(i, 5))
			if e != nil {
				return g, fmt.Errorf("Покрытие %d: укажите α или f", i+1)
			}
			if j == 2 {
				p.Rise = v
				if v <= 0 || v > p.Span/2 {
					return g, fmt.Errorf("Покрытие %d: необходимо 0 < f ≤ L/2", i+1)
				}
			} else {
				if math.Abs(v) >= 90 || j == 1 && v < 0 {
					return g, fmt.Errorf("Покрытие %d: недопустимый угол", i+1)
				}
				p.Angle = v
				run := p.Span
				if j == 1 {
					run /= 2
				}
				p.Rise = run * math.Tan(v*math.Pi/180)
			}
		}
		p.RoofHeight = p.EdgeLevel + math.Max(0, p.Rise)
	}
	return g, nil
}
func snowB9Read(s SnowCalc) (SnowCalc, error) {
	var e error
	if s.Gamma, e = snowNumber(snowGamma); e != nil {
		return s, e
	}
	if s.Ground, e = snowReadGroundKpa(); e != nil {
		return s, e
	}
	g, e := snowB9ReadGeometry()
	if e != nil {
		return s, e
	}
	s.DoubleStep = &g
	s.RightRoof = nil
	s.Shape = "double_step"
	s.StepGap = 0
	s.Span = g.Left.Span + g.Middle.Span + g.Right.Span
	s.Width = g.Middle.Width
	s.RoofHeight = math.Max(g.Left.RoofHeight, g.Right.RoofHeight)
	s.H = 0
	s.Angle = 0
	s.Rise = 0
	s.WarmRoof = false
	s.RidgeEquipment = false
	s.SlopeMode = "angle"
	if j := snowSel(snowTerrain); j >= 0 && j < 3 {
		s.Terrain = []string{"А", "В", "С"}[j]
	}
	s.Exposed = !snowIsChecked(snowExposed)
	s.Units = "kpa"
	if snowSel(snowUnits) == 1 {
		s.Units = "kgf"
	}
	s.JanuarySet = strings.TrimSpace(get(snowJanuary)) != ""
	if s.JanuarySet {
		if s.JanuaryTemp, e = snowNumber(snowJanuary); e != nil {
			return s, e
		}
	}
	s.WinterWindSet = strings.TrimSpace(get(snowWinterWind)) != ""
	if s.WinterWindSet {
		if s.WinterWind, e = snowNumber(snowWinterWind); e != nil {
			return s, e
		}
	}
	if s.JanuarySet != snowDraft.JanuarySet || s.JanuaryTemp != snowDraft.JanuaryTemp || s.WinterWindSet != snowDraft.WinterWindSet || s.WinterWind != snowDraft.WinterWind {
		s.ClimateOrigin = "manual"
		s.ClimateReferencePlace = ""
		s.ClimateReferenceRegion = ""
	}
	return s, nil
}
