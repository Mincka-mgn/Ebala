//go:build windows

package main

import (
	"fmt"
	"math"
	"strings"
	"syscall"
	"unsafe"
)

// The experimental constructor retains the exact control text while
// validating the numerical SnowRoofAssembly independently.
const (
	snowAssemblyPlus         = 14500
	snowAssemblyMinus        = 14501
	snowAssemblySlider       = 14502
	snowAssemblyRange        = 14503
	snowAssemblyLanternLeft  = 14504
	snowAssemblyLanternRight = 14505
)

func snowAssemblyRead(s SnowCalc) (SnowCalc, error) {
	snowAssemblyCapturePair()
	a, err := snowAssemblyReadGeometry()
	if err != nil {
		return s, err
	}
	return snowAssemblyReadClimate(s, &a)
}

func snowAssemblyReadGeometry() (SnowRoofAssembly, error) {
	spans, joins := snowAssemblyRawSpans, snowAssemblyRawJoins
	if !snowAssemblyUIActive() {
		spans = []snowAssemblyRawSpan{snowAssemblyCaptureColumn(0, snowAssemblyRawSpan{})}
		joins = nil
		if snowSel(snowRoofLShape) > 0 {
			spans = append(spans, snowAssemblyCaptureColumn(1, snowAssemblyRawSpan{}))
			joins = append(joins, snowAssemblyRawJoin{Gap: get(snowRightGap), Canopy: snowIsChecked(snowB8Canopy)})
		}
	}
	a := SnowRoofAssembly{Spans: make([]SnowAssemblySpan, len(spans)), Joins: make([]SnowRoofJoin, len(joins))}
	for i, raw := range spans {
		p, err := raw.readRoof(i)
		if err != nil {
			return a, err
		}
		a.Spans[i] = p
	}
	for i, raw := range joins {
		gap, err := snowAssemblyOptionalNumber(raw.Gap)
		if err != nil || gap < 0 {
			return a, fmt.Errorf("Сопряжение %d–%d: разрыв должен быть неотрицательным", i+1, i+2)
		}
		a.Joins[i] = SnowRoofJoin{Gap: gap, LowerCanopy: raw.Canopy}
	}
	return a, nil
}

func snowAssemblyReadClimate(s SnowCalc, a *SnowRoofAssembly) (SnowCalc, error) {
	var err error
	s.Gamma, err = snowNumber(snowGamma)
	if err != nil {
		return s, fmt.Errorf("γf: %w", err)
	}
	s.Ground, err = snowReadGroundKpa()
	if err != nil || s.Ground <= 0 {
		return s, fmt.Errorf("Укажите Sg или снеговой район")
	}
	if i := snowSel(snowRegion); i >= 0 && i < len(snowOptions) {
		s.Region = snowOptions[i]
	}
	if i := snowSel(snowTerrain); i >= 0 && i < 3 {
		s.Terrain = []string{"А", "В", "С"}[i]
	}
	if err := snowReadClimateControls(&s); err != nil {
		return s, err
	}
	s.RoofAssembly, s.RightRoof, s.Cases = a, nil, nil
	return s, nil
}

func snowReadClimateControls(s *SnowCalc) error {
	var err error
	s.Exposed = !snowIsChecked(snowExposed)
	s.Units = "kpa"
	if snowSel(snowUnits) == 1 {
		s.Units = "kgf"
	}
	s.JanuarySet = strings.TrimSpace(get(snowJanuary)) != ""
	if s.JanuarySet {
		if s.JanuaryTemp, err = snowNumber(snowJanuary); err != nil {
			return fmt.Errorf("Температура января: %w", err)
		}
	}
	s.WinterWindSet = strings.TrimSpace(get(snowWinterWind)) != ""
	if s.WinterWindSet {
		if s.WinterWind, err = snowNumber(snowWinterWind); err != nil {
			return fmt.Errorf("Скорость ветра: %w", err)
		}
	}
	if s.JanuarySet != snowDraft.JanuarySet || s.JanuarySet && s.JanuaryTemp != snowDraft.JanuaryTemp || s.WinterWindSet != snowDraft.WinterWindSet || s.WinterWindSet && s.WinterWind != snowDraft.WinterWind {
		s.ClimateOrigin = "manual"
		s.ClimateReferencePlace = ""
		s.ClimateReferenceRegion = ""
	}

	return nil
}

