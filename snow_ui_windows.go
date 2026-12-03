//go:build windows

package main

import (
	"fmt"
	"math"
	"strings"
	"syscall"
	"unsafe"
)

const (
	snowShape              = 14001
	snowRegion             = 701
	snowGround             = 702
	snowRestore            = 703
	snowApply              = 704
	snowTerrain            = 14005
	snowSpan               = 14006
	snowWidth              = 14007
	snowAngle              = 14008
	snowRise               = 14009
	snowCount              = 14010
	snowStep               = 14011
	snowUpper              = 14012
	snowLower              = 14013
	snowCE                 = 14014
	snowCT                 = 14015
	snowRidge              = 14016
	snowSensitive          = 14017
	snowAdditionalQuestion = 14302
	snowCalcButton         = 14018
	snowCasesList          = 14019
	snowDiagram            = 14020
	snowDetail             = 14021
	snowSave               = 14022
	snowRemove             = 14023
	snowExportWord         = 14024
	snowExportWordFull     = 14025
	snowGamma              = 14026
	snowLowerShape         = 14027
	snowStatus             = 705
	snowRoofHeight         = 14028
	snowJanuary            = 14029
	snowWinterWind         = 14030
	snowExposed            = 14031
	snowWarm               = 14032
	snowGammaReset         = 14033
	snowSketch             = 14034
	snowSkylightA          = 14035
	snowModeAngle          = 14036
	snowModeRise           = 14037
	snowRoofUShape         = 14100
	snowRoofUSpan          = 14101
	snowRoofUMode          = 14102
	snowRoofUValue         = 14103
	snowRoofULevel         = 14104
	snowRoofLShape         = 14105
	snowRoofLSpan          = 14106
	snowRoofLMode          = 14107
	snowRoofLValue         = 14108
	snowRoofLLevel         = 14109
	snowDomeObstacles      = 14110
	snowSlopeMode          = 14250
	snowSlopeValue         = 14251
	snowRightA             = 14252
	snowRightHF            = 14253
	snowRightWarm          = 14254
	snowUnits              = 14255
	snowSlopeMainLabel     = 14256
	snowRoofLModeLabel     = 14257
	snowLeftRoofCaption    = 14258
	snowRightRoofCaption   = 14259
	snowGroundLabel        = 14260
	snowMountainButton     = 14261
	snowMountainState      = 14262
	snowTabInputs          = 14263
	snowTabResults         = 14264
	snowZonePlan           = 14265
	snowNormDiagram        = 14266
	snowCasesCaption       = 14267
	snowSphereAlpha1       = 14268
	snowSphereBetaStep     = 14269
	snowSphereBoundsTitle  = 14270
	snowSphereConeTitle    = 14271
	snowSphereDomeTitle    = 14272
	snowSphereStrict       = 14273
	snowSphereWarning      = 14274
	snowZonePlanCaption    = 14290
	snowLanternRise        = 14291
	snowRightLanternRise   = 14292
	snowRightGap           = 14293
	snowLeftCanopy         = 14294
	snowRightCanopy        = 14295
	snowRightRidge         = 14296
	snowRoofDivider        = 14297
	snowLanternMode        = 14298
	snowRightLanternMode   = 14299
	snowLongitudinal       = 14300
	snowRightLongitudinal  = 14301
)

// СТАТУС СХЕМЫ "ПЕРЕПАД ВЫСОТ" (shape="step"): ЗАГЛУШКА / ЭКСПЕРИМЕНТ.
// Начиная с 0.47 пункт скрыт из выбора пользователем до отдельной
// нормативной проработки нескольких вариантов Б.8. Код сохраняется,
// в том числе для внутренней проверки двух соседних пролётов.
// Не путать с самостоятельной схемой "Покрытие с парапетом" (shape="parapet", Б.13):
// её скрывать нельзя. При аудите НЕ считать код "step" готовым функционалом.
var snowKinds = []string{"Плоская", "Односкатная", "Двускатная", "Сводчатая", "С фонарём", "Резервуар: коническая", "Резервуар: сферическая", "Многопролётная двускатная (одинаковые)", "Многопролётная сводчатая (одинаковые)", "Шедовое покрытие", "Плоское покрытие с парапетом", "Два перепада высот (Б.9)", "Висячее цилиндрическое (Б.10)", "Надстройки и шахты (Б.14)", "Сползание снега (10.13)"}
var snowKindKeys = []string{"flat", "mono", "gable", "vault", "skylight", "cone", "dome", "multi_gable", "multi_vault", "shed", "parapet", "double_step", "hanging", "superstructure", "snow_slide"}
var snowDraft = snowBlankDraft()
var snowCurrentBlockID int
var snowReturnFromMountain bool
var snowBeforeMountainSite Site
var snowDrawCase = 0
var snowShownView = 0
var snowCurrentTab = 0 // 0 = input, 1 = results
var snowInputHandles []uintptr
var snowResultHandles []uintptr
var snowBackButton uintptr
var snowHomeResume bool
var snowHomeGround string
var snowHomeRegion int

func snowRememberHome() {
	snowHomeResume = true
	snowHomeGround = get(snowGround)
	snowHomeRegion = snowSel(snowRegion)
}

func snowRestoreHome() bool {
	if !snowHomeResume {
		return false
	}
	snowHomeResume = false
	changingUnits = true
	snowSetSel(snowRegion, snowHomeRegion)
	set(snowGround, snowHomeGround)
	changingUnits = false
	snowSetTab(snowCurrentTab)
	snowBringSelectorsForward()
	return true
}

var snowSphereBelowGroundWarned bool
var snowSphereInvalidAngleWarned bool
var snowPrevSlopeMode = 0
var snowPrevRightSlopeMode = 0

// The control displays either kPa or kgf/m², but internally Sg is ALWAYS kPa.
// Preserve full precision across unit toggles when the field was not edited.
var snowGroundFieldLast string
var snowGroundFieldKpa float64
var snowGroundFieldUnit string

