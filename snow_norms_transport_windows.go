//go:build windows

package main

import (
	"fmt"
	"math"
	"strings"
)

const snowB8PanelButton = 14360
const snowB8Canopy = 14361
const snowB8First = 14370
const snowB8Hint = 14400

var snowB8PanelOpen bool
var snowB8IDs []int

func snowB8ID(col, row int) int { return snowB8First + col*12 + row }
func snowB8Create() {
	button(snowB8PanelButton, "Снегоперенос у перепада (Б.8)", 547, 448, 540, 28)
	for i, name := range []string{"Левая кровля", "Правая кровля"} {
		x := 547 + i*280
		id := snowB8ID(i, 0)
		create("STATIC", name, WS_CHILD|WS_VISIBLE, x, 481, 265, 22, id)
		snowB8IDs = append(snowB8IDs, id)
		id = snowB8ID(i, 1)
		combo(id, []string{"По форме кровли", "Без фонарей", "Продольный / ступень", "Поперечные фонари"}, x, 504, 265)
		snowSetSel(id, 0)
		snowB8IDs = append(snowB8IDs, id)
		for j, label := range []string{"l*, м", "h фонаря/ступени, м", "d от торца, м", "h спл. парапета, м", "β, ° (− обратный)", "φ, °"} {
			id = snowB8ID(i, j+2)
			y := 539 + j*29
			create("STATIC", label, WS_CHILD|WS_VISIBLE, x, y, 172, 22, snowFieldLabel(id))
			edit(id, "", x+174, y-3, 91, 25)
			snowB8IDs = append(snowB8IDs, id, snowFieldLabel(id))
		}
		id = snowB8ID(i, 8)
		create("BUTTON", "Есть парапет", WS_CHILD|WS_VISIBLE|0x00000003, x, 710, 260, 24, id)
		snowB8IDs = append(snowB8IDs, id)
		id = snowB8ID(i, 9)
		create("STATIC", "Участки от перепада (L:α; L:свод f/l)", WS_CHILD|WS_VISIBLE, x, 736, 265, 20, snowFieldLabel(id))
		edit(id, "", x, 758, 265, 26)
		snowB8IDs = append(snowB8IDs, id, snowFieldLabel(id))
	}
	create("BUTTON", "Нижняя кровля — навес", WS_CHILD|WS_VISIBLE|0x00000003, 547, 788, 265, 25, snowB8Canopy)
	snowB8IDs = append(snowB8IDs, snowB8Canopy)
	create("STATIC", "Пустые поля — по форме; d от общего торца.", WS_CHILD|WS_VISIBLE, 827, 789, 265, 22, snowB8Hint)
	snowB8IDs = append(snowB8IDs, snowB8Hint)
}
func snowB8Show(pair bool) {
	snowShow(snowB8PanelButton, false)
	snowB8PanelOpen = false // Extended transport UI is deferred to 0.67.x.
	on := false
	for _, id := range snowB8IDs {
		snowShow(id, on)
	}
	if pair {
		snowShow(snowZonePlanCaption, false)
	}
	if on {
		snowShow(snowZonePlan, false)
		set(snowB8PanelButton, "Скрыть параметры снегопереноса (Б.8)")
	} else {
		set(snowB8PanelButton, "Снегоперенос у перепада (Б.8)")
	}
}
func snowB8Fill(s SnowCalc) {
	var right *SnowTransportGeometry
	if s.RightRoof != nil {
		right = s.RightRoof.Transport
	}
	for i, g := range []*SnowTransportGeometry{s.LeftTransport, right} {
		snowSetSel(snowB8ID(i, 1), 0)
		for j := 2; j <= 7; j++ {
			set(snowB8ID(i, j), "")
		}
		set(snowB8ID(i, 9), "")
		snowBox(snowB8ID(i, 8), false)
		if g == nil {
			continue
		}
		v := 1
		if g.HasObstacle {
			v = 2
		}
		if g.TransverseLantern {
			v = 3
		}
		snowSetSel(snowB8ID(i, 1), v)
		beta := g.Beta
		if g.ReverseBeta {
			beta = -beta
		}
		for j, val := range []float64{g.ObstacleDistance, g.ObstacleHeight, g.EndDistance, g.SolidParapetHeight, beta, g.Phi} {
			set(snowB8ID(i, j+2), decimalInput(val, 4))
		}
		snowBox(snowB8ID(i, 8), g.Parapet)
		set(snowB8ID(i, 9), snowFormatTransportProfiles(g.Profiles))
	}
	snowBox(snowB8Canopy, s.LowerCanopy)
	left, rightCanopy := s.LeftCanopy, s.RightCanopy
	if s.LowerCanopy && !left && !rightCanopy && s.RightRoof != nil {
		g := s
		snowResolveSlope(&g)
		l := SnowRoofPart{Shape: g.Shape, Span: g.Span, Angle: g.Angle, Rise: g.Rise, SlopeMode: g.SlopeMode, RoofHeight: g.RoofHeight}
		left = snowLowerCanopyForPair(l, *s.RightRoof, true, false)
		rightCanopy = snowLowerCanopyForPair(l, *s.RightRoof, false, true)
	}
	snowBox(snowLeftCanopy, left)
	snowBox(snowRightCanopy, rightCanopy)
}
func snowB8ReadTransport(p SnowRoofPart, col int) (*SnowTransportGeometry, error) {
	var fields [6]string
	for j := range fields {
		fields[j] = get(snowB8ID(col, j+2))
	}
	return snowParseB8Transport(p, col, col == 0, snowSel(snowB8ID(col, 1)), fields, get(snowB8ID(col, 9)), snowIsChecked(snowB8ID(col, 8)))
}