func snowAssemblyOptionalNumber(s string) (float64, error) {
	if strings.TrimSpace(s) == "" {
		return 0, nil
	}
	return parseNumber(s)
}

func (r snowAssemblyRawSpan) readRoof(index int) (SnowAssemblySpan, error) {
	sp := r.Base
	if r.Shape < 0 || r.Shape >= 5 {
		return sp, fmt.Errorf("Кровля %d: выберите форму", index+1)
	}
	p := SnowRoofPart{Shape: snowKindKeys[r.Shape], WarmRoof: r.Warm, SlopeMode: "angle"}
	if p.Shape != "skylight" {
		sp.LanternBase = ""
	}
	fields := []struct {
		label, s string
		dst      *float64
	}{
		{"H", r.Height, &p.RoofHeight}, {"L", r.Span, &p.Span}, {"B", r.Width, &p.Width},
	}
	if p.Shape != "flat" {
		slope := &p.Angle
		if r.Mode == 1 || p.Shape == "vault" || sp.LanternBase == "vault" {
			p.SlopeMode = "height"
			slope = &p.Rise
		}
		fields = append(fields, struct {
			label, s string
			dst      *float64
		}{"уклон или подъём", r.Slope, slope})
	}
	if p.Shape == "skylight" {
		fields = append(fields, struct {
			label, s string
			dst      *float64
		}{"a", r.A, &p.SkylightWidth}, struct {
			label, s string
			dst      *float64
		}{"h₁", r.H1, &p.LanternHeight})
		v, err := snowAssemblyOptionalNumber(r.F)
		if err != nil {
			return sp, fmt.Errorf("Кровля %d, подъём фонаря: %w", index+1, err)
		}
		p.LanternRise = v
	}
	for _, f := range fields {
		v, err := parseNumber(f.s)
		if err != nil || strings.TrimSpace(f.s) == "" {
			return sp, fmt.Errorf("Кровля %d: введите числовое значение для %s", index+1, f.label)
		}
		*f.dst = v
	}
	sp.Roof, sp.RidgeEquipment = p, r.Ridge && p.Shape == "gable"
	sp = sp.resolved()
	var err error
	sp.Roof.Transport, err = snowParseB8Transport(sp.Roof, index, index == 0, r.TransportMode, r.Transport, r.TransportProfile, r.Parapet)
	return sp, err
}

func snowAssemblyStoreDraft() {
	if !devTestEnabled || activePage != "snow" || snowCurrentTab != 0 {
		return
	}
	if !snowAssemblyMultiUIEnabled || !snowAssemblyUIAllowed() {
		project.SnowDraft = nil
		return
	}
	d := &SnowAssemblyDraft{
		BlockID: snowCurrentBlockID, Pair: snowAssemblyPair, Constructed: snowAssemblyExplicit,
		Region: snowSel(snowRegion), Terrain: snowSel(snowTerrain), Units: snowSel(snowUnits),
		Ground: get(snowGround), Gamma: get(snowGamma), January: get(snowJanuary),
		WinterWind: get(snowWinterWind), Obstructed: snowIsChecked(snowExposed),
	}
	if snowAssemblyUIActive() {
		snowAssemblyCapturePair()
		d.Spans = append(d.Spans, snowAssemblyRawSpans...)
		d.Joins = append(d.Joins, snowAssemblyRawJoins...)
	} else {
		d.Spans = append(d.Spans, snowAssemblyCaptureColumn(0, snowAssemblyRawSpan{}))
		if snowSel(snowRoofLShape) > 0 {
			d.Spans = append(d.Spans, snowAssemblyCaptureColumn(1, snowAssemblyRawSpan{}))
			d.Joins = append(d.Joins, snowAssemblyRawJoin{Gap: get(snowRightGap), Canopy: snowIsChecked(snowB8Canopy)})
		}
	}
	project.SnowDraft = d
}