func snowGroundUnitText(kpa float64, unit string) string {
	if unit == "kgf" {
		return decimalInput(kpa*kgfPerKN, 1)
	}
	return decimalInput(kpa, 3)
}
func snowSetGroundKpa(kpa float64, unit string) {
	snowGroundFieldKpa = kpa
	snowGroundFieldUnit = unit
	snowGroundFieldLast = snowGroundUnitText(kpa, unit)
	set(snowGround, snowGroundFieldLast)
}
func snowReadGroundKpa() (float64, error) {
	raw := strings.TrimSpace(get(snowGround))
	if raw == snowGroundFieldLast {
		return snowGroundFieldKpa, nil
	}
	n, err := parseNumber(raw)
	if raw == "" {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if snowGroundFieldUnit == "kgf" {
		return kgfM2ToKpa(n), nil
	}
	return n, nil
}
func snowGroundUpdateUnitLabel(unit string) {
	if unit == "kgf" {
		set(snowGroundLabel, "Sg, кгс/м²")
	} else {
		set(snowGroundLabel, "Sg, кПа")
	}
}

var invalidateSnow = u32.NewProc("InvalidateRect")

func snowDeferredShape(shape string) bool {
	switch shape {
	case "double_step", "hanging", "superstructure", "snow_slide":
		return true
	}
	return false
}

func snowIndex(shape string) int {
	if shape == "wall" || shape == "step" || shape == "sphere_cone" {
		// Hidden standalone B.8 prototype: do not expose it through the selector.
		return 0
	}
	for i, k := range snowKindKeys {
		if k == shape {
			if i >= 11 {
				return 0
			}
			return i
		}
	}
	return 2
}
func snowSel(id int) int {
	v := send(id, 0x147, 0, 0)
	if int32(v) == -1 {
		return -1
	}
	return int(v)
}
func snowSetSel(id, n int) { send(id, 0x14e, uintptr(n), 0) }
func snowBox(id int, checked bool) {
	n := uintptr(0)
	if checked {
		n = 1
	}
	send(id, 0x00F1, n, 0)
}
func snowIsChecked(id int) bool { return send(id, 0x00F0, 0, 0) != 0 }
func snowNumber(id int) (float64, error) {
	s := strings.TrimSpace(get(id))
	if s == "" {
		return 0, nil
	}
	return parseNumber(s)
}

// A field is a label plus the appropriate edit or selection control.
// Hidden controls retain their values for switching between roof templates.
var snowFieldIDs = []int{snowSpan, snowWidth, snowAngle, snowRise, snowCount, snowStep, snowUpper, snowLower, snowLowerShape, snowRoofHeight, snowSkylightA}

func snowFieldLabel(id int) int { return id + 1000 }
func snowFieldName(id int) string {
	switch id {
	case snowSpan:
		return "L, м (пролёт)"
	case snowWidth:
		return "B, м (длина)"
	case snowAngle:
		return "α, ° (уклон)"
	case snowRise:
		return "f, м (подъём)"
	case snowCount:
		return "n, шт. (пролётов)"
	case snowStep:
		return "h, м (перепад)"
	case snowUpper:
		return "L1, м (верх)"
	case snowLower:
		return "L2, м (низ)"
	case snowLowerShape:
		return "Нижняя кровля"
	case snowRoofHeight:
		return "H конька, м"
	case snowSkylightA:
		return "a, м (фонарь)"
	}
	return "Размер"
}

var snowStepControls = []int{snowRoofUShape, snowRoofUSpan, snowRoofUMode, snowRoofUValue, snowRoofULevel, snowRoofLShape, snowRoofLSpan, snowRoofLMode, snowRoofLValue, snowRoofLLevel}

// Both roof columns use identical controls. The right column can be disabled;
// all values remain available for editing when re-enabled.
func snowRoofPartSelection(part SnowRoofPart, shapeCtrl, spanCtrl, modeCtrl, valueCtrl, heightCtrl int) {
	keys := []string{"flat", "mono", "gable", "vault", "skylight"}
	i := 0
	for n, k := range keys {
		if part.Shape == k {
			i = n
			break
		}
	}
	if shapeCtrl == snowRoofLShape {
		i++
	}
	snowSetSel(shapeCtrl, i)
	set(spanCtrl, decimalInput(part.Span, 3))
	snowSetSel(modeCtrl, 0)
	v := part.Angle
	if part.Shape == "vault" || part.SlopeMode == "height" {
		snowSetSel(modeCtrl, 1)
		v = part.Rise
	}
	set(valueCtrl, decimalInput(v, 3))
	h := part.RoofHeight
	if h <= 0 {
		h = part.EdgeLevel + part.Rise
	}
	set(heightCtrl, decimalInput(h, 3))
}
func snowReadRoofPart(shapeCtrl, spanCtrl, modeCtrl, valueCtrl, heightCtrl int) (SnowRoofPart, error) {
	p := SnowRoofPart{}
	shapes := []string{"flat", "mono", "gable", "vault", "skylight"}
	i := snowSel(shapeCtrl)
	if shapeCtrl == snowRoofLShape {
		i--
	}
	if i < 0 || i >= len(shapes) {
		return p, fmt.Errorf("выберите тип покрытия")
	}
	p.Shape = shapes[i]
	var err error
	if p.Span, err = snowNumber(spanCtrl); err != nil {
		return p, fmt.Errorf("L: %w", err)
	}
	if p.RoofHeight, err = snowNumber(heightCtrl); err != nil {
		return p, fmt.Errorf("H конька: %w", err)
	}
	if p.Span <= 0 {
		return p, fmt.Errorf("L должна быть больше нуля")
	}
	if p.RoofHeight <= 0 {
		return p, fmt.Errorf("H конька должна быть больше нуля")
	}
	v := 0.0
	if p.Shape != "flat" {
		v, err = snowNumber(valueCtrl)
	}
	if err != nil {
		return p, fmt.Errorf("уклон/подъём: %w", err)
	}
	if p.Shape == "vault" || snowSel(modeCtrl) == 1 {
		p.SlopeMode = "height"
		p.Rise = v
	} else {
		p.SlopeMode = "angle"
		p.Angle = v
	}
	if p.Shape == "flat" {
		p.Angle = 0
		p.Rise = 0
	} else if p.SlopeMode == "angle" {
		if math.Abs(v) >= 90 || (p.Shape != "mono" && v < 0) {
			return p, fmt.Errorf("угол α должен быть в пределах 0–90°")
		}
		run := p.Span
		if p.Shape == "gable" || p.Shape == "skylight" {
			run = p.Span / 2
		}
		p.Rise = run * math.Tan(v*math.Pi/180)
	}
	if p.Shape == "vault" && (p.Rise <= 0 || p.Rise > p.Span/2) {
		return p, fmt.Errorf("стрела свода f должна удовлетворять 0 < f ≤ L/2")
	}
	if p.Shape == "skylight" {
		p.SkylightWidth, _ = snowNumber(snowRightA)
		p.LanternHeight, _ = snowNumber(snowRightHF)
		if strings.TrimSpace(get(snowRightLanternRise)) != "" {
			p.LanternRise, err = snowLanternRiseValue(snowRightA, snowRightLanternRise, snowRightLanternMode)
			if err != nil || p.LanternRise < 0 {
				return p, fmt.Errorf("подъём покрытия фонаря f должен быть неотрицательным")
			}
		}
		run := p.Span / 2
		if p.SkylightWidth <= 0 || p.SkylightWidth >= p.Span || p.LanternHeight <= 0 {
			return p, fmt.Errorf("фонарь: требуются 0 < a < L и hf > 0")
		}
		if p.SlopeMode == "angle" {
			p.Rise = run * math.Tan(p.Angle*math.Pi/180)
		}
	}
	p.Angle = p.resolvedAngle()
	p.EdgeLevel = p.RoofHeight - math.Abs(p.Rise)
	if p.EdgeLevel < 0 {
		return p, fmt.Errorf("H конька должна быть не меньше подъёма кровли")
	}
	p.WarmRoof = snowIsChecked(snowRightWarm)
	p.RidgeEquipment = p.Shape == "gable" && snowIsChecked(snowRightRidge)
	return p, nil
}
func snowFieldList(shape string) []int {
	switch shape {
	case "flat":
		return []int{snowRoofHeight, snowSpan, snowWidth}
	case "mono", "gable":
		return []int{snowRoofHeight, snowSpan, snowWidth, snowAngle, snowRise}
	case "vault":
		return []int{snowRoofHeight, snowSpan, snowWidth, snowRise}
	case "multi_gable":
		return []int{snowRoofHeight, snowSpan, snowWidth, snowAngle, snowRise, snowCount}
	case "multi_vault":
		return []int{snowRoofHeight, snowSpan, snowWidth, snowRise, snowCount}
	case "wall":
		return []int{snowRoofHeight, snowWidth, snowStep, snowLower, snowLowerShape, snowAngle, snowRise}
	case "step":
		return []int{snowWidth}
	case "parapet":
		return []int{snowRoofHeight, snowSpan, snowWidth, snowStep}
	case "skylight":
		return []int{snowRoofHeight, snowSpan, snowWidth, snowSkylightA, snowStep, snowAngle, snowRise}
	case "cone":
		return []int{snowRoofHeight, snowSpan, snowWidth, snowAngle, snowRise}
	case "dome":
		return []int{snowRoofHeight, snowSpan, snowWidth, snowRise}
	case "sphere_cone":
		return []int{snowRoofHeight, snowSpan, snowSkylightA, snowStep, snowSphereAlpha1, snowSphereBetaStep}
	}
	return []int{snowRoofHeight, snowSpan, snowWidth}
}
func snowShow(id int, show bool) {
	if controls[id] == 0 {
		return
	}
	cmd := uintptr(0)
	if show && activePage == "snow" {
		cmd = 5
	}
	pShow.Call(controls[id], cmd)
}

func snowSlopeEligible(shape string) bool {
	switch shape {
	case "mono", "gable", "multi_gable", "skylight", "cone", "sphere_cone", "wall", "step":
		return true
	}
	return false
}
func snowUseHeightInput() bool {
	return snowIsChecked(snowModeRise)
}
func snowEnableArg(v bool) uintptr {
	if v {
		return 1
	}
	return 0
}

// Unified geometry layout. No radio buttons and no shared geometry controls
// stacked on top of independent roof inputs.
func snowLayout() {
	defer devTestRefreshLabel(devSnowTest)
	i := snowSel(snowShape)
	shape := snowDraft.Shape
	if i >= 0 && i < len(snowKindKeys) {
		shape = snowKindKeys[i]
	}
	reservoir := shape == "cone" || shape == "dome" || shape == "sphere_cone"
	stepMode := shape == "step"
	if stepMode && snowSel(snowRoofLShape) == 0 {
		snowSetSel(snowRoofLShape, 1)
	}
	pairAllowed := shape == "flat" || shape == "mono" || shape == "gable" || shape == "vault" || shape == "skylight"
	if !pairAllowed {
		snowSetSel(snowRoofLShape, 0)
	}
	enable := u32.NewProc("EnableWindow")
	enable.Call(controls[snowRoofLShape], snowEnableArg(pairAllowed))
	rightOn := (pairAllowed || stepMode) && snowSel(snowRoofLShape) > 0
	// Removing the right roof must not carry its ridge checkbox into a newly added roof.
	if !rightOn {
		snowBox(snowRightRidge, false)
	}
	for _, id := range []int{snowRoofLSpan, snowRoofLLevel, snowRoofLMode, snowRoofLValue, snowRightWarm, snowUpper} {
		enable.Call(controls[id], snowEnableArg(rightOn))
	}
	rightShape := "none"
	if rightOn {
		choices := []string{"none", "flat", "mono", "gable", "vault", "skylight"}
		j := snowSel(snowRoofLShape)
		if j < len(choices) {
			rightShape = choices[j]
		}
	}
	// Only relevant parameters are visible: each roof gets its own lantern.
	snowShow(snowSkylightA, shape == "skylight" || shape == "sphere_cone")
	snowShow(snowFieldLabel(snowSkylightA), shape == "skylight" || shape == "sphere_cone")
	snowShow(snowStep, shape == "skylight" || shape == "parapet" || shape == "sphere_cone" || shape == "hanging")
	snowShow(snowFieldLabel(snowStep), shape == "skylight" || shape == "parapet" || shape == "sphere_cone" || shape == "hanging")
	snowShow(snowRightA, rightShape == "skylight")
	snowShow(snowFieldLabel(snowRightA), rightShape == "skylight")
	snowShow(snowRightHF, rightShape == "skylight")
	snowShow(snowFieldLabel(snowRightHF), rightShape == "skylight")
	snowShow(snowLanternRise, shape == "skylight")
	snowShow(snowFieldLabel(snowLanternRise), shape == "skylight")
	snowShow(snowRightLanternRise, rightShape == "skylight")
	snowShow(snowFieldLabel(snowRightLanternRise), rightShape == "skylight")
	snowShow(snowRightGap, rightOn)
	snowShow(snowFieldLabel(snowRightGap), rightOn)
	snowShow(snowDomeObstacles, shape == "dome")
	if controls[snowZonePlan] != 0 {
		invalidateSnow.Call(controls[snowZonePlan], 0, 1)
	}
	snowShow(snowRidge, shape == "gable")
	snowShow(snowRightRidge, rightShape == "gable")
	snowShow(snowRoofDivider, rightOn)
	snowShow(snowLanternMode, shape == "skylight")
	snowShow(snowRightLanternMode, rightShape == "skylight")
	snowShow(snowCount, shape == "multi_gable" || shape == "multi_vault" || shape == "shed")
	snowShow(snowFieldLabel(snowCount), shape == "multi_gable" || shape == "multi_vault" || shape == "shed")
	isVault := shape == "vault" || shape == "dome" || shape == "multi_vault"
	isFlat := shape == "flat" || shape == "shed" || shape == "parapet"
	if isVault {
		snowSetSel(snowSlopeMode, 1)
	}
	enable.Call(controls[snowSlopeMode], snowEnableArg(!isFlat && !isVault))
	enable.Call(controls[snowSlopeValue], snowEnableArg(!isFlat))
	for _, id := range []int{snowSlopeMainLabel, snowSlopeMode, snowSlopeValue} {
		snowShow(id, shape != "parapet" && shape != "shed" && shape != "hanging")
	}

	if rightShape == "vault" {
		snowSetSel(snowRoofLMode, 1)
	}
	enable.Call(controls[snowRoofLMode], snowEnableArg(rightOn && rightShape != "flat" && rightShape != "vault"))
	enable.Call(controls[snowRoofLValue], snowEnableArg(rightOn && rightShape != "flat"))

	if reservoir {
		set(snowFieldLabel(snowSpan), "D, м (диаметр)")
	} else if shape == "shed" {
		set(snowFieldLabel(snowSpan), "L, м (шаг шеда)")
	} else {
		if rightOn {
			set(snowFieldLabel(snowSpan), "L₁, м (пролёт)")
		} else {
			set(snowFieldLabel(snowSpan), "L, м (пролёт)")
		}
	}
	if shape == "dome" {
		snowSetSel(snowSlopeMode, 1)
	}
	if shape == "sphere_cone" {
		set(snowFieldLabel(snowSkylightA), "r конуса, м")
		set(snowFieldLabel(snowStep), "f от стенки, м")
	} else if shape == "skylight" {
		set(snowFieldLabel(snowSkylightA), "a фонаря, м")
		set(snowFieldLabel(snowStep), "h1, м")
	} else if shape == "parapet" {
		set(snowFieldLabel(snowStep), "h парапета, м")
	}
	// Б.15а: independent visual groups; no length B for a circular building.
	sp := shape == "sphere_cone"
	for _, id := range []int{snowSphereAlpha1, snowSphereBetaStep, snowSphereBoundsTitle, snowSphereConeTitle, snowSphereDomeTitle, snowSphereStrict, snowSphereWarning, snowFieldLabel(snowSphereAlpha1), snowFieldLabel(snowSphereBetaStep)} {
		snowShow(id, sp)
	}
	if sp {
		snowShow(snowWidth, false)
		snowShow(snowFieldLabel(snowWidth), false)
		snowShow(snowRoofLShape, false)
		snowShow(snowRightRoofCaption, false)
		snowShow(snowWarm, false)
		snowShow(snowRightWarm, false)
		// Hide the entire unused adjacent-roof column, including its labels.
		for _, id := range []int{snowRoofLLevel, snowRoofLSpan, snowUpper, snowRoofLMode, snowRoofLValue, snowRoofLModeLabel, snowFieldLabel(snowRoofLLevel), snowFieldLabel(snowRoofLSpan), snowFieldLabel(snowUpper), snowRightA, snowRightHF, snowFieldLabel(snowRightA), snowFieldLabel(snowRightHF)} {
			snowShow(id, false)
		}
		snowShow(snowSlopeMainLabel, true)
		set(snowLeftRoofCaption, "КРУГОВОЕ ПОКРЫТИЕ")
		set(snowSlopeMainLabel, "Уклон / подъём конуса")
		for _, item := range []struct{ id, y int }{{snowRoofHeight, 426}, {snowSpan, 458}, {snowSkylightA, 527}, {snowStep, 628}} {
			tempMove(snowFieldLabel(item.id), 24, item.y, 145, 22)
			tempMove(item.id, 173, item.y-3, 86, 26)
		}
		tempMove(snowSlopeMainLabel, 24, 561, 175, 22)
		tempMove(snowSlopeMode, 201, 556, 112, 180)
		tempMove(snowSlopeValue, 322, 556, 100, 26)
		tempMove(snowFieldLabel(snowSphereAlpha1), 24, 661, 210, 22)
		tempMove(snowSphereAlpha1, 240, 658, 94, 26)
		tempMove(snowFieldLabel(snowSphereBetaStep), 24, 697, 210, 22)
		tempMove(snowSphereBetaStep, 240, 694, 94, 26)
	} else {
		set(snowLeftRoofCaption, "ЛЕВАЯ КРОВЛЯ")
		set(snowSlopeMainLabel, "Уклон / подъём")
		for _, item := range []struct{ id, y int }{{snowRoofHeight, 412}, {snowSpan, 443}, {snowWidth, 474}, {snowSkylightA, 541}, {snowStep, 572}} {
			tempMove(snowFieldLabel(item.id), 24, item.y, 111, 22)
			tempMove(item.id, 137, item.y-3, 122, 26)
		}
		tempMove(snowSlopeMainLabel, 24, 504, 112, 22)
		tempMove(snowSlopeMode, 136, 499, 72, 180)
		tempMove(snowSlopeValue, 211, 499, 48, 26)
		// Restore visibility of the normal first/second roof headers and inputs.
		snowShow(snowWidth, true)
		snowShow(snowFieldLabel(snowWidth), true)
		snowShow(snowRoofLShape, true)
		snowShow(snowRightRoofCaption, true)
		snowShow(snowWarm, !isFlat)
		snowShow(snowRightWarm, rightShape != "flat")
		for _, id := range []int{snowRoofLLevel, snowRoofLSpan, snowUpper, snowRoofLMode, snowRoofLValue, snowRoofLModeLabel, snowFieldLabel(snowRoofLLevel), snowFieldLabel(snowRoofLSpan), snowFieldLabel(snowUpper)} {
			snowShow(id, true)
		}
	}
	// The parapet has only one flat roof; its height above ground is not used.
	parapet := shape == "parapet"
	snowShow(snowRoofHeight, !parapet)
	snowShow(snowFieldLabel(snowRoofHeight), !parapet)
	snowShow(snowZonePlanCaption, false)
	snowShow(snowZonePlan, false)
	snowShow(snowExposed, !parapet)
	if parapet {
		set(snowLeftRoofCaption, "Покрытие")
		set(snowFieldLabel(snowSpan), "L, м")
		set(snowFieldLabel(snowWidth), "B, м")
		set(snowFieldLabel(snowStep), "h, м")
		for _, id := range []int{snowRightRoofCaption, snowRoofLShape, snowRoofLLevel, snowRoofLSpan, snowUpper, snowRoofLMode, snowRoofLValue, snowRoofLModeLabel, snowFieldLabel(snowRoofLLevel), snowFieldLabel(snowRoofLSpan), snowFieldLabel(snowUpper), snowRightA, snowRightHF, snowFieldLabel(snowRightA), snowFieldLabel(snowRightHF), snowRightWarm, snowWarm} {
			snowShow(id, false)
		}
		for _, item := range []struct{ id, y int }{{snowSpan, 412}, {snowWidth, 443}, {snowStep, 474}} {
			tempMove(snowFieldLabel(item.id), 24, item.y, 111, 22)
			tempMove(item.id, 137, item.y-3, 122, 26)
		}
	} else {
		set(snowFieldLabel(snowWidth), "B, м (длина)")
	}
	if shape == "hanging" {
		set(snowLeftRoofCaption, "ВИСЯЧЕЕ ПОКРЫТИЕ")
		set(snowFieldLabel(snowSpan), "l, м (пролёт)")
		set(snowFieldLabel(snowStep), "b, м (до 20°)")
		for _, id := range []int{snowRoofHeight, snowFieldLabel(snowRoofHeight), snowRightRoofCaption, snowRoofLShape, snowRoofLLevel, snowRoofLSpan, snowUpper, snowRoofLMode, snowRoofLValue, snowRoofLModeLabel, snowFieldLabel(snowRoofLLevel), snowFieldLabel(snowRoofLSpan), snowFieldLabel(snowUpper), snowRightWarm, snowWarm, snowExposed, snowZonePlan, snowZonePlanCaption} {
			snowShow(id, false)
		}
		for _, item := range []struct{ id, y int }{{snowSpan, 412}, {snowWidth, 443}, {snowStep, 474}} {
			tempMove(snowFieldLabel(item.id), 24, item.y, 111, 22)
			tempMove(item.id, 137, item.y-3, 122, 26)
		}
	}
	// Inactive fields are neither editable nor shown.
	if !rightOn {
		for _, id := range []int{snowRoofLLevel, snowRoofLSpan, snowUpper, snowRoofLMode, snowRoofLValue, snowRoofLModeLabel, snowFieldLabel(snowRoofLLevel), snowFieldLabel(snowRoofLSpan), snowFieldLabel(snowUpper), snowRightWarm} {
			snowShow(id, false)
		}
	} else {
		set(snowFieldLabel(snowRoofLSpan), "L₂, м (пролёт)")
		if rightShape == "flat" {
			for _, id := range []int{snowRoofLMode, snowRoofLValue, snowRoofLModeLabel} {
				snowShow(id, false)
			}
		}
	}
	if shape == "flat" {
		for _, id := range []int{snowSlopeMode, snowSlopeValue, snowSlopeMainLabel} {
			snowShow(id, false)
		}
	}
	if reservoir {
		snowShow(snowWidth, false)
		snowShow(snowFieldLabel(snowWidth), false)
	}
	snowB8Show(rightOn && shape != "double_step")
	snowShow(snowLeftCanopy, rightOn && shape != "double_step")
	snowShow(snowRightCanopy, rightOn && shape != "double_step")
	snowB9Show(shape == "double_step")
	snowSpecialShow(shape)
	snowAssemblyUILayout()
	if !rightOn {
		set(snowLeftRoofCaption, snowShapeTitle(shape))
		snowShow(snowRightRoofCaption, pairAllowed)
		if pairAllowed {
			set(snowRightRoofCaption, "Смежное покрытие")
		}
		if !pairAllowed {
			snowShow(snowRoofLShape, false)
		}
		set(snowFieldLabel(snowRoofHeight), "H, м (конёк)")
		set(snowFieldLabel(snowWidth), "B, м (длина)")
	} else {
		set(snowLeftRoofCaption, "Левое покрытие")
		set(snowRightRoofCaption, "Правое покрытие")
		set(snowFieldLabel(snowRoofHeight), "H₁, м (конёк)")
		set(snowFieldLabel(snowRoofLLevel), "H₂, м (конёк)")
		set(snowFieldLabel(snowWidth), "B₁, м (длина)")
		set(snowFieldLabel(snowUpper), "B₂, м (длина)")
	}
	if shape == "skylight" {
		i := 0
		if rightOn {
			i = 1
		}
		set(snowFieldLabel(snowSkylightA), snowInputPairLabel("lф", i))
		set(snowFieldLabel(snowStep), snowInputPairLabel("hф", i))
		set(snowFieldLabel(snowLanternRise), snowInputPairLabel("Уклон фонаря", i))
	}
	if rightShape == "skylight" {
		set(snowFieldLabel(snowRightA), snowInputPairLabel("lф", 2))
		set(snowFieldLabel(snowRightHF), snowInputPairLabel("hф", 2))
		set(snowFieldLabel(snowRightLanternRise), snowInputPairLabel("Уклон фонаря", 2))
	}
	if rightOn {
		set(snowSlopeMainLabel, "Уклон α₁ / f₁")
		set(snowRoofLModeLabel, "Уклон α₂ / f₂")
	}
	if parapet {
		snowShow(snowSpan, true)
		snowShow(snowFieldLabel(snowSpan), true)
		set(snowFieldLabel(snowWidth), "B, м")
	}
	// Shape-dependent height terminology; preserve mode selection.
	snowCADModeCaption(snowSlopeMode, shape == "multi_gable")
	snowCADModeCaption(snowRoofLMode, false)
	if shape == "multi_gable" {
		set(snowSlopeMainLabel, "Уклон / высота")
	}
	if rightShape == "skylight" {
		set(snowRoofLModeLabel, "Уклон / подъём")
	}
	if isVault {
		snowShow(snowSlopeMode, false)
		set(snowSlopeMainLabel, "Стрела f, м")
		tempMove(snowSlopeValue, 137, 499, 122, 26)
	} else if shape != "sphere_cone" {
		snowShow(snowSlopeMode, !isFlat && shape != "hanging")
		set(snowSlopeMainLabel, map[bool]string{true: "Уклон / высота", false: "Уклон / подъём"}[shape == "multi_gable"])
	}
	if rightOn && rightShape == "vault" {
		snowShow(snowRoofLMode, false)
		set(snowRoofLModeLabel, "Стрела f, м")
		tempMove(snowRoofLValue, 384, 499, 135, 26)
	} else if rightOn {
		tempMove(snowRoofLValue, 462, 499, 57, 26)
	}
	if reservoir {
		set(snowFieldLabel(snowRoofHeight), "H, м (вершина)")
	}
	// Keep the heat-emission control last in each visible roof column.
	tempMove(snowWarm, 24, 752, 235, 38)
	tempMove(snowRightWarm, 271, 752, 248, 38)
	for _, f := range []struct {
		shape                     string
		x, w, a, wall, rise, mode int
	}{
		{shape, 24, 235, snowSkylightA, snowStep, snowLanternRise, snowLanternMode},
		{rightShape, 271, 248, snowRightA, snowRightHF, snowRightLanternRise, snowRightLanternMode},
	} {
		if f.shape != "skylight" {
			continue
		}
		// Full-width label above each value: retain the normal interface font.
		for _, field := range []struct{ id, y int }{{f.a, 529}, {f.wall, 578}} {
			tempMove(snowFieldLabel(field.id), f.x, field.y, f.w, 22)
			tempMove(field.id, f.x, field.y+22, f.w, 26)
		}
		tempMove(snowFieldLabel(f.rise), f.x, 627, f.w, 22)
		tempMove(f.mode, f.x, 649, 110, 160)
		tempMove(f.rise, f.x+113, 649, f.w-113, 26)
		suffix := ""
		if rightOn {
			suffix = "₁"
			if f.mode == snowRightLanternMode {
				suffix = "₂"
			}
		}
		snowLanternModeCaption0673(f.mode, suffix)
	}
	for _, v := range []struct {
		id int
		on bool
	}{{snowLongitudinal, snowUsesLongitudinalSteps(shape) || stepMode}, {snowRightLongitudinal, rightOn && snowUsesLongitudinalSteps(rightShape)}} {
		snowShow(v.id, v.on)
		snowShow(snowFieldLabel(v.id), v.on)
	}
	snowRefreshLongitudinalFields()
	if controls[snowSketch] != 0 {
		invalidateSnow.Call(controls[snowSketch], 0, 1)
	}
}

// Each tab shows its own native controls. The common application header and
// navigation remain visible, without embedding a browser or modal window.
func snowSetTab(n int) {
	snowCurrentTab = n
	if n == 0 {
		set(snowTabResults, "В результаты расчёта")
	} else {
		set(snowTabResults, "В исходные данные")
	}
	if activePage != "snow" {
		return
	}
	for _, h := range snowInputHandles {
		if h != 0 {
			pShow.Call(h, snowVisibleTab(n == 0))
		}
	}
	for _, h := range snowResultHandles {
		if h != 0 {
			pShow.Call(h, snowVisibleTab(n == 1))
		}
	}
	// Back is hierarchical: results -> inputs -> home.
	if snowBackButton != 0 {
		caption := "← На главную"
		if n == 1 {
			caption = "← К исходным данным"
		}
		pSetText.Call(snowBackButton, uintptr(unsafe.Pointer(ptr(caption))))
	}
	if n == 0 {
		snowLayout()
	}
	snowResize()
}

// The normative figure and the chart are independent child windows.
// Neither the list nor its caption can overlap the figure or be covered by
// a repaint of the chart when the selected variant changes.
func snowResize() {
	if hwnd == 0 || activePage != "snow" {
		return
	}
	var r tempRect
	tempGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	w, h := int(r.Right), int(r.Bottom)
	if w < 820 || h < 660 {
		return
	}
	right := w - 24
	leftW := (w - 72) * 35 / 100
	if leftW < 280 {
		leftW = 280
	}
	if leftW > 405 {
		leftW = 405
	}
	chartX := 24 + leftW + 16
	chartW := right - chartX
	// Button panel anchored to the lower right corner of the client rectangle.
	// The optional-load selector shares the bottom row with Calculate,
	// never the top navigation row. Reserve the actual 40 px help-button width.
	if snowCurrentTab == 0 {
		tempMove(snowSensitive, 547, h-69, right-547-48, 40)
		tempMove(snowAdditionalQuestion, right-40, h-69, 40, 40)
	}
	btnTop := h - 117
	btnW := (chartW - 12) / 2
	tempMove(snowSave, chartX, btnTop, btnW, 38)
	tempMove(snowRemove, chartX+btnW+12, btnTop, chartW-btnW-12, 38)
	tempMove(snowExportWord, chartX, btnTop+46, btnW, 36)
	tempMove(snowExportWordFull, chartX+btnW+12, btnTop+46, chartW-btnW-12, 36)
	// The calculation button is fixed at the bottom on the inputs tab.
	if devTestEnabled {
		devTestMove(devSnowTest, 24, h-69, 150, 52)
		tempMove(snowCalcButton, 184, h-69, 335, 40)
	} else {
		tempMove(snowCalcButton, 24, h-69, 495, 40)
	}
	// The geometry panels on the inputs tab consume free horizontal space.
	tempMove(snowSketch, 547, 164, w-571, tempMax(260, h-250))
	tempMove(snowZonePlan, 547, 480, w-571, tempMax(80, h-560))
	// Results: normative geometry fills the LEFT, chart + selection stay RIGHT.
	listTop := btnTop - 128
	chartTop := 180
	chartH := listTop - chartTop - 28
	if chartH < 290 {
		chartH = 290
	}
	tempMove(snowNormDiagram, 24, 177, leftW, btnTop-188)
	tempMove(snowDiagram, chartX, chartTop, chartW, chartH)
	tempMove(snowCasesCaption, chartX, listTop-22, chartW, 20)
	listW := chartW * 56 / 100
	tempMove(snowCasesList, chartX, listTop, listW-8, 101)
	tempMove(snowDetail, chartX+listW, listTop, chartW-listW, 101)
	// Units and tabs follow the expanding window.
	tempMove(snowUnits, w-151, 125, 126, 220)
	// No separate input tab button.
	tempMove(snowTabResults, w-293, 91, 269, 33)
	if controls[snowNormDiagram] != 0 {
		invalidateSnow.Call(controls[snowNormDiagram], 0, 1)
	}
	if controls[snowDiagram] != 0 {
		invalidateSnow.Call(controls[snowDiagram], 0, 1)
	}
}
func snowVisibleTab(b bool) uintptr {
	if b {
		return 5
	}
	return 0
}

func buildSnowUI() {
	buildingPage = "snow"
	navigation("Снеговая нагрузка", "СП 20.13330.2016, раздел 10 и приложение Б · нагрузка на горизонтальную проекцию")
	snowBackButton = controls[399]
	startInput := len(pageControls["snow"])
	label("КЛИМАТИЧЕСКИЕ ДАННЫЕ И КОЭФФИЦИЕНТЫ", 24, 96, 495, 22)
	label("Снеговой район", 24, 120, 160, 19)
	combo(snowRegion, snowOptions, 24, 139, 153)
	create("STATIC", "Sg, кПа", WS_CHILD|WS_VISIBLE, 189, 120, 111, 19, snowGroundLabel)
	edit(snowGround, "", 189, 139, 93, 26)
	button(snowRestore, "Из местности", 291, 139, 107, 29)
	create("STATIC", "Горный район: НЕТ", WS_CHILD|WS_VISIBLE, 405, 116, 114, 22, snowMountainState)
	button(snowMountainButton, "Горные районы", 405, 139, 114, 29)
	label("Тип местности (п. 11.1.6 СП 20.13330.2016)", 24, 174, 491, 18)
	button(helpSnowTerrainID, "?", 490, 192, 29, 24)
	combo(snowTerrain, []string{"А — открытые побережья, степи, тундра", "В — города и леса, препятствия выше 10 м", "С — плотная застройка, здания выше 25 м"}, 24, 192, 459)
	button(14038, "Температура и ветер по СП", 24, 230, 194, 28)
	label("T января, °C", 228, 215, 130, 18)
	edit(snowJanuary, "", 228, 234, 129, 25)
	label("V холодного периода, м/с", 364, 215, 170, 18)
	edit(snowWinterWind, "", 364, 234, 155, 25)
	label("γf — коэффициент надёжности", 24, 273, 235, 20)
	edit(snowGamma, "1,4", 262, 269, 73, 27)
	button(snowGammaReset, "Сброс до нормы 1,4", 343, 269, 176, 27)
	create("STATIC", "", WS_CHILD, 24, 300, 0, 0, snowStatus)
	create("BUTTON", "Крыша защищена от прямого ветра", WS_CHILD|WS_VISIBLE|0x00000003, 24, 301, 247, 18, snowExposed)
	button(helpSnowExposureID, "?", 278, 298, 30, 24)
	create("BUTTON", "Учитывать дополнительные загружения", WS_CHILD|WS_VISIBLE|0x00000003|BS_MULTILINE, 547, 850, 512, 40, snowSensitive)
	button(snowAdditionalQuestion, "?", 1067, 850, 40, 40)
	label("ГЕОМЕТРИЯ КРОВЛИ", 24, 321, 495, 23)
	create("STATIC", "ЛЕВАЯ КРОВЛЯ", WS_CHILD|WS_VISIBLE, 24, 345, 237, 22, snowLeftRoofCaption)
	create("STATIC", "ПРАВАЯ КРОВЛЯ", WS_CHILD|WS_VISIBLE, 271, 345, 248, 22, snowRightRoofCaption)
	combo(snowShape, snowKinds[:11], 24, 369, 235)
	combo(snowRoofLShape, []string{"Нет", "Плоская", "Односкатная", "Двускатная", "Сводчатая", "С фонарём"}, 271, 369, 248)
	// Same rows and sizes, no overlapping controls.
	field := func(id int, name string, x, y int, ww int) {
		create("STATIC", name, WS_CHILD|WS_VISIBLE, x, y, 111, 22, snowFieldLabel(id))
		edit(id, "", x+113, y-3, ww-113, 26)
	}
	field(snowRoofHeight, "H конька, м", 24, 412, 235)
	field(snowRoofLLevel, "H конька, м", 271, 412, 248)
	field(snowSpan, "L₁, м", 24, 443, 235)
	field(snowRoofLSpan, "L₂, м", 271, 443, 248)
	field(snowWidth, "B, м (длина)", 24, 474, 235)
	field(snowUpper, "B, м (длина)", 271, 474, 248)
	create("STATIC", "Уклон / подъём", WS_CHILD|WS_VISIBLE, 24, 504, 112, 22, snowSlopeMainLabel)
	create("STATIC", "Уклон / подъём", WS_CHILD|WS_VISIBLE, 271, 504, 112, 22, snowRoofLModeLabel)
	combo(snowSlopeMode, []string{"α, град", "f, м"}, 136, 499, 72)
	combo(snowRoofLMode, []string{"α, град", "f, м"}, 383, 499, 76)
	edit(snowSlopeValue, "", 211, 499, 48, 26)
	edit(snowRoofLValue, "", 462, 499, 57, 26)
	field(snowSkylightA, "a фонаря, м", 24, 541, 235)
	field(snowRightA, "a фонаря, м", 271, 541, 248)
	field(snowStep, "hf фонаря, м", 24, 572, 235)
	field(snowRightHF, "h1 фонаря, м", 271, 572, 248)
	field(snowLanternRise, "f фонаря, м", 24, 650, 235)
	field(snowRightLanternRise, "f фонаря, м", 271, 650, 248)
	field(snowRightGap, "Разрыв δ, м", 271, 688, 248)
	for _, v := range []struct{ id, x, w int }{{snowLongitudinal, 24, 235}, {snowRightLongitudinal, 271, 248}} {
		create("STATIC", "Шаги вдоль B, м (через ;)", WS_CHILD, v.x, 541, v.w, 22, snowFieldLabel(v.id))
		edit(v.id, "", v.x, 563, v.w, 26)
	}
	create("BUTTON", "Навес", WS_CHILD|WS_VISIBLE|0x00000003, 24, 722, 235, 25, snowLeftCanopy)
	create("BUTTON", "Навес", WS_CHILD|WS_VISIBLE|0x00000003, 271, 722, 248, 25, snowRightCanopy)
	create("BUTTON", "Неутеплённая, таяние от тепла,\nнадлежащий водоотвод", WS_CHILD|WS_VISIBLE|0x00000003|BS_MULTILINE, 24, 607, 237, 38, snowWarm)
	create("BUTTON", "Неутеплённая, таяние от тепла,\nнадлежащий водоотвод", WS_CHILD|WS_VISIBLE|0x00000003|BS_MULTILINE, 271, 607, 248, 38, snowRightWarm)
	create("BUTTON", "Купол: препятствия, шероховатость, защита от ветра", WS_CHILD|WS_VISIBLE|0x00000003, 24, 647, 495, 25, snowDomeObstacles)
	create("BUTTON", "Ходовые мостики или светоаэрационные устройства по коньку", WS_CHILD|0x00000003|BS_MULTILINE, 24, 607, 235, 75, snowRidge)
	create("BUTTON", "Ходовые мостики или светоаэрационные устройства по коньку", WS_CHILD|0x00000003|BS_MULTILINE, 271, 607, 248, 75, snowRightRidge)
	create("STATIC", "", WS_CHILD|0x00000011, 264, 345, 2, 480, snowRoofDivider)
	combo(snowLanternMode, []string{"fф, м", "αф, °"}, 143, 607, 70)
	combo(snowRightLanternMode, []string{"fф, м", "αф, °"}, 390, 607, 70)
	snowSetSel(snowLanternMode, 0)
	snowSetSel(snowRightLanternMode, 0)
	create("STATIC", "n пролётов", WS_CHILD|WS_VISIBLE, 24, 647, 130, 22, snowFieldLabel(snowCount))
	edit(snowCount, "2", 156, 645, 101, 26)
	label("ОБОЗНАЧЕНИЯ РАЗМЕРОВ", 547, 136, 560, 22)
	create("STATIC", "", WS_CHILD|WS_VISIBLE|0x0000000D, 547, 164, 560, 260, snowSketch)
	create("STATIC", "ПЛАН РАСПОЛОЖЕНИЯ ЗОН (ПРИ НАЛИЧИИ)", WS_CHILD|WS_VISIBLE, 547, 453, 560, 22, snowZonePlanCaption)
	create("STATIC", "", WS_CHILD|WS_VISIBLE|0x0000000D, 547, 480, 560, 250, snowZonePlan)
	create("STATIC", "ГАБАРИТЫ", WS_CHILD|WS_VISIBLE, 24, 400, 330, 22, snowSphereBoundsTitle)
	create("STATIC", "КОНИЧЕСКАЯ ЧАСТЬ", WS_CHILD|WS_VISIBLE, 24, 498, 330, 22, snowSphereConeTitle)
	create("STATIC", "СФЕРИЧЕСКАЯ ЧАСТЬ", WS_CHILD|WS_VISIBLE, 24, 598, 330, 22, snowSphereDomeTitle)
	create("STATIC", "α₁, град (касательная у стенки)", WS_CHILD|WS_VISIBLE, 24, 661, 210, 22, snowFieldLabel(snowSphereAlpha1))
	edit(snowSphereAlpha1, "", 240, 658, 94, 26)
	create("STATIC", "Шаг угла β, град", WS_CHILD|WS_VISIBLE, 24, 697, 210, 22, snowFieldLabel(snowSphereBetaStep))
	edit(snowSphereBetaStep, "15", 240, 694, 94, 26)
	create("BUTTON", "Считать строго по формуле", WS_CHILD|WS_VISIBLE|0x00000003, 24, 727, 480, 24, snowSphereStrict)
	create("STATIC", "", WS_CHILD|WS_VISIBLE|0x0000000D, 24, 755, 495, 78, snowSphereWarning)
	snowB9Create()
	snowB8Create()
	snowSpecialCreate()
	snowAssemblyCreate()
	button(snowCalcButton, "РАССЧИТАТЬ", 24, 850, 495, 40)
	devTestButton(devSnowTest, 24, 850, 95, 40)
	snowInputHandles = append([]uintptr(nil), pageControls["snow"][startInput:]...)
	startResult := len(pageControls["snow"])
	label("СХЕМА И ЭПЮРА СНЕГОВЫХ НАГРУЗОК", 24, 121, 720, 24)
	label("Единицы", 909, 125, 68, 20)
	combo(snowUnits, []string{"кПа", "кгс/м²"}, 982, 125, 125)
	create("STATIC", "", WS_CHILD|WS_VISIBLE|0x0000000D, 24, 177, 380, 600, snowNormDiagram)
	create("STATIC", "", WS_CHILD|WS_VISIBLE|0x0000000D, 420, 180, 687, 440, snowDiagram)
	create("STATIC", "РАСЧЁТНЫЕ ВАРИАНТЫ ЗАГРУЖЕНИЯ", WS_CHILD|WS_VISIBLE, 420, 635, 680, 20, snowCasesCaption)
	create("LISTBOX", "", WS_CHILD|WS_VISIBLE|WS_BORDER|WS_VSCROLL|LBS_NOTIFY, 420, 660, 370, 101, snowCasesList)
	create("EDIT", "", WS_CHILD|WS_VISIBLE|WS_BORDER|ES_MULTILINE|ES_READONLY|WS_VSCROLL, 802, 660, 305, 101, snowDetail)
	button(snowSave, "Сохранить в ведомость и новый расчёт", 547, 758, 349, 39)
	button(snowRemove, "Сбросить нагрузки", 906, 758, 201, 39)
	button(snowExportWord, "Word кратко", 547, 805, 270, 36)
	button(snowExportWordFull, "Word полный", 832, 805, 275, 36)
	snowResultHandles = append([]uintptr(nil), pageControls["snow"][startResult:]...)
	// Single navigation button, both calculate and return.
	button(snowTabResults, "В результаты расчёта", 828, 91, 279, 33)
	snowSetTab(0)
}
func snowFill(s SnowCalc) {
	snowDraft = s
	if s.Shape != "sphere_cone" {
		snowSphereBelowGroundWarned = false
		snowSphereInvalidAngleWarned = false
	}
	snowBox(snowRidge, s.RidgeEquipment)
	snowSetSel(snowShape, snowIndex(s.Shape))
	snowSetSel(snowRegion, -1)
	zone := s.Region
	if !s.GroundLocal && s.Ground > 0 && project.Snow.Enabled {
		zone, _, _ = project.SnowInputs()
	}
	for i, name := range snowOptions {
		if name == zone {
			snowSetSel(snowRegion, i)
			break
		}
	}
	unit := "kpa"
	if s.Units == "kgf" {
		unit = "kgf"
	}
	snowSetGroundKpa(s.Ground, unit)
	if s.Ground <= 0 {
		set(snowGround, "")
		snowGroundFieldLast = ""
		snowGroundFieldKpa = 0
	}
	snowGroundUpdateUnitLabel(unit)
	set(snowRoofHeight, decimalInput(s.RoofHeight, 3))
	set(snowSpan, decimalInput(s.Span, 3))
	set(snowWidth, decimalInput(s.Width, 3))
	set(snowLongitudinal, snowLongitudinalStepsText(s.LongitudinalSteps))
	set(snowRightLongitudinal, "")
	if s.RightRoof != nil {
		set(snowRightLongitudinal, snowLongitudinalStepsText(s.RightRoof.LongitudinalSteps))
	}
	set(snowGamma, decimalInput(s.Gamma, 3))
	set(snowCount, fmt.Sprint(s.Count))
	set(snowSkylightA, decimalInput(s.SkylightWidth, 3))
	if s.Shape == "hanging" {
		set(snowStep, decimalInput(s.HangingWidth, 3))
	} else {
		set(snowStep, decimalInput(s.H, 3))
	}
	snowSetSel(snowLanternMode, 0)
	snowSetSel(snowRightLanternMode, 0)
	set(snowLanternRise, decimalInput(s.LanternRise, 3))
	if s.BetaStep <= 0 {
		s.BetaStep = 15
	}
	set(snowSphereBetaStep, decimalInput(s.BetaStep, 3))
	snowBox(snowSphereStrict, s.SphereStrictFormula)
	if s.Shape == "sphere_cone" && s.Span/2 > s.SkylightWidth && s.Angle > 0 {
		set(snowSphereAlpha1, decimalInput(sphereConeTangentAngle(s), 2))
	} else {
		set(snowSphereAlpha1, "")
	}
	mode := 0
	v := s.Angle
	if s.SlopeMode == "height" || s.Shape == "vault" || s.Shape == "dome" || s.Shape == "multi_vault" {
		mode = 1
		v = s.Rise
	}
	snowSetSel(snowSlopeMode, mode)
	snowPrevSlopeMode = mode
	set(snowSlopeValue, decimalInput(v, 3))
	if s.JanuarySet {
		set(snowJanuary, decimalInput(s.JanuaryTemp, 2))
	} else {
		set(snowJanuary, "")
	}
	if s.WinterWindSet {
		set(snowWinterWind, decimalInput(s.WinterWind, 2))
	} else {
		set(snowWinterWind, "")
	}
	terr := 1
	if s.Terrain == "А" {
		terr = 0
	}
	if s.Terrain == "С" {
		terr = 2
	}
	snowSetSel(snowTerrain, terr)
	snowBox(snowExposed, !s.Exposed)
	snowBox(snowWarm, s.WarmRoof)
	snowBox(snowSensitive, snowAdditionalEnabled(s))
	snowBox(snowDomeObstacles, s.DomeObstacles)
	snowSetSel(snowUnits, 0)
	if s.Units == "kgf" {
		snowSetSel(snowUnits, 1)
	}
	if s.Shape == "step" {
		u, l := s.stepRoofs()
		if u.RoofHeight == 0 {
			u.RoofHeight = u.EdgeLevel + u.Rise
		}
		if l.RoofHeight == 0 {
			l.RoofHeight = l.EdgeLevel + l.Rise
		}
		if u.RoofHeight == 0 {
			u.RoofHeight = s.RoofHeight
		}
		set(snowRoofHeight, decimalInput(u.RoofHeight, 3))
		set(snowSpan, decimalInput(u.Span, 3))
		set(snowSlopeValue, decimalInput(u.Angle, 3))
		snowSetSel(snowSlopeMode, 0)
		// The left 'Перепад высот' template retains legacy upper roof data.
		snowRoofPartSelection(l, snowRoofLShape, snowRoofLSpan, snowRoofLMode, snowRoofLValue, snowRoofLLevel)
		snowPrevRightSlopeMode = snowSel(snowRoofLMode)
		if u.Width > 0 {
			set(snowWidth, decimalInput(u.Width, 3))
		}
		set(snowLongitudinal, snowLongitudinalStepsText(u.LongitudinalSteps))
		b := l.Width
		if b <= 0 {
			b = s.Width
		}
		set(snowUpper, decimalInput(b, 3))
		set(snowRightLongitudinal, snowLongitudinalStepsText(l.LongitudinalSteps))
		set(snowSkylightA, "0")
		set(snowStep, "0")
	} else if s.RightRoof != nil && s.RightRoof.Shape != "none" {
		snowRoofPartSelection(*s.RightRoof, snowRoofLShape, snowRoofLSpan, snowRoofLMode, snowRoofLValue, snowRoofLLevel)
		set(snowUpper, decimalInput(s.RightRoof.Width, 3))
		set(snowRightA, decimalInput(s.RightRoof.SkylightWidth, 3))
		set(snowRightHF, decimalInput(s.RightRoof.LanternHeight, 3))
		set(snowRightLanternRise, decimalInput(s.RightRoof.LanternRise, 3))
		set(snowRightGap, decimalInput(s.StepGap, 3))
		snowBox(snowRightWarm, s.RightRoof.WarmRoof)
		snowBox(snowRightRidge, s.RightRoof.RidgeEquipment)
		snowPrevRightSlopeMode = snowSel(snowRoofLMode)
	} else {
		snowSetSel(snowRoofLShape, 0)
		set(snowRoofLLevel, decimalInput(s.RoofHeight, 3))
		set(snowRoofLSpan, decimalInput(s.Span, 3))
		set(snowUpper, decimalInput(s.Width, 3))
		snowSetSel(snowRoofLMode, 0)
		snowPrevRightSlopeMode = 0
		set(snowRoofLValue, "0")
		set(snowRightA, "0")
		set(snowRightHF, "0")
		set(snowRightLanternRise, "0")
		set(snowRightGap, "0")
		snowBox(snowRightWarm, false)
		snowBox(snowRightRidge, false)
	}

	snowB9Fill(s)
	snowB8Fill(s)
	snowSpecialFill(s)
	if s.Span <= 0 {
		for _, id := range []int{snowRoofHeight, snowSpan, snowWidth, snowCount, snowSkylightA, snowStep, snowSlopeValue, snowRoofLSpan, snowRoofLLevel, snowUpper, snowRoofLValue, snowRightA, snowRightHF, snowLanternRise, snowRightLanternRise} {
			set(id, "")
		}
	}
	snowAssemblyUIFill(s)
	snowLayout()
	snowUpdateStatus()
}
func snowBringSelectorsForward() {
	p := u32.NewProc("SetWindowPos")
	for _, id := range []int{snowShape, snowRoofLShape, snowSlopeMode, snowRoofLMode, snowRegion, snowTerrain, snowUnits} {
		if controls[id] != 0 {
			p.Call(controls[id], 0, 0, 0, 0, 0, 0x13)
		}
	}
}
func snowPageEntered() {
	if snowReturnFromMountain {
		current := project.Site
		changed := current.MountainID != snowBeforeMountainSite.MountainID || current.ElevationText() != snowBeforeMountainSite.ElevationText() || current.Region != snowBeforeMountainSite.Region || current.SnowZone != snowBeforeMountainSite.SnowZone
		// Only a confirmed change of mountain/site data replaces an earlier manual snow value.
		if changed {
			project.Snow = ClimateOverride{}
			snowDraft.GroundLocal = false
		}
		snowReturnFromMountain = false
	}
	s := snowDraft
	if project.SnowCalc != nil {
		s = *project.SnowCalc
	}
	if snowDeferredShape(s.Shape) {
		message("Эта расчётная схема отложена до последующих версий. Сохранённый расчёт не изменён.", false)
		s = snowBlankDraft()
		snowCurrentBlockID = 0
		editingReportBlockID = 0
	}
	// The Snow module always inherits an existing site's zone unless a user explicitly overrode it.
	zone, sg, over := project.SnowInputs()
	if !s.GroundLocal && sg > 0 {
		s.Region, s.Ground = zone, sg
	}
	if s.Ground == 0 && s.Region != "" {
		if v, ok := snowForZone(s.Region); ok {
			s.Ground = v
		}
	}
	s.GroundLocal = over
	if s.ClimateOrigin != "manual" && (project.Site.ClimateJanuarySet || project.Site.ClimateWindSet) {
		s.InheritClimate(project.Site)
	}
	snowFill(s)
	snowAssemblyRestoreDraft(project.SnowDraft)
	snowBringSelectorsForward()
	snowRefreshCases()
	snowSetTab(0)
}
func snowUpdateStatus() {
	if project.Site.MountainID != "" {
		set(snowMountainState, "Горный район: ДА")
	} else {
		set(snowMountainState, "Горный район: НЕТ")
	}
	zone, sg, over := project.SnowInputs()
	name := "Район не указан. Выберите I–VIII и проверьте Sg."
	if sg > 0 {
		src := "характеристик местности"
		if over {
			src = "локального выбора"
		}
		unit := "кПа"
		if snowSel(snowUnits) == 1 {
			unit = "кгс/м²"
		}
		name = fmt.Sprintf("Sg = %s %s, район %s · источник: %s", snowGroundUnitText(sg, snowDraft.Units), unit, zone, src)
	}
	if project.SnowCalc != nil && project.SnowCalc.Enabled {
		name += " · ДОБАВЛЕНО В ВЕДОМОСТЬ"
	}
	set(snowStatus, name)
}
func snowRead() (SnowCalc, error) {
	if snowAssemblyUseModel() {
		return snowAssemblyRead(snowDraft)
	}
	s := snowDraft
	additional := snowIsChecked(snowSensitive)
	s.AdditionalLoads = &additional
	s.RoofAssembly = nil
	s.StepGap = 0
	if i := snowSel(snowShape); i >= 0 && i < len(snowKindKeys) {
		s.Shape = snowKindKeys[i]
	}
	if i := snowSel(snowRegion); i >= 0 && i < len(snowOptions) {
		s.Region = snowOptions[i]
	}
	if snowSpecialShape(s.Shape) {
		return snowSpecialRead(s)
	}
	if s.Shape == "double_step" {
		return snowB9Read(s)
	}
	s.DoubleStep = nil
	s.LeftTransport = nil
	s.LowerCanopy = false
	s.LeftCanopy, s.RightCanopy = false, false
	var err error
	s.LongitudinalSteps = nil
	if snowUsesLongitudinalSteps(s.Shape) || s.Shape == "step" {
		s.LongitudinalSteps, err = snowParseLongitudinalSteps(get(snowLongitudinal))
		if err != nil {
			return s, err
		}
		if len(s.LongitudinalSteps) > 0 {
			s.Width, err = snowLongitudinalWidth(s.LongitudinalSteps)
			if err != nil {
				return s, err
			}
		}
	}
	fields := []struct {
		id   int
		v    *float64
		name string
	}{
		{snowGamma, &s.Gamma, "γf"},
		{snowRoofHeight, &s.RoofHeight, "H конька левой кровли"},
		{snowSpan, &s.Span, "L"}, {snowWidth, &s.Width, "B"},
	}
	for _, f := range fields {
		// У круглого покрытия Б.15а нет отдельной длины B.
		// Не считывать и не проверять скрытое поле прямоугольной кровли.
		if (s.Shape == "parapet" || s.Shape == "hanging") && f.id == snowRoofHeight {
			// Retain a valid hidden input for switching roof types; it has no effect here.
			if !num(s.RoofHeight) || s.RoofHeight < 0 {
				s.RoofHeight = 0
			}
			continue
		}
		if (s.Shape == "sphere_cone" || s.Shape == "cone" || s.Shape == "dome") && f.id == snowWidth {
			continue
		}
		if f.id == snowWidth && len(s.LongitudinalSteps) > 0 {
			continue
		}
		if *f.v, err = snowNumber(f.id); err != nil {
			return s, fmt.Errorf("%s: %w", f.name, err)
		}
	}
	if s.Ground, err = snowReadGroundKpa(); err != nil {
		return s, fmt.Errorf("Sg: %w", err)
	}
	if s.Ground <= 0 {
		return s, fmt.Errorf("Укажите Sg или снеговой район")
	}
	if s.Shape != "parapet" && s.Shape != "hanging" && s.RoofHeight <= 0 {
		return s, fmt.Errorf("H конька левой кровли должна быть больше нуля")
	}
	if s.Shape == "sphere_cone" || s.Shape == "cone" || s.Shape == "dome" {
		s.Width = s.Span
	}
	if s.Span <= 0 || s.Width <= 0 {
		return s, fmt.Errorf("Размеры L и B должны быть положительными")
	}
	if s.Shape == "multi_gable" || s.Shape == "multi_vault" || s.Shape == "shed" {
		c, e := snowNumber(snowCount)
		if e != nil || c != math.Floor(c) {
			return s, fmt.Errorf("Число пролётов должно быть целым")
		}
		s.Count = int(c)
	}
	if j := snowSel(snowTerrain); j >= 0 && j < 3 {
		s.Terrain = []string{"А", "В", "С"}[j]
	}
	s.SlopeMode = "angle"
	s.Angle = 0
	s.Rise = 0
	if snowSel(snowSlopeMode) == 1 || s.Shape == "vault" || s.Shape == "dome" || s.Shape == "multi_vault" {
		s.SlopeMode = "height"
	}
	v, e := 0.0, error(nil)
	if s.Shape != "parapet" && s.Shape != "flat" && s.Shape != "shed" && s.Shape != "hanging" {
		if strings.TrimSpace(get(snowSlopeValue)) == "" {
			return s, fmt.Errorf("Укажите уклон или подъём покрытия")
		}
		v, e = snowNumber(snowSlopeValue)
	}
	if e != nil {
		return s, fmt.Errorf("Уклон/подъём левой кровли: %w", e)
	}
	if s.SlopeMode == "height" {
		s.Rise = v
	} else {
		s.Angle = v
	}
	if s.Shape == "sphere_cone" {
		s.SkylightWidth, e = snowNumber(snowSkylightA)
		if e != nil {
			return s, fmt.Errorf("Радиус конуса r: %w", e)
		}
		s.H, e = snowNumber(snowStep)
		if e != nil {
			return s, fmt.Errorf("Подъём f от стенки до конька: %w", e)
		}
		s.SphereStrictFormula = snowIsChecked(snowSphereStrict)
		s.BetaStep, e = snowNumber(snowSphereBetaStep)
		if e != nil || s.BetaStep <= 0 || s.BetaStep > 180 {
			return s, fmt.Errorf("Шаг β должен быть больше 0 и не превышать 180°")
		}
		if s.SlopeMode == "height" && s.SkylightWidth > 0 {
			s.Angle = math.Atan2(s.Rise, s.SkylightWidth) * 180 / math.Pi
		}
	}
	if s.Shape == "hanging" {
		s.HangingWidth, e = snowNumber(snowStep)
		if e != nil || s.HangingWidth <= 0 || s.HangingWidth > s.Span {
			return s, fmt.Errorf("Ширина центральной зоны b: 0 < b ≤ l")
		}
		s.Angle, s.Rise = 0, 0
		s.SlopeMode = "angle"
		s.RightRoof = nil
	} else {
		s.HangingWidth = 0
	}
	if s.Shape == "parapet" {
		// The existing UI is a flat roof; hidden slope values from another shape are irrelevant.
		s.Angle, s.Rise = 0, 0
		s.SlopeMode = "angle"
		s.RightRoof = nil
		if strings.TrimSpace(get(snowStep)) == "" {
			return s, fmt.Errorf("Укажите высоту парапета")
		}
		s.H, e = snowNumber(snowStep)
		if e != nil {
			return s, fmt.Errorf("Высота парапета: %w", e)
		}
	}
	if s.Shape == "skylight" {
		s.SkylightWidth, e = snowNumber(snowSkylightA)
		if e != nil {
			return s, fmt.Errorf("Ширина фонаря: %w", e)
		}
		s.H, e = snowNumber(snowStep)
		if e != nil {
			return s, fmt.Errorf("Высота фонаря h1: %w", e)
		}
		s.LanternRise = 0
		if strings.TrimSpace(get(snowLanternRise)) != "" {
			s.LanternRise, e = snowLanternRiseValue(snowSkylightA, snowLanternRise, snowLanternMode)
			if e != nil || s.LanternRise < 0 {
				return s, fmt.Errorf("Подъём покрытия фонаря f должен быть неотрицательным")
			}
		}
	}
	if s.Shape == "cone" || s.Shape == "dome" || s.Shape == "sphere_cone" {
		s.RightRoof = nil
	}
	s.DomeObstacles = snowIsChecked(snowDomeObstacles)
	s.WarmRoof = s.Shape != "flat" && s.Shape != "shed" && s.Shape != "parapet" && snowIsChecked(snowWarm)
	s.RidgeEquipment = s.Shape == "gable" && snowIsChecked(snowRidge)
	s.RoofSensitive = false
	if err := snowReadClimateControls(&s); err != nil {
		return s, err
	}
	if snowSel(snowRoofLShape) > 0 && (s.Shape == "flat" || s.Shape == "mono" || s.Shape == "gable" || s.Shape == "vault" || s.Shape == "skylight" || s.Shape == "step") {
		r, e := snowReadRoofPart(snowRoofLShape, snowRoofLSpan, snowRoofLMode, snowRoofLValue, snowRoofLLevel)
		if e != nil {
			return s, fmt.Errorf("Правая кровля: %w", e)
		}
		if snowUsesLongitudinalSteps(r.Shape) {
			r.LongitudinalSteps, e = snowParseLongitudinalSteps(get(snowRightLongitudinal))
			if e != nil {
				return s, fmt.Errorf("Правая кровля: %w", e)
			}
		}
		if len(r.LongitudinalSteps) > 0 {
			r.Width, e = snowLongitudinalWidth(r.LongitudinalSteps)
		} else {
			r.Width, e = snowNumber(snowUpper)
		}
		if e != nil {
			return s, fmt.Errorf("B правой кровли: %w", e)
		}
		if r.Width <= 0 {
			return s, fmt.Errorf("B правой кровли должно быть больше нуля")
		}
		left := SnowRoofPart{Shape: s.Shape, Span: s.Span, Width: s.Width, Angle: s.Angle, Rise: s.Rise, SlopeMode: s.SlopeMode, SkylightWidth: s.SkylightWidth, LanternHeight: s.H, LanternRise: s.LanternRise}
		s.LeftTransport, e = snowB8ReadTransport(left, 0)
		if e != nil {
			return s, e
		}
		r.Transport, e = snowB8ReadTransport(r, 1)
		if e != nil {
			return s, e
		}
		s.LeftCanopy, s.RightCanopy = snowIsChecked(snowLeftCanopy), snowIsChecked(snowRightCanopy)
		if s.Shape == "step" {
			s.LowerCanopy = snowIsChecked(snowB8Canopy)
		} else {
			geometry := s
			snowResolveSlope(&geometry)
			left.Rise = geometry.Rise
			left.Angle = geometry.Angle
			left.RoofHeight = geometry.RoofHeight
			s.LowerCanopy = snowLowerCanopyForPair(left, r, s.LeftCanopy, s.RightCanopy)
		}
		s.StepGap = 0
		if strings.TrimSpace(get(snowRightGap)) != "" {
			s.StepGap, e = snowNumber(snowRightGap)
			if e != nil || s.StepGap < 0 {
				return s, fmt.Errorf("Разрыв между покрытиями должен быть неотрицательным")
			}
		}
		if s.Shape == "step" {
			upper := SnowRoofPart{Shape: "flat", Span: s.Span, RoofHeight: s.RoofHeight, EdgeLevel: s.RoofHeight, Width: s.Width, LongitudinalSteps: s.LongitudinalSteps}
			s.UpperRoof = upper
			s.LowerRoof = r
			if upper.EdgeLevel <= r.EdgeLevel {
				return s, fmt.Errorf("При схеме перепада верхняя кровля должна быть выше нижней")
			}
			s.H = upper.EdgeLevel - r.EdgeLevel
			s.Upper = upper.Span
			s.Lower = r.Span
			s.LowerShape = r.Shape
			s.RightRoof = nil
			s.RoofHeight = upper.RoofHeight
			s.Span = upper.Span + r.Span
		} else {
			s.RightRoof = &r
		}
	} else if s.Shape == "step" {
		return s, fmt.Errorf("Для перепада высот выберите тип правой (нижней) кровли")
	} else {
		s.RightRoof = nil
	}
	if s.Shape == "flat" {
		s.Angle = 0
		s.Rise = 0
	}
	return s, nil
}

// The load engine stays in kPa. User interface only changes presentation.
func snowUIUnits() (float64, string) {
	if snowSel(snowUnits) == 1 {
		return 101.9716212978, "кгс/м²"
	}
	return 1, "кПа"
}
func snowUILoad(v float64) string {
	k, _ := snowUIUnits()
	if k > 1 {
		return decimalInput(v*k, 1)
	}
	return decimalInput(v*k, 3)
}
func snowRefreshCases() {
	previous := int(send(snowCasesList, LB_GETCURSEL, 0, 0))
	if previous == -1 {
		previous = snowShownView
	}
	send(snowCasesList, LB_RESETCONTENT, 0, 0)
	views := snowDisplayViews(snowDraft)
	set(snowCasesCaption, fmt.Sprintf("РАСЧЁТНЫЕ ВАРИАНТЫ ЗАГРУЖЕНИЯ (%d)", len(views)))
	for i, v := range views {
		_, unit := snowUIUnits()
		name := fmt.Sprintf("%s   ·   μmax = %s   ·   Sр = %s %s", v.Title, decimalInput(v.MaxMu(), 3), snowUILoad(snowCaseCalc(snowDraft, v.Cases[0]).QDesign(v.MaxMu())), unit)
		if snowDraft.Shape == "snow_slide" && snowDraft.SlideResult != nil {
			name = v.Title + " · Tр = " + decimalInput(snowDraft.SlideResult.Design, 3) + " кН/м"
		}
		pSend.Call(controls[snowCasesList], LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(name))))
		_ = i
	}
	if len(snowDraft.Cases) > 0 {
		if previous < 0 || previous >= len(snowDisplayViews(snowDraft)) {
			previous = 0
		}
		snowDrawCase, snowShownView = previous, previous
		send(snowCasesList, LB_SETCURSEL, uintptr(previous), 0)
	}
	snowShowCase()
}
func snowShowCase() {
	if snowSpecialShape(snowDraft.Shape) {
		set(snowDetail, strings.Join(snowSpecialNotes(snowDraft), "\r\n"))
		if controls[snowDiagram] != 0 {
			invalidateSnow.Call(controls[snowDiagram], 0, 1)
		}
		return
	}
	views := snowDisplayViews(snowDraft)
	if len(views) == 0 {
		set(snowDetail, "Выберите исходные данные и нажмите «Рассчитать».")
	} else {
		i := int(send(snowCasesList, LB_GETCURSEL, 0, 0))
		if i >= 0 && i < len(views) {
			snowShownView = i
		}
		if snowShownView >= len(views) {
			snowShownView = 0
		}
		v := views[snowShownView]
		note := v.Note
		if v.RoofGroup != "" {
			note = v.RoofGroup + "\r\n" + snowStepRule(snowDraft) + "\r\n" + note
		}
		if status := snowParapetStatus(snowDraft); status != "" {
			note = status + "\r\n" + note
		}
		if v.MultiSpan {
			note = v.Title + "\r\n" + v.JointNote + "\r\n" + note
		}
		if note != "" {
			note += "\r\n"
		}
		for j, c := range v.Cases {
			zone := ""
			if title := v.zoneTitle(j); title != "" {
				zone = title + ": "
			}
			m := snowDraft.MaxMu(c)
			local := snowCaseCalc(snowDraft, c)
			note += fmt.Sprintf("%sμmax=%s; Sн=%s; Sр=%s\r\n", zone, decimalInput(m, 3), snowUILoad(local.Q(m)), snowUILoad(local.QDesign(m)))
			if d := snowDimensionNote(local, c); d != "" {
				note += d + "\r\n"
			}
			if c.Sector != nil || c.StepDrift {
				note += c.Note + "\r\n"
			}
			if !snowSpecialShape(local.Shape) && local.Shape != "cone" && local.Shape != "dome" && local.Shape != "sphere_cone" && local.Shape != "parapet" && local.Shape != "hanging" {
				_, unit := snowUIUnits()
				note += "Ординаты и длины участков (" + unit + "):\r\n" + snowPlotIntervalDetails(local, c, snowUILoad)
			}
		}
		note += fmt.Sprintf("ce=%s; ct=%s; γf=%s.", decimalInput(snowCaseCalc(snowDraft, v.Cases[0]).CE, 3), decimalInput(snowDraft.CT, 3), decimalInput(snowDraft.Gamma, 3))
		if snowDraft.Shape == "parapet" {
			for _, c := range v.Cases {
				if strings.Contains(c.Title, "Дополнительная проверка") {
					note += "\r\n" + c.Note
					if p := snowParapetB8(snowDraft); p.widthMethod == "nonpositive" && p.issue == "" {
						note += "\r\nD ≤ 0: принята предельная длина по согласованной инженерной трактовке."
					}
				}
			}
			note += "\r\n\r\nСправочная информация:\r\n" + strings.Join(snowParapetMethodNotes(), "\r\n")
		}
		if notice := snowLargeRoofNotice(snowDraft); notice != "" {
			note = notice + "\r\n" + note
		}
		if notice := snowLongitudinalNotice(snowDraft); notice != "" {
			note = notice + "\r\n" + note
		}
		if notice := snowStandardPairNote(snowDraft); notice != "" {
			note = notice + "\r\n" + note
		}
		if notice := snowPairWarning(snowDraft); notice != "" {
			note = notice + "\r\n" + note
		}
		if notice := snowRidgeNotice(snowDraft); notice != "" {
			note = notice + "\r\n" + note
		}
		note = snowPurlinUINote + "\r\n" + note
		set(snowDetail, note)
	}
	if controls[snowDiagram] != 0 {
		invalidateSnow.Call(controls[snowDiagram], 0, 1)
	}
	if controls[snowNormDiagram] != 0 {
		invalidateSnow.Call(controls[snowNormDiagram], 0, 1)
	}
}
func snowCalculate(showError bool) bool {
	s, e := snowRead()
	if e == nil {
		s, e = SnowCompute(s)
	}
	if e != nil {
		if showError {
			message(e.Error(), true)
		}
		return false
	}
	snowDraft = s
	if s.Shape == "sphere_cone" {
		set(snowSpan, decimalInput(s.Span, 3))
		set(snowSphereAlpha1, decimalInput(sphereConeTangentAngle(s), 2))
	}
	snowRefreshCases()
	if showError {
		if s.RoofAssembly != nil {
			snowAssemblyStoreDraft()
		}
		if warning := snowLargeRoofWarning(s); warning != "" {
			message(warning, false)
		}
		if warning := snowHighRoofWarning(s); warning != "" {
			message(warning, false)
		}

		if warning := snowLongitudinalNotice(s); warning != "" {
			message(warning, false)
		}
		if warning := snowPairWarning(s); warning != "" {
			message(warning, false)
		}
		snowSetTab(1)
	}
	if showError {
		project.initReportBlocks(tempSections.Sections)
		snowCurrentBlockID = project.putSnowCalc(snowCurrentBlockID, s)
		projectHomeOverview()
	}
	return true
}
func snowAction(id int) bool {
	if snowAssemblyUIAction(id) {
		return true
	}

	switch id {
	case snowTabInputs:
		snowSetTab(0)
		return true
	case snowTabResults:
		if snowCurrentTab == 0 {
			snowCalculate(true)
		} else {
			snowSetTab(0)
		}
		return true
	case snowAdditionalQuestion:
		message(snowAdditionalHelp, false)
		return true
	case snowSensitive, snowWarm, snowRightWarm, snowRidge, snowRightRidge, snowDomeObstacles, snowExposed, snowSphereStrict:
		return true
	case snowGammaReset:
		set(snowGamma, "1,4")
		return true
	case snowCalcButton:
		snowCalculate(true)
		return true
	case snowMountainButton:
		snowRememberSiteGround()
		siteReturnPage = "snow"
		snowBeforeMountainSite = project.Site
		snowReturnFromMountain = true
		switchPage("site")
		return true
	case snowRestore:
		if project.Site.SnowZone == "" || project.Site.EffectiveSnow() <= 0 {
			snowRememberSiteGround()
			snowReturnFromMountain = false
			siteReturnPage = "snow"
			switchPage("site")
			return true
		}
		project.Snow = ClimateOverride{}
		refreshClimateUI()
		snowRefreshSiteInputs()
		snowFinishSiteRefresh()
		return true
	case snowApply:
		s, e := snowRead()
		if e != nil {
			message(e.Error(), true)
			return true
		}
		if isKChoice(s.Region) {
			if !specialSnowSite(project.Site) {
				message("Для приложения К сначала выберите соответствующий населённый пункт в характеристиках местности", true)
				return true
			}
			s.Region = project.Site.SnowZone
		}
		if s.Region != snowOptionMountain {
			if _, ok := snowForZone(s.Region); !ok {
				message("Выберите снеговой район I–VIII", true)
				return true
			}
		}
		if s.Ground <= 0 {
			message("Укажите нормативный вес снега Sg в выбранных единицах", true)
			return true
		}
		project.Snow = ClimateOverride{Enabled: true, Zone: s.Region, Value: s.Ground, Mode: "Ручной выбор в снеговом модуле"}
		s.GroundLocal = true
		snowDraft = s
		snowUpdateStatus()
		refreshClimateUI()
		return true
	case snowSave:
		if !snowCalculate(true) {
			return true
		}
		name, ok := askReportBlockName(project.suggestedCurrentName("snow", snowCurrentBlockID))
		if !ok {
			return true
		}
		project.renameBlock(snowCurrentBlockID, name)
		project.SnowDraft = nil
		snowDraft = snowBlankDraft()
		project.SnowCalc = nil
		snowCurrentBlockID = 0
		editingReportBlockID = 0
		snowPageEntered()
		snowUpdateStatus()
		snowSetTab(0)
		projectHomeOverview()
		return true
	case snowRemove:
		// Only clear the working draft; never delete a saved block here.
		project.SnowDraft = nil
		snowCurrentBlockID = 0
		editingReportBlockID = 0
		project.SnowCalc = nil
		snowDraft = snowBlankDraft()
		snowPageEntered()
		snowUpdateStatus()
		snowSetTab(0)
		projectHomeOverview()
		return true

	case snowExportWord, snowExportWordFull:
		if !snowCalculate(true) {
			return true
		}
		mode := wordReportModeFor(id, snowExportWord)
		ext, name := "docx", mode.filename("Снеговая нагрузка")
		path := chooseSave(ext, strings.ToUpper(ext), name, false)
		if path == "" {
			return true
		}
		saveAndNotify(path, func(file string) error {
			return ExportSnowWordMode(snowDraft, file, mode)
		})
		return true
	}
	return false
}