func snowParseB8Transport(p SnowRoofPart, index int, left bool, sel int, fields [6]string, profile string, parapet bool) (*SnowTransportGeometry, error) {
	if sel < 0 {
		sel = 0
	}
	has := sel != 0 || parapet
	for _, input := range fields {
		if strings.TrimSpace(input) != "" {
			has = true
		}
	}
	profile = strings.TrimSpace(profile)
	if profile != "" {
		has = true
	}
	if !has {
		return nil, nil
	}
	p.Transport = nil
	g := snowTransportDefault(p)
	if left && p.Shape == "mono" {
		g.ReverseBeta = !g.ReverseBeta
	}
	switch sel {
	case 1:
		g.HasObstacle = false
		g.TransverseLantern = false
	case 2:
		g.HasObstacle = true
		g.TransverseLantern = false
	case 3:
		g.HasObstacle = false
		g.TransverseLantern = true
	}
	for j, dst := range []*float64{&g.ObstacleDistance, &g.ObstacleHeight, &g.EndDistance, &g.SolidParapetHeight, &g.Beta, &g.Phi} {
		if strings.TrimSpace(fields[j]) == "" {
			continue
		}
		v, e := parseNumber(fields[j])
		if e != nil || !num(v) || j != 4 && v < 0 {
			return nil, fmt.Errorf("Кровля %d: неверный параметр снегопереноса", index+1)
		}
		if j == 4 {
			g.ReverseBeta = v < 0
			v = math.Abs(v)
		}
		*dst = v
	}
	if g.HasObstacle && (g.ObstacleDistance <= 0 || g.ObstacleDistance > p.Span || g.ObstacleHeight <= 0) {
		return nil, fmt.Errorf("Кровля %d: укажите 0 < l* ≤ L и положительную высоту фонаря/ступени", index+1)
	}
	if g.EndDistance > p.Width {
		return nil, fmt.Errorf("Кровля %d: d не должно превышать B", index+1)
	}
	if g.Beta >= 90 || g.Phi >= 90 {
		return nil, fmt.Errorf("Кровля %d: β и φ должны быть меньше 90°", index+1)
	}
	g.Parapet = parapet
	ps, e := snowParseTransportProfiles(profile)
	if e != nil {
		return nil, e
	}
	g.Profiles = ps
	return &g, nil
}