func snowAssemblyRestoreDraft(d *SnowAssemblyDraft) {
	if !devTestEnabled || !d.valid() || d.BlockID != snowCurrentBlockID {
		return
	}
	for _, p := range d.Spans {
		if p.Shape < 0 || p.Shape >= 5 {
			return
		}
	}
	snowAssemblyReset()
	snowAssemblyExplicit = d.Constructed || len(d.Spans) >= 3
	snowAssemblyLoading = true
	snowSetSel(snowRegion, d.Region)
	snowSetSel(snowTerrain, d.Terrain)
	snowSetSel(snowUnits, d.Units)
	set(snowGround, d.Ground)
	set(snowGamma, d.Gamma)
	set(snowJanuary, d.January)
	set(snowWinterWind, d.WinterWind)
	snowBox(snowExposed, d.Obstructed)
	switch len(d.Spans) {
	case 1:
		snowAssemblyPutColumn(0, d.Spans[0])
		snowSetSel(snowRoofLShape, 0)
	case 2:
		snowAssemblyPutColumn(0, d.Spans[0])
		snowAssemblyPutColumn(1, d.Spans[1])
		set(snowRightGap, d.Joins[0].Gap)
		snowBox(snowB8Canopy, d.Joins[0].Canopy)
	default:
		snowAssemblyRawSpans = append(snowAssemblyRawSpans, d.Spans...)
		snowAssemblyRawJoins = append(snowAssemblyRawJoins, d.Joins...)
		snowAssemblyShowPair(d.Pair)
	}
	snowAssemblyLoading = false
	unit := "kpa"
	if d.Units == 1 {
		unit = "kgf"
	}
	snowGroundUpdateUnitLabel(unit)
	snowLayout()
}

var snowAssemblyRawSpans []snowAssemblyRawSpan
var snowAssemblyRawJoins []snowAssemblyRawJoin
var snowAssemblyPair int
var snowAssemblyLoading bool
var snowAssemblyExplicit bool

func snowAssemblyUseModel() bool {
	if !devTestEnabled {
		return false
	}
	if snowAssemblyUIActive() {
		return true
	}
	if !snowAssemblyExplicit {
		return false
	}
	left, right := snowSel(snowShape), snowSel(snowRoofLShape)
	return right > 0 && (left == 4 || right == 5) || left == 4 && snowSel(snowAssemblyLanternLeft) == 1
}

const snowAssemblyMultiUIEnabled = false

func snowAssemblyUIActive() bool {
	return snowAssemblyMultiUIEnabled && devTestEnabled && len(snowAssemblyRawSpans) >= 3
}
func snowAssemblyUIAllowed() bool {
	i := snowSel(snowShape)
	return i >= 0 && i < 5
}

func snowAssemblyCreate() {
	if !devTestEnabled {
		return
	}
	button(snowAssemblyPlus, "+", 435, 320, 39, 25)
	button(snowAssemblyMinus, "−", 480, 320, 39, 25)
	create("SCROLLBAR", "", WS_CHILD|WS_VISIBLE|0x10000, 24, 528, 355, 22, snowAssemblySlider)
	create("STATIC", "", WS_CHILD|WS_VISIBLE, 387, 530, 132, 22, snowAssemblyRange)
	for i, id := range []int{snowAssemblyLanternLeft, snowAssemblyLanternRight} {
		x := []int{24, 271}[i]
		create("STATIC", "Под фонарём", WS_CHILD|WS_VISIBLE, x, 756, 111, 22, snowFieldLabel(id))
		combo(id, []string{"Два ската", "Свод"}, x+113, 752, 122)
		snowSetSel(id, 0)
	}
}