// Convert an already entered pitch to a rise and back without changing the roof.
func snowConvertSlope(modeCtrl, valueCtrl int, oldMode, newMode int, run float64) {
	if oldMode == newMode || run <= 0 {
		return
	}
	v, e := snowNumber(valueCtrl)
	if e != nil || (v < 0 && snowSel(snowShape) != 1) {
		return
	}
	if oldMode == 0 && newMode == 1 {
		if math.Abs(v) >= 90 {
			return
		}
		v = run * math.Tan(v*math.Pi/180)
	} else if oldMode == 1 && newMode == 0 {
		v = math.Atan2(v, run) * 180 / math.Pi
	}
	set(valueCtrl, decimalInput(v, 3))
}
func snowSlopeRun(shape string, span, lantern float64) float64 {
	switch shape {
	case "gable", "cone", "multi_gable", "dome":
		return span / 2
	case "sphere_cone":
		return lantern
	case "skylight":
		return span / 2
	default:
		return span
	}
}

// One warning per continuous underground-roof condition; never repeat on Calculate.
func snowSphereRefreshGeometry(lastEdited int) {
	H, e1 := snowNumber(snowRoofHeight)
	d, e2 := snowNumber(snowSpan)
	r, e3 := snowNumber(snowSkylightA)
	f, e4 := snowNumber(snowStep)
	v, e5 := snowNumber(snowSlopeValue)
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || e5 != nil || H <= 0 || d <= 0 || r <= 0 {
		return
	}
	s := defaultSnowCalc()
	s.Shape = "sphere_cone"
	s.RoofHeight = H
	s.Span = d
	s.SkylightWidth = r
	s.H = f
	if snowSel(snowSlopeMode) == 1 {
		s.Rise = v
		s.Angle = math.Atan2(v, r) * 180 / math.Pi
	} else {
		s.Angle = v
	}
	if s.Angle <= 0 || s.Angle >= 90 {
		return
	}
	if lastEdited == snowSphereAlpha1 {
		a1, er := snowNumber(snowSphereAlpha1)
		if er != nil || a1 <= 0 || a1 >= 180 {
			return
		}
		s.H = sphereConeRiseForAngle1(s, a1)
		if s.Shape == "hanging" {
			set(snowStep, decimalInput(s.HangingWidth, 3))
		} else {
			set(snowStep, decimalInput(s.H, 3))
		}
	}
	old, newD, changed := sphereConeExpandDiameter(&s)
	if changed {
		set(snowSpan, decimalInput(newD, 3))
		if old <= 2*r {
			message(fmt.Sprintf("Внимание! Для сферы с конусом требуется D > 2r. Диаметр D автоматически увеличен с %s до %s м.", decimalInput(old, 3), decimalInput(newD, 3)), false)
		} else {
			message(fmt.Sprintf("Внимание! При заданных размерах касательная сферической части имела бы обратный уклон (α₁ > 90°). Диаметр D автоматически увеличен с %s до %s м.", decimalInput(old, 3), decimalInput(newD, 3)), false)
		}
	}
	set(snowSphereAlpha1, decimalInput(sphereConeTangentAngle(s), 2))
	if sphereConeTangentAngle(s) <= s.Angle {
		if !snowSphereInvalidAngleWarned {
			snowSphereInvalidAngleWarned = true
			message("Внимание! Для нормативной схемы Б.15а должно соблюдаться α₁ > α. При заданных размерах это условие не выполняется. Расчёт выполним условно; проверьте геометрию и применимость схемы СП.", false)
		}
	} else {
		snowSphereInvalidAngleWarned = false
	}
	if s.RoofHeight-s.H < 0 {
		if !snowSphereBelowGroundWarned {
			snowSphereBelowGroundWarned = true
			message("Внимание! При такой геометрии отметка низа кровли оказалась ниже отметки земли. Посчитаем так, но убедитесь, что у вас действительно заглублённое в землю сооружение.", false)
		}
	} else {
		snowSphereBelowGroundWarned = false
	}
}