func snowAssemblyCaptureColumn(col int, base snowAssemblyRawSpan) snowAssemblyRawSpan {
	var ids [7]int
	if col == 0 {
		base.Shape = snowSel(snowShape)
		base.Mode = snowSel(snowSlopeMode)
		ids = [7]int{snowRoofHeight, snowSpan, snowWidth, snowSlopeValue, snowSkylightA, snowStep, snowLanternRise}
		base.Warm = snowIsChecked(snowWarm)
		if !snowAssemblyUIActive() {
			base.Ridge = snowIsChecked(snowRidge)
		}
	} else {
		base.Shape = snowSel(snowRoofLShape) - 1
		base.Mode = snowSel(snowRoofLMode)
		ids = [7]int{snowRoofLLevel, snowRoofLSpan, snowUpper, snowRoofLValue, snowRightA, snowRightHF, snowRightLanternRise}
		base.Warm = snowIsChecked(snowRightWarm)
	}
	for i, dst := range []*string{&base.Height, &base.Span, &base.Width, &base.Slope, &base.A, &base.H1, &base.F} {
		*dst = get(ids[i])
	}
	base.TransportMode = snowSel(snowB8ID(col, 1))
	for j := range base.Transport {
		base.Transport[j] = get(snowB8ID(col, j+2))
	}
	base.TransportProfile = get(snowB8ID(col, 9))
	base.Parapet = snowIsChecked(snowB8ID(col, 8))
	if base.Shape == 4 && snowSel(snowAssemblyLanternLeft+col) == 1 {
		base.Base.LanternBase = "vault"
	} else {
		base.Base.LanternBase = ""
	}
	return base
}

func snowAssemblyPutColumn(col int, p snowAssemblyRawSpan) {
	var ids [7]int
	if col == 0 {
		snowSetSel(snowShape, p.Shape)
		snowSetSel(snowSlopeMode, p.Mode)
		snowPrevSlopeMode = p.Mode
		ids = [7]int{snowRoofHeight, snowSpan, snowWidth, snowSlopeValue, snowSkylightA, snowStep, snowLanternRise}
		snowBox(snowWarm, p.Warm)
		snowBox(snowRidge, p.Ridge)
	} else {
		snowSetSel(snowRoofLShape, p.Shape+1)
		snowSetSel(snowRoofLMode, p.Mode)
		snowPrevRightSlopeMode = p.Mode
		ids = [7]int{snowRoofLLevel, snowRoofLSpan, snowUpper, snowRoofLValue, snowRightA, snowRightHF, snowRightLanternRise}
		snowBox(snowRightWarm, p.Warm)
	}
	for i, v := range []string{p.Height, p.Span, p.Width, p.Slope, p.A, p.H1, p.F} {
		set(ids[i], v)
	}
	snowSetSel(snowB8ID(col, 1), p.TransportMode)
	for j, v := range p.Transport {
		set(snowB8ID(col, j+2), v)
	}
	set(snowB8ID(col, 9), p.TransportProfile)
	snowBox(snowB8ID(col, 8), p.Parapet)
	base := 0
	if p.Base.LanternBase == "vault" {
		base = 1
	}
	snowSetSel(snowAssemblyLanternLeft+col, base)
}

func snowAssemblyCapturePair() {
	if !snowAssemblyUIActive() || snowAssemblyLoading {
		return
	}
	i := snowAssemblyPair
	if i < 0 || i+1 >= len(snowAssemblyRawSpans) {
		return
	}
	snowAssemblyRawSpans[i] = snowAssemblyCaptureColumn(0, snowAssemblyRawSpans[i])
	snowAssemblyRawSpans[i+1] = snowAssemblyCaptureColumn(1, snowAssemblyRawSpans[i+1])
	snowAssemblyRawJoins[i] = snowAssemblyRawJoin{Gap: get(snowRightGap), Canopy: snowIsChecked(snowB8Canopy)}
}

func snowAssemblyShowPair(i int) {
	if len(snowAssemblyRawSpans) < 2 {
		return
	}
	if i < 0 {
		i = 0
	}
	if i > len(snowAssemblyRawSpans)-2 {
		i = len(snowAssemblyRawSpans) - 2
	}
	snowAssemblyPair = i
	snowAssemblyLoading = true
	snowAssemblyPutColumn(0, snowAssemblyRawSpans[i])
	snowAssemblyPutColumn(1, snowAssemblyRawSpans[i+1])
	set(snowRightGap, snowAssemblyRawJoins[i].Gap)
	snowBox(snowB8Canopy, snowAssemblyRawJoins[i].Canopy)
	snowAssemblyLoading = false
	snowLayout()
}

func snowAssemblyReset() {
	snowAssemblyRawSpans = nil
	snowAssemblyRawJoins = nil
	snowAssemblyPair = 0
	snowAssemblyExplicit = false
	for _, id := range []int{snowAssemblyLanternLeft, snowAssemblyLanternRight} {
		if controls[id] != 0 {
			snowSetSel(id, 0)
		}
	}
}

func snowAssemblyRawFromModel(p SnowAssemblySpan) snowAssemblyRawSpan {
	r := p.Roof
	s := snowAssemblyRawSpan{Base: p, Shape: snowIndex(r.Shape), Height: decimalInput(r.RoofHeight, 3), Span: decimalInput(r.Span, 3), Width: decimalInput(r.Width, 3), Slope: decimalInput(r.Angle, 3), A: decimalInput(r.SkylightWidth, 3), H1: decimalInput(r.LanternHeight, 3), F: decimalInput(r.LanternRise, 3), Warm: r.WarmRoof, Ridge: p.RidgeEquipment}
	if r.SlopeMode == "height" || r.Shape == "vault" || p.LanternBase == "vault" {
		s.Mode = 1
		s.Slope = decimalInput(r.Rise, 3)
	}
	if g := r.Transport; g != nil {
		s.TransportMode = 1
		if g.HasObstacle {
			s.TransportMode = 2
		}
		if g.TransverseLantern {
			s.TransportMode = 3
		}
		beta := g.Beta
		if g.ReverseBeta {
			beta = -beta
		}
		for i, v := range []float64{g.ObstacleDistance, g.ObstacleHeight, g.EndDistance, g.SolidParapetHeight, beta, g.Phi} {
			s.Transport[i] = decimalInput(v, 4)
		}
		s.TransportProfile = snowFormatTransportProfiles(g.Profiles)
		s.Parapet = g.Parapet
	}
	return s
}

func snowAssemblyUIFill(s SnowCalc) {
	snowAssemblyReset()
	if !devTestEnabled || s.RoofAssembly == nil {
		return
	}
	if s.RoofAssembly.validateTopology() != nil {
		return
	}
	snowAssemblyExplicit = true
	for _, p := range s.RoofAssembly.Spans {
		snowAssemblyRawSpans = append(snowAssemblyRawSpans, snowAssemblyRawFromModel(p))
	}
	for _, j := range s.RoofAssembly.Joins {
		snowAssemblyRawJoins = append(snowAssemblyRawJoins, snowAssemblyRawJoin{Gap: decimalInput(j.Gap, 3), Canopy: j.LowerCanopy})
	}
	if len(snowAssemblyRawSpans) == 1 {
		snowAssemblyPutColumn(0, snowAssemblyRawSpans[0])
		snowSetSel(snowRoofLShape, 0)
	} else {
		snowAssemblyShowPair(0)
	}
}