func snowNotification(id, code int) bool {
	if activePage != "snow" {
		return false
	}
	if snowAssemblyUINotify(id, code) {
		return true
	}
	if id == snowB8PanelButton && code == 0 {
		snowB8PanelOpen = !snowB8PanelOpen
		snowLayout()
		return true
	}
	if code == CBN_SELCHANGE && (id == snowB9ID(0, 1) || id == snowB9ID(1, 1) || id == snowB9ID(2, 1)) {
		snowLayout()
		return true
	}
	if (id == snowShape || id == snowRoofLShape) && code == CBN_SELCHANGE {
		if id == snowShape {
			j := snowSel(snowShape)
			if j >= 0 && j < len(snowKindKeys) {
				sh := snowKindKeys[j]
				if sh == "vault" || sh == "dome" || sh == "multi_vault" {
					set(snowSlopeValue, "")
					snowSetSel(snowSlopeMode, 1)
					snowPrevSlopeMode = 1
				}
				if sh == "sphere_cone" {
					set(snowRoofHeight, "12")
					set(snowSpan, "18")
					set(snowSkylightA, "")
					set(snowStep, "6")
					set(snowSlopeValue, "18")
					set(snowSphereBetaStep, "15")
					snowSetSel(snowSlopeMode, 0)
					snowPrevSlopeMode = 0
					snowSphereRefreshGeometry(0)
				}
				if sh == "skylight" {
					if v, _ := snowNumber(snowSkylightA); v <= 0 {
						set(snowSkylightA, "")
					}
					if v, _ := snowNumber(snowStep); v <= 0 {
						set(snowStep, "")
					}
				}
			}
		} else {
			j := snowSel(snowRoofLShape)
			if j == 4 {
				set(snowRoofLValue, "")
				snowSetSel(snowRoofLMode, 1)
				snowPrevRightSlopeMode = 1
			}
			if j == 5 {
				if v, _ := snowNumber(snowRightA); v <= 0 {
					set(snowRightA, "")
				}
				if v, _ := snowNumber(snowRightHF); v <= 0 {
					set(snowRightHF, "")
				}
			}
		}
		snowLayout()
		return true
	}
	if (id == snowLanternMode || id == snowRightLanternMode) && code == CBN_SELCHANGE {
		snowChangeLanternMode(id)
		return true
	}
	if id == snowSlopeMode && code == CBN_SELCHANGE {
		newMode := snowSel(snowSlopeMode)
		shape := snowDraft.Shape
		if i := snowSel(snowShape); i >= 0 && i < len(snowKindKeys) {
			shape = snowKindKeys[i]
		}
		span, _ := snowNumber(snowSpan)
		a, _ := snowNumber(snowSkylightA)
		snowConvertSlope(snowSlopeMode, snowSlopeValue, snowPrevSlopeMode, newMode, snowSlopeRun(shape, span, a))
		if shape == "sphere_cone" {
			snowSphereRefreshGeometry(snowSlopeValue)
		}
		snowPrevSlopeMode = newMode
		snowLayout()
		return true
	}
	if id == snowRoofLMode && code == CBN_SELCHANGE {
		newMode := snowSel(snowRoofLMode)
		shapes := []string{"none", "flat", "mono", "gable", "vault", "skylight"}
		j := snowSel(snowRoofLShape)
		shape := "flat"
		if j >= 0 && j < len(shapes) {
			shape = shapes[j]
		}
		span, _ := snowNumber(snowRoofLSpan)
		a, _ := snowNumber(snowRightA)
		snowConvertSlope(snowRoofLMode, snowRoofLValue, snowPrevRightSlopeMode, newMode, snowSlopeRun(shape, span, a))
		snowPrevRightSlopeMode = newMode
		snowLayout()
		return true
	}
	if code == 0x0300 || code == EN_KILLFOCUS {
		if id == snowLongitudinal || id == snowRightLongitudinal || id == snowB9ID(0, 6) || id == snowB9ID(1, 6) || id == snowB9ID(2, 6) {
			snowRefreshLongitudinalFields()
			return true
		}
		switch id {
		case snowCount, snowRoofHeight, snowSpan, snowWidth, snowSkylightA, snowStep, snowSlopeValue, snowLanternRise, snowRoofLLevel, snowRoofLSpan, snowUpper, snowRoofLValue, snowRightA, snowRightHF, snowRightLanternRise, snowRightGap:
			if controls[snowSketch] != 0 {
				invalidateSnow.Call(controls[snowSketch], 0, 1)
			}
		}
	}
	if code == EN_KILLFOCUS && (id == snowRoofHeight || id == snowSpan || id == snowSkylightA || id == snowStep || id == snowSphereAlpha1 || id == snowSlopeValue) {
		if snowSel(snowShape) >= 0 && snowSel(snowShape) < len(snowKindKeys) && snowKindKeys[snowSel(snowShape)] == "sphere_cone" {
			snowSphereRefreshGeometry(id)
		}
		return false
	}
	if id == snowUnits && code == CBN_SELCHANGE {
		// Read using PREVIOUS display units; the combo has already switched.
		sg, err := snowReadGroundKpa()
		if err != nil {
			message("Не удалось преобразовать Sg: "+err.Error(), true)
			return true
		}
		unit := "kpa"
		if snowSel(snowUnits) == 1 {
			unit = "kgf"
		}
		snowDraft.Units = unit
		snowSetGroundKpa(sg, unit)
		snowGroundUpdateUnitLabel(unit)
		snowUpdateStatus()
		snowRefreshCases()
		return true
	}
	if id == snowCasesList && code == LBN_SELCHANGE {
		snowShowCase()
		return true
	}
	if id == snowRegion && code == CBN_SELCHANGE {
		i := snowSel(snowRegion)
		if i >= 0 && i < len(snowOptions) {
			if v, ok := snowValueForChoice(snowOptions[i], project.Site); ok {
				snowSetGroundKpa(v, snowDraft.Units)
			} else {
				snowSetGroundKpa(0, snowDraft.Units)
				set(snowGround, "")
			}
		}
		return true
	}
	return false
}