func snowAssemblyUILayout() {
	if !devTestEnabled || controls[snowAssemblyPlus] == 0 {
		return
	}
	on := snowCurrentTab == 0 && snowAssemblyUIAllowed()
	multi := snowAssemblyUIActive() && on
	for i, id := range []int{snowAssemblyLanternLeft, snowAssemblyLanternRight} {
		shape, mode := snowSel(snowShape), snowSlopeMode
		if i == 1 {
			shape, mode = snowSel(snowRoofLShape)-1, snowRoofLMode
		}
		show := on && snowAssemblyExplicit && shape == 4
		snowShow(id, show)
		snowShow(snowFieldLabel(id), show)
		if show && snowSel(id) == 1 {
			snowSetSel(mode, 1)
			u32.NewProc("EnableWindow").Call(controls[mode], 0)
		}
	}
	for _, id := range []int{snowAssemblyPlus, snowAssemblyMinus} {
		snowShow(id, on && snowAssemblyMultiUIEnabled)
	}
	for _, id := range []int{snowAssemblySlider, snowAssemblyRange} {
		snowShow(id, multi)
	}
	u32.NewProc("EnableWindow").Call(controls[snowAssemblyMinus], snowEnableArg(snowSel(snowRoofLShape) > 0 || multi))
	// Restore the legacy positions on every non-multi layout.
	delta := 0
	if multi {
		delta = 32
	}
	for _, f := range []struct{ id, x, y, w int }{
		{snowSkylightA, 24, 541, 235}, {snowRightA, 271, 541, 248},
		{snowStep, 24, 572, 235}, {snowRightHF, 271, 572, 248},
		{snowLanternRise, 24, 650, 235}, {snowRightLanternRise, 271, 650, 248},
		{snowRightGap, 271, 688, 248},
	} {
		// Special templates have their own geometry positioning.
		if !on {
			continue
		}
		tempMove(snowFieldLabel(f.id), f.x, f.y+delta, 111, 22)
		tempMove(f.id, f.x+113, f.y+delta-3, f.w-113, 26)
	}
	if on {
		tempMove(snowWarm, 24, 607+delta, 237, 38)
		tempMove(snowRightWarm, 271, 607+delta, 248, 38)
	}
	if !multi {
		set(snowRightRoofCaption, "ПРАВАЯ КРОВЛЯ")
		set(snowB8ID(0, 0), "Левая кровля")
		set(snowB8ID(1, 0), "Правая кровля")
		return
	}
	n := len(snowAssemblyRawSpans)
	i := snowAssemblyPair
	set(snowLeftRoofCaption, fmt.Sprintf("КРОВЛЯ %d", i+1))
	set(snowRightRoofCaption, fmt.Sprintf("КРОВЛЯ %d", i+2))
	set(snowB8ID(0, 0), fmt.Sprintf("Кровля %d", i+1))
	set(snowB8ID(1, 0), fmt.Sprintf("Кровля %d", i+2))
	set(snowAssemblyRange, fmt.Sprintf("%d–%d из %d", i+1, i+2, n))
	u32.NewProc("SetScrollRange").Call(controls[snowAssemblySlider], 2, 0, uintptr(n-2), 1)
	u32.NewProc("SetScrollPos").Call(controls[snowAssemblySlider], 2, uintptr(i), 1)
}

func snowAssemblyUIAction(id int) bool {
	if !devTestEnabled || activePage != "snow" {
		return false
	}
	if id != snowAssemblyPlus && id != snowAssemblyMinus {
		return false
	}
	if !snowAssemblyMultiUIEnabled || !snowAssemblyUIAllowed() {
		return true
	}
	if id == snowAssemblyPlus {
		snowAssemblyExplicit = true
		if !snowAssemblyUIActive() && snowSel(snowRoofLShape) <= 0 {
			snowAssemblyLoading = true
			snowAssemblyPutColumn(1, snowAssemblyRawSpan{})
			set(snowRightGap, "0")
			snowBox(snowB8Canopy, false)
			snowAssemblyLoading = false
			snowLayout()
			return true
		}
		if snowAssemblyUIActive() {
			snowAssemblyCapturePair()
		} else {
			snowAssemblyRawSpans = []snowAssemblyRawSpan{snowAssemblyCaptureColumn(0, snowAssemblyRawSpan{}), snowAssemblyCaptureColumn(1, snowAssemblyRawSpan{})}
			snowAssemblyRawJoins = []snowAssemblyRawJoin{{Gap: get(snowRightGap), Canopy: snowIsChecked(snowB8Canopy)}}
		}
		snowAssemblyRawSpans = append(snowAssemblyRawSpans, snowAssemblyRawSpan{})
		snowAssemblyRawJoins = append(snowAssemblyRawJoins, snowAssemblyRawJoin{Gap: "0"})
		snowAssemblyShowPair(len(snowAssemblyRawSpans) - 2)
	} else {
		if !snowAssemblyUIActive() {
			snowSetSel(snowRoofLShape, 0)
			snowLayout()
			return true
		}
		snowAssemblyCapturePair()
		n := len(snowAssemblyRawSpans)
		snowAssemblyRawSpans = snowAssemblyRawSpans[:n-1]
		snowAssemblyRawJoins = snowAssemblyRawJoins[:n-2]
		snowAssemblyShowPair(snowAssemblyPair)
		if len(snowAssemblyRawSpans) == 2 {
			snowAssemblyRawSpans, snowAssemblyRawJoins = nil, nil
			snowAssemblyPair = 0
			snowLayout()
		}
	}
	return true
}

// SCROLLBAR control notifications, WM_HSCROLL. n<=65535 for the
// packed thumb position. Ordinary line and page movement advance one pair.
func snowAssemblyScroll(wp, lp uintptr) bool {
	if !snowAssemblyUIActive() || activePage != "snow" || lp != controls[snowAssemblySlider] {
		return false
	}
	i := snowAssemblyPair
	switch wp & 0xffff {
	case 0, 2:
		i--
	case 1, 3:
		i++
	case 4, 5:
		i = int((wp >> 16) & 0xffff)
	case 6:
		i = 0
	case 7:
		i = len(snowAssemblyRawSpans) - 2
	default:
		return true
	}
	if i < 0 {
		i = 0
	}
	if i > len(snowAssemblyRawSpans)-2 {
		i = len(snowAssemblyRawSpans) - 2
	}
	if i != snowAssemblyPair {
		snowAssemblyCapturePair()
		snowAssemblyShowPair(i)
	}
	return true
}

func snowAssemblyUINotify(id, code int) bool {
	if !snowAssemblyExplicit || snowAssemblyLoading {
		return false
	}
	if code == CBN_SELCHANGE {
		if id == snowAssemblyLanternLeft || id == snowAssemblyLanternRight {
			mode, value := snowSlopeMode, snowSlopeValue
			prev := &snowPrevSlopeMode
			if id == snowAssemblyLanternRight {
				mode, value, prev = snowRoofLMode, snowRoofLValue, &snowPrevRightSlopeMode
			}
			if snowSel(id) == 1 && snowSel(mode) != 1 {
				set(value, "")
				snowSetSel(mode, 1)
				*prev = 1
			}
			snowLayout()
			return true
		}
		// Special calculation templates and 'none' cannot replace an interior
		// span. To remove a span use the explicit minus button.
		if snowAssemblyUIActive() && id == snowShape && !snowAssemblyUIAllowed() {
			snowSetSel(snowShape, snowAssemblyRawSpans[snowAssemblyPair].Shape)
			snowLayout()
			return true
		}
		if snowAssemblyUIActive() && id == snowRoofLShape && snowSel(id) <= 0 {
			snowSetSel(id, snowAssemblyRawSpans[snowAssemblyPair+1].Shape+1)
			snowLayout()
			return true
		}
	}
	if code == EN_CHANGE {
		switch id {
		case snowSpan, snowRoofHeight, snowWidth, snowSlopeValue, snowSkylightA, snowStep, snowLanternRise, snowRoofLSpan, snowRoofLLevel, snowUpper, snowRoofLValue, snowRightA, snowRightHF, snowRightLanternRise, snowRightGap:
			invalidateSnow.Call(controls[snowSketch], 0, 1)
		}
	}
	return false
}