// Win32 owner-draw uses the native window DC, without a browser or embedded WebView.
type snowRect struct{ Left, Top, Right, Bottom int32 }
type snowDrawStruct struct {
	CtlType, CtlID                uint32
	ItemID, ItemAction, ItemState uint32
	HWNDItem, HDC                 uintptr
	Rect                          snowRect
	ItemData                      uintptr
}

// Screen-only engineering warning. It must not enter DOCX/XLSX or saved cases.
func snowPaintSphereWarning(wp, lp uintptr) bool {
	if wp != snowSphereWarning || lp == 0 {
		return false
	}
	d := (*snowDrawStruct)(unsafe.Pointer(lp))
	dc := d.HDC
	brush, _, _ := g32.NewProc("CreateSolidBrush").Call(0x00FFFFFF)
	u32.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&d.Rect)), brush)
	g32.NewProc("DeleteObject").Call(brush)
	g32.NewProc("SetBkMode").Call(dc, 1)
	g32.NewProc("SetTextColor").Call(dc, 0x0000C0) // COLORREF: dark red
	if headingFont != 0 {
		prev, _, _ := g32.NewProc("SelectObject").Call(dc, headingFont)
		defer g32.NewProc("SelectObject").Call(dc, prev)
	}
	lines := []string{
		"ВНИМАНИЕ! В СП неоднозначна формула зоны 5:",
		"возможно, перепутаны углы α₁ и α₂.",
		"По умолчанию расчёт по геометрии (α₂);",
		"галочка включает буквальную формулу (α₁).",
	}
	for i, line := range lines {
		utf := syscall.StringToUTF16(line)
		g32.NewProc("TextOutW").Call(dc, uintptr(d.Rect.Left+3), uintptr(d.Rect.Top+2+19*int32(i)), uintptr(unsafe.Pointer(&utf[0])), uintptr(len(utf)-1))
	}
	return true
}

func snowPaintDiagram(wp, lp uintptr) bool {
	if wp != snowDiagram || lp == 0 {
		return false
	}
	d := (*snowDrawStruct)(unsafe.Pointer(lp))
	dc := d.HDC
	gp := g32.NewProc("CreatePen")
	goSel := g32.NewProc("SelectObject")
	del := g32.NewProc("DeleteObject")
	move := g32.NewProc("MoveToEx")
	line := g32.NewProc("LineTo")
	txt := g32.NewProc("TextOutW")
	bkg := g32.NewProc("SetBkMode")
	col := g32.NewProc("SetTextColor")
	fill := u32.NewProc("FillRect")
	brush := g32.NewProc("CreateSolidBrush")
	b, _, _ := brush.Call(0x00ffffff)
	fill.Call(dc, uintptr(unsafe.Pointer(&d.Rect)), b)
	del.Call(b)
	// Keep the entire calculated chart inside the separate RIGHT panel,
	// even after vertical resizing; native fonts remain readable.
	plotTop := int(d.Rect.Top)
	plotHeight := int(d.Rect.Bottom - d.Rect.Top)
	verticalScale := math.Min(1, float64(plotHeight)/410)
	fitY := func(y int) int { return plotTop + int(float64(y-plotTop)*verticalScale) }
	drawLine := func(x1, y1, x2, y2 int, c uint32) {
		y1, y2 = fitY(y1), fitY(y2)
		p, _, _ := gp.Call(0, 2, uintptr(c))
		old, _, _ := goSel.Call(dc, p)
		move.Call(dc, uintptr(x1), uintptr(y1), 0)
		line.Call(dc, uintptr(x2), uintptr(y2))
		goSel.Call(dc, old)
		del.Call(p)
	}
	drawText := func(x, y int, t string, c uint32) {
		y = fitY(y)
		u := syscall.StringToUTF16(t)
		if len(u) == 0 {
			return
		}
		col.Call(dc, uintptr(c))
		bkg.Call(dc, 1)
		txt.Call(dc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
	}
	ox := int(d.Rect.Left)
	oy := int(d.Rect.Top)
	w := int(d.Rect.Right - d.Rect.Left)
	measure := g32.NewProc("GetTextExtentPoint32W")
	measureText := func(t string) (int, int) {
		u := syscall.StringToUTF16(t)
		var size struct{ CX, CY int32 }
		ok, _, _ := measure.Call(dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&size)))
		if ok == 0 || verticalScale <= 0 {
			return 0, 0
		}
		return int(size.CX), int(math.Ceil(float64(size.CY) / verticalScale))
	}
	plotLabels := func(items []snowPlotLabel, left, top, right, bottom int) {
		placed := snowPlacePlotLabels(items, left, top, right, bottom, measureText)
		for _, p := range placed {
			x := p.X + p.W/2
			y := p.Y + p.H
			if x != p.Label.X || math.Abs(float64(y-p.Label.Y)) > 6 {
				drawLine(x, y, p.Label.X, p.Label.Y, 0x999999)
			}
		}
		for _, p := range placed {
			// Keep the numbers legible even when a leader crosses a curve.
			r := snowRect{Left: int32(p.X), Top: int32(fitY(p.Y)), Right: int32(p.X + p.W), Bottom: int32(fitY(p.Y + p.H))}
			bg, _, _ := brush.Call(0x00ffffff)
			fill.Call(dc, uintptr(unsafe.Pointer(&r)), bg)
			del.Call(bg)
			drawText(p.X, p.Y, p.Label.Text, 0x333333)
		}
	}
	labelLoad := func(local SnowCalc, mu float64) string {
		if local.ReducedApplicable() {
			return fmt.Sprintf("%s (%s/%s)", snowUILoad(local.Q(mu)), snowUILoad(local.QDesign(mu)), snowUILoad(local.QReduced(mu)))
		}
		return fmt.Sprintf("%s (%s)", snowUILoad(local.Q(mu)), snowUILoad(local.QDesign(mu)))
	}
	if len(snowDraft.Cases) == 0 {
		drawText(ox+20, oy+30, "Введите данные покрытия и нажмите «Рассчитать»", 0x444444)
		return true
	}
	views := snowDisplayViews(snowDraft)
	if len(views) == 0 {
		return true
	}
	if snowShownView < 0 || snowShownView >= len(views) {
		snowShownView = 0
	}
	view := views[snowShownView]
	if len(view.Cases) > 0 && len(view.Cases[0].PlanRegions) > 0 {
		c := view.Cases[0]
		factor, unit := snowUIUnits()
		data, e := snowPlanRegionImage(snowCaseCalc(snowDraft, c), c, factor, unit)
		return e == nil && snowPaintPNG(dc, ox, oy, w, plotHeight, data)
	}
	if snowSpecialShape(snowDraft.Shape) {
		data, e := snowSpecialFigure(snowDraft)
		return e == nil && snowPaintPNG(dc, ox, oy, w, plotHeight, data)
	}
	if snowDraft.Shape == "hanging" && len(view.Cases) > 0 {
		factor, unit := snowUIUnits()
		data, e := snowHangingCaseImage(snowDraft, view.Cases[0], factor, unit)
		if e == nil {
			return snowPaintPNG(dc, ox, oy, w, plotHeight, data)
		}
	}
	if (snowDraft.Shape == "dome" || snowDraft.Shape == "cone") && len(view.Cases) > 0 {
		factor, unit := snowUIUnits()
		data, e := snowDomeSectorImageUnits(snowCaseCalc(snowDraft, view.Cases[0]), view.Cases[0], factor, unit)
		if e == nil {
			return snowPaintPNG(dc, ox, oy, w, plotHeight, data)
		}
	}
	if snowDraft.Shape == "parapet" && len(view.Cases) > 0 {
		factor, unit := snowUIUnits()
		data, err := snowParapetEpureImage(snowDraft, view.Cases[0], factor, unit)
		if err == nil {
			return snowPaintPNG(dc, ox, oy, w, plotHeight, data)
		}
	}
	if len(view.Zones) > 0 {
		// Each A/C/B epure has the same numbered ordinates, vertical load
		// lines and characteristic coordinates as the ordinary roof charts.
		drawText(ox+14, oy+10, view.Title, 0x222222)
		x1, x2 := ox+132, ox+w-28
		maxMu := view.MaxMu()
		if maxMu <= 0 {
			maxMu = 1
		}
		n := len(view.Cases)
		contextH := 0
		if snowDrawActiveProfile(snowDraft, view.Cases[0], x1, oy+28, x2-x1, 65, drawLine, drawText) {
			contextH = 66
		}
		rowH := (410 - 54 - contextH) / n
		if rowH < 83 {
			rowH = 83
		}
		local := snowCaseCalc(snowDraft, view.Cases[0])
		length := local.Span
		if local.RightRoof != nil && local.RightRoof.Shape != "none" {
			length += local.RightRoof.Span
		}
		if length <= 0 {
			length = 1
		}
		xp := func(x float64) int { return x1 + int(x/length*float64(x2-x1)) }
		if a := snowDraft.RoofAssembly; a != nil {
			x := 0.
			for i, sp := range a.Spans {
				center := xp(x + sp.Roof.Span/2)
				drawText(center-15, oy+28, fmt.Sprint(i+1), 0x555555)
				x += sp.Roof.Span
			}
		}
		for j, c := range view.Cases {
			base := oy + 46 + contextH + (j+1)*rowH - 24
			label := ""
			if j < len(view.Zones) {
				label = view.Zones[j]
			}
			drawText(ox+12, base-34, "Зона "+label, 0x222222)
			drawText(ox+12, base-16, "μmax="+decimalInput(snowDraft.MaxMu(c), 2), 0x333333)
			drawLine(x1, base, x2, base, 0x555555)
			// Mark both the endpoints of a step and the ordinary load
			// ordinates; the older charts do not consist of bare outlines.
			localCase := snowCaseCalc(snowDraft, c)
			for i, seg := range c.Intervals {
				xA, xB := xp(seg.X1), xp(seg.X2)
				v := seg.Mu
				y := base - int(46*v/maxMu)
				yEnd := base - int(46*seg.endMu()/maxMu)
				drawLine(xA, y, xB, yEnd, 0xAA4422)
				if v > 0 {
					step := 31
					for x := xA; x <= xB; x += step {
						xm := seg.X1
						if xB > xA {
							xm += float64(x-xA) / float64(xB-xA) * (seg.X2 - seg.X1)
						}
						drawLine(x, base-int(46*seg.muAt(xm)/maxMu), x, base, 0xD5A78A)
					}
				}
				drawLine(xA, y, xA, base, 0xAA4422)
				if i == len(c.Intervals)-1 {
					drawLine(xB, yEnd, xB, base, 0xAA4422)
				}

			}
			drawLine(x2, base, x2+8, base, 0x555555)
			drawLine(x2+2, base-4, x2+8, base, 0x555555)
			drawLine(x2+2, base+4, x2+8, base, 0x555555)
			drawText(x2+10, base-19, "x", 0x444444)
			var labels []snowPlotLabel
			for _, p := range snowPlotOrdinatePoints(localCase, c) {
				labels = append(labels, snowPlotLabel{xp(p.X), base - int(46*p.Mu/maxMu), labelLoad(localCase, p.Mu)})
			}
			labelTop := base - rowH + 8
			if j > 0 {
				labelTop = base - rowH + 27
			}
			plotLabels(labels, x1, labelTop, ox+w-5, base-21)
			snowDrawDimensions(snowDisplayDimensions(localCase, c), xp, base, false, drawLine, drawText)
		}
		return true
	}

	c := view.Cases[0]
	localDraft := snowCaseCalc(snowDraft, c)
	if localDraft.Shape == "sphere_cone" && len(c.Cross) > 0 {
		// Two characteristic diametral cuts of the same spatial load case.
		drawText(ox+15, oy+15, "Пространственное загружение Б.15а, зоны 1–6", 0x222222)
		plot := func(items []SnowInterval, top int, name string) {
			if len(items) == 0 {
				return
			}
			maxMu := 0.
			for _, v := range items {
				if v.Mu > maxMu {
					maxMu = v.Mu
				}
			}
			if maxMu <= 0 {
				maxMu = 1
			}
			x1, x2 := ox+34, ox+w-25
			base := oy + top + 113
			min, max := items[0].X1, items[len(items)-1].X2
			px := func(x float64) int { return x1 + int((x-min)/(max-min)*float64(x2-x1)) }
			py := func(mu float64) int { return base - int(mu/maxMu*80) }
			drawText(x1, oy+top+5, name, 0x222222)
			drawLine(x1, base, x2, base, 0x555555)
			for i, v := range items {
				a, b := px(v.X1), px(v.X2)
				if v.Mu > 0 && i%4 == 0 {
					drawLine((a+b)/2, py(v.Mu), (a+b)/2, base, 0xC9B2A4)
				}
				if i > 0 && math.Abs(items[i-1].Mu-v.Mu) > .12 {
					drawLine(a, py(items[i-1].Mu), a, py(v.Mu), 0xC07028)
				}
				drawLine(a, py(v.Mu), b, py(v.Mu), 0xC07028)
			}
			// Characteristic boundaries of two spherical shoulders and the cone.
			// The chain contains both consecutive dimensions and their coordinates.
			D, r := localDraft.Span, localDraft.SkylightWidth
			points := []float64{0, D/2 - r, D / 2, D/2 + r, D}
			for i, value := range points {
				x := px(value)
				drawLine(x, base+6, x, base+23, 0x555555)
				label := decimalInput(value, 2)
				if i == len(points)-1 {
					label += " м"
				}
				textX := x - len([]rune(label))*3
				if i == 0 {
					textX = x
				}
				if i == len(points)-1 {
					textX = x - len([]rune(label))*7
				}
				drawText(textX, base+24, label, 0x555555)
				if i > 0 && value-points[i-1] > 1e-5 {
					mid := px((value + points[i-1]) / 2)
					length := decimalInput(value-points[i-1], 2) + " м"
					drawText(mid-len([]rune(length))*4, base+44, length, 0x555555)
				}
			}
			drawText(x1+3, base-92, "μmax="+decimalInput(maxMu, 3)+"; Sн,max="+snowUILoad(localDraft.Q(maxMu)), 0x333333)
		}
		plot(c.Intervals, 29, "Сечение по зонам 6–1")
		plot(c.Cross, 213, "Сечение по зонам 2–4–4–2")
		return true
	}
	minX, maxX, maxMu := 0., 0., 0.
	for _, v := range c.Intervals {
		minX = math.Min(minX, v.X1)
		maxX = math.Max(maxX, v.X2)
		maxMu = math.Max(maxMu, v.maxMu())
	}
	L := maxX - minX
	if L <= 0 {
		return true
	}
	xLeft := ox + 35
	xRight := ox + w - 25
	plotW := xRight - xLeft
	pos := func(x float64) int { return xLeft + int((x-minX)/L*float64(plotW)) }
	roofY := oy + 104
	drawText(xLeft, oy+12, view.Title, 0x222222)
	if !snowDrawActiveProfile(snowDraft, c, xLeft, oy+28, plotW, 86, drawLine, drawText) {
		drawLine(xLeft, roofY, xRight, roofY, 0x888888)
		if localDraft.RightRoof != nil && localDraft.RightRoof.Shape != "none" {
			leftLength := localDraft.Span
			drawRoof := func(shape string, x1, x2 int) {
				mid := (x1 + x2) / 2
				switch shape {
				case "gable":
					drawLine(x1, roofY, mid, roofY-30, 0x222222)
					drawLine(mid, roofY-30, x2, roofY, 0x222222)
				case "mono":
					drawLine(x1, roofY, x2, roofY-30, 0x222222)
				case "vault":
					for z := 0; z < 30; z++ {
						x := x1 + (x2-x1)*z/30
						xx := x1 + (x2-x1)*(z+1)/30
						y := roofY - int(31*math.Sin(math.Pi*float64(z)/30))
						yy := roofY - int(31*math.Sin(math.Pi*float64(z+1)/30))
						drawLine(x, y, xx, yy, 0x222222)
					}
				case "skylight":
					a := float64(x2-x1) * .32 / 2
					l, r := int(float64(mid)-a), int(float64(mid)+a)
					drawLine(x1, roofY, l, roofY-14, 0x222222)
					drawLine(l, roofY-14, l, roofY-43, 0x222222)
					drawLine(l, roofY-43, mid, roofY-55, 0x222222)
					drawLine(mid, roofY-55, r, roofY-43, 0x222222)
					drawLine(r, roofY-43, r, roofY-14, 0x222222)
					drawLine(r, roofY-14, x2, roofY, 0x222222)
				}
			}
			sep := pos(leftLength)
			drawRoof(localDraft.Shape, xLeft, sep)
			drawRoof(localDraft.RightRoof.Shape, sep, xRight)
		} else {
			switch localDraft.Shape {
			case "gable", "multi_gable":
				n := 1
				if localDraft.Shape == "multi_gable" {
					n = localDraft.Count
				}
				for i := 0; i < n; i++ {
					x1 := pos(float64(i) * L / float64(n))
					x2 := pos(float64(i+1) * L / float64(n))
					xm := (x1 + x2) / 2
					drawLine(x1, roofY, xm, roofY-37, 0x222222)
					drawLine(xm, roofY-37, x2, roofY, 0x222222)
				}
			case "mono":
				if localDraft.Angle < 0 || localDraft.Rise < 0 {
					drawLine(xLeft, roofY-35, xRight, roofY, 0x222222)
				} else {
					drawLine(xLeft, roofY, xRight, roofY-35, 0x222222)
				}
			case "vault", "multi_vault", "dome":
				n := 1
				if localDraft.Shape == "multi_vault" {
					n = localDraft.Count
					if n < 2 {
						n = 2
					}
				}
				for bay := 0; bay < n; bay++ {
					for j := 0; j < 40; j++ {
						u, v := float64(j)/40, float64(j+1)/40
						x1 := xLeft + int((float64(bay)+u)*float64(plotW)/float64(n))
						x2 := xLeft + int((float64(bay)+v)*float64(plotW)/float64(n))
						y1 := roofY - int(math.Sin(u*math.Pi)*40)
						y2 := roofY - int(math.Sin(v*math.Pi)*40)
						drawLine(x1, y1, x2, y2, 0x222222)
					}
				}
			case "parapet":
				drawLine(xLeft, roofY-42, xLeft, roofY, 0x222222)
				drawLine(xLeft, roofY, xRight, roofY, 0x222222)
			case "shed":
				n := localDraft.Count
				if n < 2 {
					n = 2
				}
				for j := 0; j < n; j++ {
					a := pos(float64(j) * localDraft.Span)
					b := pos(float64(j+1) * localDraft.Span)
					drawLine(a, roofY, a+int(float64(b-a)*.95), roofY-35, 0x222222)
					drawLine(a+int(float64(b-a)*.95), roofY-35, b, roofY, 0x222222)
				}
			case "wall", "step":
				st := pos(0)
				drawLine(st, roofY-48, st, roofY, 0x222222)
				if localDraft.Shape == "step" {
					upper, _ := localDraft.stepRoofs()
					switch upper.Shape {
					case "gable":
						mid := (xLeft + st) / 2
						drawLine(xLeft, roofY-48, mid, roofY-76, 0x222222)
						drawLine(mid, roofY-76, st, roofY-48, 0x222222)
					case "mono":
						drawLine(xLeft, roofY-48, st, roofY-76, 0x222222)
					default:
						drawLine(xLeft, roofY-48, st, roofY-48, 0x222222)
					}
				}
				_, lower := localDraft.stepRoofs()
				if lower.Shape == "gable" {
					mid := (st + xRight) / 2
					drawLine(st, roofY, mid, roofY-25, 0x222222)
					drawLine(mid, roofY-25, xRight, roofY, 0x222222)
				}
				if lower.Shape == "mono" {
					drawLine(st, roofY, xRight, roofY-25, 0x222222)
				}
				if lower.Shape == "vault" {
					for j := 1; j <= 64; j++ {
						x1 := st + (j-1)*(xRight-st)/64
						x2 := st + j*(xRight-st)/64
						y1 := roofY - int(25*math.Sin(math.Pi*float64(j-1)/64))
						y2 := roofY - int(25*math.Sin(math.Pi*float64(j)/64))
						drawLine(x1, y1, x2, y2, 0x222222)
					}
				}
			case "skylight":
				a := localDraft.SkylightWidth
				left := pos((localDraft.Span - a) / 2)
				right := pos((localDraft.Span + a) / 2)
				drawLine(xLeft, roofY, left, roofY-18, 0x222222)
				drawLine(left, roofY-18, left, roofY-52, 0x222222)
				drawLine(left, roofY-52, (left+right)/2, roofY-68, 0x222222)
				drawLine((left+right)/2, roofY-68, right, roofY-52, 0x222222)
				drawLine(right, roofY-52, right, roofY-18, 0x222222)
				drawLine(right, roofY-18, xRight, roofY, 0x222222)
			case "sphere_cone":
				// Cone ridge and rounded spherical shoulders, consistent with B.15a.
				a := xLeft + plotW/6
				b := xRight - plotW/6
				m := (xLeft + xRight) / 2
				for j := 0; j < 16; j++ {
					xx1 := xLeft + j*(a-xLeft)/16
					xx2 := xLeft + (j+1)*(a-xLeft)/16
					y1 := roofY - int(18*math.Sin(float64(j)*math.Pi/32))
					y2 := roofY - int(18*math.Sin(float64(j+1)*math.Pi/32))
					drawLine(xx1, y1, xx2, y2, 0x222222)
					drawLine(xRight-(xx1-xLeft), y1, xRight-(xx2-xLeft), y2, 0x222222)
				}
				drawLine(a, roofY-18, m, roofY-42, 0x222222)
				drawLine(m, roofY-42, b, roofY-18, 0x222222)
			case "cone":
				drawLine(xLeft, roofY, xLeft+plotW/2, roofY-37, 0x222222)
				drawLine(xLeft+plotW/2, roofY-37, xRight, roofY, 0x222222)
			}
		}
	}
	drawText(xLeft, oy+132, "Эпюра μ и вертикальная снеговая нагрузка", 0x222222)
	zero := oy + 306
	drawLine(xLeft, zero, xRight+8, zero, 0x555555)
	drawLine(xRight+2, zero-4, xRight+8, zero, 0x555555)
	drawLine(xRight+2, zero+4, xRight+8, zero, 0x555555)
	drawText(xRight+9, zero-21, "x", 0x444444)
	if maxMu <= 0 {
		maxMu = 1
	}
	// Both B.13 local load and the independent B.8 parapet check are
	// continuous profiles. The conservative numeric intervals are NOT the
	// draw instructions (otherwise the extra check appears as a staircase).
	profile, continuous := snowParapetProfile(localDraft, c)
	if continuous {
		for i := 1; i < len(profile); i++ {
			a, b := profile[i-1], profile[i]
			drawLine(pos(a.X), zero-int(110*a.Mu/maxMu), pos(b.X), zero-int(110*b.Mu/maxMu), 0xAD6334)
		}
		for j := 0; j <= 16; j++ {
			x := minX + L*float64(j)/16
			v := snowProfileMuAt(profile, x)
			drawLine(pos(x), zero, pos(x), zero-int(110*v/maxMu), 0xE0B89D)
		}
	} else {
		// Exact horizontal/linear segments, including both sides of each jump.
		for i, seg := range c.Intervals {
			a, b := pos(seg.X1), pos(seg.X2)
			y1, y2 := zero-int(110*seg.Mu/maxMu), zero-int(110*seg.endMu()/maxMu)
			drawLine(a, y1, b, y2, 0xAD6334)
			drawLine(a, zero, a, y1, 0xE0B89D)
			if i > 0 && math.Abs(c.Intervals[i-1].X2-seg.X1) < 1e-8 {
				drawLine(a, zero-int(110*c.Intervals[i-1].endMu()/maxMu), a, y1, 0xAD6334)
			}
			if i == len(c.Intervals)-1 {
				drawLine(b, zero, b, y2, 0xE0B89D)
			}
		}
		for j := 0; j <= 16; j++ {
			x := minX + L*float64(j)/16
			drawLine(pos(x), zero, pos(x), zero-int(110*snowMuAt(c, x)/maxMu), 0xE0B89D)
		}
	}
	// Same physical dimensions as Word, independent of numerical sampling.
	snowDrawDimensions(snowDisplayDimensions(localDraft, c), pos, zero, true, drawLine, drawText)
	var labels []snowPlotLabel
	for _, p := range snowPlotOrdinatePoints(localDraft, c) {
		labels = append(labels, snowPlotLabel{pos(p.X), zero - int(110*p.Mu/maxMu), labelLoad(localDraft, p.Mu)})
	}
	plotLabels(labels, ox+5, oy+150, ox+w-5, zero-23)
	low := "не рассчитывается"
	if localDraft.ReducedApplicable() {
		low = snowUILoad(localDraft.QReduced(localDraft.MaxMu(c)))
	}
	_, unit := snowUIUnits()
	drawText(xRight-116, oy+385, "Нагрузка, "+unit, 0x222222)
	drawText(xLeft, oy+364, fmt.Sprintf("Sн,max = %s %s    Sр,max = %s %s    Sпониж = %s", snowUILoad(localDraft.Q(localDraft.MaxMu(c))), unit, snowUILoad(localDraft.QDesign(localDraft.MaxMu(c))), unit, low), 0x222222)
	return true
}