// Draft overview only; not a normative figure or a load epure.
// All spans share the same scale horizontally, using their valid L values;
// invalid or blank L is explicitly shown as unspecified and drawn with unit width.
func snowAssemblyPaint(dc uintptr, left, top, w, h int) bool {
	if !snowAssemblyUseModel() {
		return false
	}
	snowAssemblyCapturePair()
	if a, err := snowAssemblyReadGeometry(); err == nil {
		if data, err := snowAssemblyGeometryImage(a, snowAssemblyPair); err == nil {
			return snowPaintPNG(dc, left, top, w, h, data)
		}
	}
	n := len(snowAssemblyRawSpans)
	if n < 3 {
		return false
	}
	type pt struct{ x, y float64 }
	type outline struct {
		pts     []pt
		span    float64
		unknown bool
	}
	a := make([]outline, n)
	total, maxY := 0., 0.
	parse := func(v string) float64 {
		x, e := parseNumber(v)
		if e != nil || !num(x) {
			return 0
		}
		return x
	}
	for i, r := range snowAssemblyRawSpans {
		l := parse(r.Span)
		unknown := l <= 0
		if unknown {
			l = 1
		}
		f := math.Abs(parse(r.Slope))
		if r.Mode == 0 && r.Shape != 3 {
			run := l
			if r.Shape == 2 {
				run = l / 2
			}
			if r.Shape == 4 {
				run = (l - parse(r.A)) / 2
			}
			if f >= 89 || run <= 0 {
				f = 0
			} else {
				f = run * math.Tan(f*math.Pi/180)
			}
		}
		f = math.Min(f, l*2)
		if f == 0 && r.Shape != 0 {
			f = l * .12
		}
		q := outline{span: l, unknown: unknown}
		switch r.Shape {
		case 0:
			q.pts = []pt{{0, 0}, {l, 0}}
		case 1:
			q.pts = []pt{{0, 0}, {l, f}}
		case 2:
			q.pts = []pt{{0, 0}, {l / 2, f}, {l, 0}}
		case 3:
			if f > l/2 {
				f = l / 2
			}
			if f <= 0 {
				f = l * .1
			}
			R := l*l/(8*f) + f/2
			for k := 0; k <= 24; k++ {
				x := l * float64(k) / 24
				y := math.Sqrt(math.Max(0, R*R-(x-l/2)*(x-l/2))) - (R - f)
				q.pts = append(q.pts, pt{x, y})
			}
		case 4:
			aa := parse(r.A)
			if aa <= 0 || aa >= l {
				aa = l * .25
			}
			b := (l - aa) / 2
			hh := parse(r.H1)
			if hh <= 0 {
				hh = l * .07
			}
			ff := math.Max(0, parse(r.F))
			q.pts = []pt{{0, 0}, {b, f}, {b, f + hh}, {l / 2, f + hh + ff}, {b + aa, f + hh}, {b + aa, f}, {l, 0}}
		}
		for _, v := range q.pts {
			maxY = math.Max(maxY, v.y)
		}
		a[i] = q
		total += l
	}
	if total <= 0 || w < 70 || h < 90 {
		return true
	}
	sx := float64(w-36) / total
	sy := sx
	if maxY > 0 {
		sy = math.Min(sy, float64(h-80)/maxY)
	}
	base := top + h - 44
	text := func(x, y int, s string) {
		v, _ := syscall.UTF16FromString(s)
		g32.NewProc("TextOutW").Call(dc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&v[0])), uintptr(len(v)-1))
	}
	g32.NewProc("SetBkMode").Call(dc, 1)
	g32.NewProc("SetTextColor").Call(dc, 0)
	text(left+8, top+8, "Схема пролётов (эскиз, не расчётная эпюра)")
	offset := 0.
	for i, q := range a {
		visible := i == snowAssemblyPair || i == snowAssemblyPair+1
		color := uintptr(0x606060)
		width := uintptr(1)
		if visible {
			color = 0x000000
			width = 3
		}
		pen, _, _ := g32.NewProc("CreatePen").Call(0, width, color)
		old, _, _ := g32.NewProc("SelectObject").Call(dc, pen)
		for j, p := range q.pts {
			x := left + 18 + int((offset+p.x)*sx)
			y := base - int(p.y*sy)
			if j == 0 {
				g32.NewProc("MoveToEx").Call(dc, uintptr(x), uintptr(y), 0)
			} else {
				g32.NewProc("LineTo").Call(dc, uintptr(x), uintptr(y))
			}
		}
		g32.NewProc("SelectObject").Call(dc, old)
		g32.NewProc("DeleteObject").Call(pen)
		title := fmt.Sprint(i + 1)
		if q.unknown {
			title += " (L?)"
		}
		text(left+18+int((offset+q.span/2)*sx)-8, base+12, title)
		offset += q.span
	}
	return true
}