func snowTemperatureLabel(s SnowCalc) string {
	if !s.JanuarySet {
		return "не задана"
	}
	return decimalInput(s.JanuaryTemp, 1) + " °C"
}
func snowWindLabel(s SnowCalc) string {
	if !s.WinterWindSet {
		return "не задан"
	}
	return decimalInput(s.WinterWind, 1) + " м/с"
}
func snowExposureLabel(s SnowCalc) string {
	if s.CE < 1 {
		return "снижение учтено"
	}
	if !s.JanuarySet || !s.WinterWindSet {
		return "недостаточно климатических данных"
	}
	return "снижение не применяется"
}
func snowReducedLabel(s SnowCalc) string {
	if !s.ReducedApplicable() {
		return snowJanuaryReductionReason(s)
	}
	return "Пониженная нагрузка: 0,5·μ·Sg (п. 10.11 СП 20.13330.2016)."
}

// Draw a dimensioned technical sketch for the currently selected roof. All
// dimensions refer to the input fields; the drawing is not a scale model.
func snowPaintSketch(wp, lp uintptr) bool {
	if wp != snowSketch || lp == 0 {
		return false
	}
	d := (*snowDrawStruct)(unsafe.Pointer(lp))
	shape := snowDraft.Shape
	if i := snowSel(snowShape); i >= 0 && i < len(snowKindKeys) {
		shape = snowKindKeys[i]
	}
	left, top := int(d.Rect.Left), int(d.Rect.Top)
	w, h := int(d.Rect.Right-d.Rect.Left), int(d.Rect.Bottom-d.Rect.Top)
	white, _, _ := g32.NewProc("CreateSolidBrush").Call(0xffffff)
	u32.NewProc("FillRect").Call(d.HDC, uintptr(unsafe.Pointer(&d.Rect)), white)
	g32.NewProc("DeleteObject").Call(white)
	if snowAssemblyPaint(d.HDC, left, top, w, h) {
		return true
	}
	if snowSpecialShape(shape) {
		s := snowDraft
		s.Shape = shape
		if v, e := snowSpecialRead(s); e == nil {
			if v, e = SnowCompute(v); e == nil {
				s = v
			}
		}
		data, e := snowSpecialFigure(s)
		return e == nil && snowPaintPNG(d.HDC, left, top, w, h, data)
	}
	if shape == "double_step" {
		g, e := snowB9ReadGeometry()
		if e != nil {
			g = SnowDoubleStep{Left: SnowRoofPart{Shape: "flat", Span: 18, EdgeLevel: 12}, Middle: SnowRoofPart{Shape: "flat", Span: 18, EdgeLevel: 6}, Right: SnowRoofPart{Shape: "flat", Span: 18, EdgeLevel: 15}}
		}
		data, e := snowDoubleStepImage(g)
		return e == nil && snowPaintPNG(d.HDC, left, top, w, h, data)
	}
	if shape == "hanging" {
		s := snowDraft
		s.Shape = shape
		s.Span, _ = snowNumber(snowSpan)
		s.HangingWidth, _ = snowNumber(snowStep)
		data, e := snowHangingGeometryImage(s)
		return e == nil && snowPaintPNG(d.HDC, left, top, w, h, data)
	}
	if shape == "parapet" {
		s := snowDraft
		s.Shape = shape
		s.Span, _ = snowNumber(snowSpan)
		s.Width, _ = snowNumber(snowWidth)
		s.H, _ = snowNumber(snowStep)
		data, err := snowPreviewCAD(snowInputRoofData(shape, false, false))
		return err == nil && snowPaintPNG(d.HDC, left, top, w, h, data)
	}
	if snowPaintInputGeometry(d.HDC, left, top, w, h, shape) {
		return true
	}
	if (shape == "flat" || shape == "mono" || shape == "gable" || shape == "vault" || shape == "skylight") && snowSel(snowRoofLShape) > 0 {
		if s, ok := snowContextInput(shape); ok && snowContextDC(d.HDC, s, SnowCase{}, left+14, top+18, w-28, h-38) {
			return true
		}
	}
	if j := snowSel(snowRoofLShape); j > 0 && (shape == "flat" || shape == "mono" || shape == "gable" || shape == "vault" || shape == "skylight" || shape == "step") {
		rshapes := []string{"none", "flat", "mono", "gable", "vault", "skylight"}
		if j < len(rshapes) {
			leftshape := shape
			if shape == "step" {
				leftshape = "flat"
			}
			snowPaintRoofAsset(d.HDC, left, top, w/2, h, leftshape, leftshape == "mono" && (snowDraft.Angle < 0 || snowDraft.Rise < 0))
			snowPaintRoofAsset(d.HDC, left+w/2, top, w-w/2, h, rshapes[j], snowDraft.RightRoof != nil && snowDraft.RightRoof.resolvedAngle() < 0)
			return true
		}
	}
	return snowPaintRoofAsset(d.HDC, left, top, w, h, shape, shape == "mono" && (snowDraft.Angle < 0 || snowDraft.Rise < 0))
}

func snowPaintZonePlan(wp, lp uintptr) bool {
	if wp != snowZonePlan || lp == 0 {
		return false
	}
	d := (*snowDrawStruct)(unsafe.Pointer(lp))
	r := d.Rect
	white, _, _ := g32.NewProc("CreateSolidBrush").Call(0xffffff)
	u32.NewProc("FillRect").Call(d.HDC, uintptr(unsafe.Pointer(&r)), white)
	g32.NewProc("DeleteObject").Call(white)
	shape := ""
	if j := snowSel(snowShape); j >= 0 && j < len(snowKindKeys) {
		shape = snowKindKeys[j]
	}
	if shape == "skylight" {
		two := snowSel(snowRoofLShape) == 5
		snowPaintLanternPlan(d.HDC, int(r.Left), int(r.Top), int(r.Right-r.Left), int(r.Bottom-r.Top), two)
	}
	return true
}

func snowPaintNormDiagram(wp, lp uintptr) bool {
	if wp != snowNormDiagram || lp == 0 {
		return false
	}
	d := (*snowDrawStruct)(unsafe.Pointer(lp))
	dc := d.HDC
	fill := u32.NewProc("FillRect")
	b, _, _ := g32.NewProc("CreateSolidBrush").Call(0x00ffffff)
	fill.Call(dc, uintptr(unsafe.Pointer(&d.Rect)), b)
	g32.NewProc("DeleteObject").Call(b)
	x, y := int(d.Rect.Left), int(d.Rect.Top)
	w, h := int(d.Rect.Right-d.Rect.Left), int(d.Rect.Bottom-d.Rect.Top)
	if snowDraft.RoofAssembly != nil {
		if data, err := snowAssemblyGeometryImage(*snowDraft.RoofAssembly, -1); err == nil {
			return snowPaintPNG(dc, x, y, w, h, data)
		}
	}
	write := func(x, y int, s string) {
		u := syscall.StringToUTF16(s)
		g32.NewProc("SetBkMode").Call(dc, 1)
		g32.NewProc("SetTextColor").Call(dc, 0x222222)
		g32.NewProc("TextOutW").Call(dc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
	}
	shape := snowDraft.Shape
	if snowSpecialShape(shape) || shape == "hanging" {
		write(x+10, y+6, "Геометрическая схема")
		var data []byte
		var e error
		if shape == "hanging" {
			data, e = snowHangingGeometryImage(snowDraft)
		} else {
			data, e = snowSpecialFigure(snowDraft)
		}
		if e == nil {
			snowPaintPNG(dc, x+4, y+30, w-8, h-34, data)
		}
		return true
	}
	if shape == "double_step" && snowDraft.DoubleStep != nil {
		write(x+10, y+6, "Геометрическая схема Б.9")
		data, e := snowDoubleStepImage(*snowDraft.DoubleStep)
		if e == nil {
			snowPaintPNG(dc, x+4, y+30, w-8, h-34, data)
		}
		return true
	}
	if shape == "cone" || shape == "dome" || shape == "sphere_cone" {
		write(x+10, y+6, "Схема-пояснение из СП")
		snowPaintNormativeAsset(dc, x+4, y+31, w-8, h-36, shape)
		return true
	}
	write(x+10, y+6, "Геометрическая схема")
	if snowDraft.RightRoof != nil || shape == "step" {
		views := snowDisplayViews(snowDraft)
		if snowShownView >= 0 && snowShownView < len(views) && len(views[snowShownView].Cases) > 0 {
			if snowContextDC(dc, snowDraft, views[snowShownView].Cases[0], x+12, y+45, w-24, 180) {
				if shape == "skylight" || (snowDraft.RightRoof != nil && snowDraft.RightRoof.Shape == "skylight") {
					two := shape == "skylight" && snowDraft.RightRoof != nil && snowDraft.RightRoof.Shape == "skylight"
					write(x+10, y+233, "Схема зон снегового загружения у фонаря")
					snowPaintLanternPlan(dc, x+5, y+258, w-10, h-268, two)
				}
				return true
			}
		}
	}
	if shape == "skylight" {
		two := snowDraft.RightRoof != nil && snowDraft.RightRoof.Shape == "skylight"
		if data, err := snowResultCADImage0665(snowDraft); err == nil {
			snowPaintPNG(dc, x+8, y+30, w-16, 190, data)
		} else {
			snowPaintRoofAsset(dc, x+8, y+36, w-16, 170, shape, false)
		}
		write(x+10, y+223, "Схема зон снегового загружения у фонаря")
		snowPaintLanternPlan(dc, x+5, y+250, w-10, h-260, two)
	} else {
		if data, err := snowResultCADImage0665(snowDraft); err == nil {
			snowPaintPNG(dc, x+8, y+30, w-16, tempMax(150, h-40), data)
		} else {
			snowPaintRoofAsset(dc, x+8, y+40, w-16, tempMax(150, h-60), shape, false)
		}
	}
	return true
}

// Draw the dimension chain from the same characteristic coordinates as Word.
// Short labels remain available in the detail panel even if the plot is narrow.
func snowDrawDimensions(d []float64, pos func(float64) int, base int, coordinates bool, line func(int, int, int, int, uint32), text func(int, int, string, uint32)) {
	if len(d) < 2 {
		return
	}
	last := -10000
	for i, v := range d {
		x := pos(v)
		line(x, base, x, base+7, 0x777777)
		if coordinates {
			t := decimalInput(v, 2)
			tx := x - len([]rune(t))*3
			if i == 0 {
				tx = x
			}
			if i == len(d)-1 {
				tx = x - len([]rune(t))*7
			}
			if tx > last+3 {
				text(tx, base+8, t, 0x555555)
				last = tx + len([]rune(t))*7
			}
		}
	}
	y := base + 9
	if coordinates {
		y = base + 24
	}
	for i := 1; i < len(d); i++ {
		a, b := pos(d[i-1]), pos(d[i])
		t := decimalInput(d[i]-d[i-1], 2) + " м"
		if b-a >= len([]rune(t))*7+8 {
			text((a+b)/2-len([]rune(t))*3, y, t, 0x444444)
		}
	}
}

// Geometry-only preview. It does not calculate loads, validate climate, or
// change the current input; incomplete geometry falls back to static assets.
func snowContextInput(shape string) (SnowCalc, bool) {
	s := SnowCalc{Shape: shape}
	var e error
	if s.Span, e = snowNumber(snowSpan); e != nil || s.Span <= 0 {
		return s, false
	}
	if s.Width, e = snowNumber(snowWidth); e != nil || s.Width <= 0 {
		return s, false
	}
	if s.RoofHeight, e = snowNumber(snowRoofHeight); e != nil || s.RoofHeight <= 0 {
		return s, false
	}
	s.SlopeMode = "angle"
	if shape != "flat" {
		v, e := snowNumber(snowSlopeValue)
		if e != nil {
			return s, false
		}
		if snowSel(snowSlopeMode) == 1 || shape == "vault" {
			s.SlopeMode = "height"
			s.Rise = v
		} else {
			s.Angle = v
		}
	}
	if shape == "skylight" {
		s.SkylightWidth, e = snowNumber(snowSkylightA)
		if e != nil || s.SkylightWidth <= 0 || s.SkylightWidth >= s.Span {
			return s, false
		}
		s.H, e = snowNumber(snowStep)
		if e != nil || s.H <= 0 {
			return s, false
		}
		s.LanternRise, _ = snowLanternRiseValue(snowSkylightA, snowLanternRise, snowLanternMode)
	}
	snowResolveSlope(&s)
	if snowSel(snowRoofLShape) > 0 {
		r, e := snowReadRoofPart(snowRoofLShape, snowRoofLSpan, snowRoofLMode, snowRoofLValue, snowRoofLLevel)
		if e != nil {
			return s, false
		}
		r.Width, e = snowNumber(snowUpper)
		if e != nil || r.Width <= 0 {
			return s, false
		}
		s.RightRoof = &r
		s.StepGap, _ = snowNumber(snowRightGap)
	}
	return s, true
}

func snowContextDC(dc uintptr, s SnowCalc, c SnowCase, x, y, w, h int) bool {
	line := func(x1, y1, x2, y2 int, c uint32) {
		pen, _, _ := g32.NewProc("CreatePen").Call(0, 2, uintptr(c))
		old, _, _ := g32.NewProc("SelectObject").Call(dc, pen)
		g32.NewProc("MoveToEx").Call(dc, uintptr(x1), uintptr(y1), 0)
		g32.NewProc("LineTo").Call(dc, uintptr(x2), uintptr(y2))
		g32.NewProc("SelectObject").Call(dc, old)
		g32.NewProc("DeleteObject").Call(pen)
	}
	text := func(x, y int, t string, c uint32) {
		u := syscall.StringToUTF16(t)
		g32.NewProc("SetBkMode").Call(dc, 1)
		g32.NewProc("SetTextColor").Call(dc, uintptr(c))
		g32.NewProc("TextOutW").Call(dc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
	}
	return snowDrawContext(s, c, x, y, w, h, true, line, text)
}

func snowCADModeCaption(id int, height bool) {
	if controls[id] == 0 {
		return
	}
	want := "f, м"
	if height {
		want = "h, м"
	}
	if int32(send(id, CB_FINDSTRINGEXACT, ^uintptr(0), uintptr(unsafe.Pointer(ptr(want))))) >= 0 {
		return
	}
	old := snowSel(id)
	send(id, CB_RESETCONTENT, 0, 0)
	for _, t := range []string{"α, град", want} {
		pSend.Call(controls[id], CB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(t))))
	}
	if old < 0 {
		old = 0
	}
	snowSetSel(id, old)
}

// The native snow controls survive navigation. Refresh only climate fields;
// a not-yet-valid roof must never be replaced by the last calculated model.
var snowSiteRegion int
var snowSiteGround string

func snowRememberSiteGround() {
	snowSiteRegion = snowSel(snowRegion)
	snowSiteGround = get(snowGround)
}

func snowRefreshSiteInputs() {
	// Detect deliberate edits to the climate controls before changing defaults.
	climate := snowDraft
	inherited := snowReadClimateControls(&climate) == nil && climate.ClimateOrigin != "manual"
	zone, sg, over := project.SnowInputs()
	mode := zone
	if over && isKChoice(project.Snow.Mode) || !over && specialSnowSite(project.Site) {
		mode = snowOptionK
	}
	wasChanging := changingUnits
	changingUnits = true
	defer func() { changingUnits = wasChanging }()
	setZone(snowRegion, mode)
	unit := "kpa"
	if snowSel(snowUnits) == 1 {
		unit = "kgf"
	}
	snowDraft.Region, snowDraft.Ground, snowDraft.GroundLocal, snowDraft.Units = zone, sg, over, unit
	snowSetGroundKpa(sg, unit)
	if sg <= 0 {
		set(snowGround, "")
		snowGroundFieldLast = ""
	}
	snowGroundUpdateUnitLabel(unit)
	if inherited && (project.Site.ClimateJanuarySet || project.Site.ClimateWindSet) {
		snowDraft.InheritClimate(project.Site)
		if snowDraft.JanuarySet {
			set(snowJanuary, decimalInput(snowDraft.JanuaryTemp, 2))
		} else {
			set(snowJanuary, "")
		}
		if snowDraft.WinterWindSet {
			set(snowWinterWind, decimalInput(snowDraft.WinterWind, 2))
		} else {
			set(snowWinterWind, "")
		}
	}
}

func snowFinishSiteRefresh() {
	// A failed (incomplete) draft must not display stale numerical results.
	snowDraft.Cases = nil
	if !snowCalculate(false) {
		snowRefreshCases()
	}
	snowUpdateStatus()
	snowAssemblyStoreDraft()
}

func snowSiteReturned() {
	useSite := !snowReturnFromMountain
	if snowReturnFromMountain {
		current := project.Site
		old := snowBeforeMountainSite
		useSite = current.MountainID != old.MountainID || current.ElevationText() != old.ElevationText() || current.Region != old.Region || current.SnowZone != old.SnowZone || current.Place != old.Place || current.EffectiveSnow() != old.EffectiveSnow() || current.ClimateJanuarySet != old.ClimateJanuarySet || current.ClimateWindSet != old.ClimateWindSet || current.ClimateJanuary != old.ClimateJanuary || current.ClimateWind != old.ClimateWind
	}
	snowReturnFromMountain = false
	if useSite && project.Site.SnowZone != "" && project.Site.EffectiveSnow() > 0 {
		project.Snow = ClimateOverride{}
		refreshClimateUI()
		snowRefreshSiteInputs()
	} else {
		// Returning without a usable locality is not consent to erase raw input.
		wasChanging := changingUnits
		changingUnits = true
		snowSetSel(snowRegion, snowSiteRegion)
		set(snowGround, snowSiteGround)
		changingUnits = wasChanging
	}
	snowSetTab(0)
	snowBringSelectorsForward()
	snowFinishSiteRefresh()
}
